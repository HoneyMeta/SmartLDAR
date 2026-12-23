package main

// Black-box tests of the HTTP API against a real PostgreSQL. They run when
// SMARTLDAR_TEST_ADMIN_DB_URL points to a server where the test may create and drop the
// database smartldar_test (and SMARTLDAR_DB_URL names the role that will own it).
// SMARTLDAR_TEST_DB gives the database another name, so that several runs can go side by side.

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"

	"github.com/HoneyMeta/SmartLDAR/server/internal/agent"
	"github.com/HoneyMeta/SmartLDAR/server/internal/api"
	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/db"
	"github.com/HoneyMeta/SmartLDAR/server/internal/kb"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
	"github.com/HoneyMeta/SmartLDAR/server/internal/report"
)

const testPW = "test-password-1"

// testDB is the name of a test database: smartldar_test, or SMARTLDAR_TEST_DB if it begins with
// that, and a suffix. No other database is ever dropped.
func testDB(suffix string) string {
	name := os.Getenv("SMARTLDAR_TEST_DB")
	if !regexp.MustCompile(`^smartldar_test[a-z0-9_]*$`).MatchString(name) {
		name = "smartldar_test"
	}
	return name + suffix
}

func testApp(t *testing.T) (*app.App, *httptest.Server) {
	t.Helper()
	adminURL := os.Getenv("SMARTLDAR_TEST_ADMIN_DB_URL")
	devURL := os.Getenv("SMARTLDAR_DB_URL")
	if adminURL == "" || devURL == "" {
		t.Skip("SMARTLDAR_TEST_ADMIN_DB_URL not set")
	}
	m := regexp.MustCompile(`//([^:@/]+)[:@]`).FindStringSubmatch(devURL)
	if m == nil {
		t.Fatal("cannot read the role from SMARTLDAR_DB_URL")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatal("connect admin:", err)
	}
	for _, q := range []string{`DROP DATABASE IF EXISTS ` + testDB("") + ` WITH (FORCE)`, `CREATE DATABASE ` + testDB("") + ` OWNER "` + m[1] + `"`} {
		if _, err := conn.Exec(ctx, q); err != nil {
			t.Fatal(q, err)
		}
	}
	conn.Close(ctx)
	testURL := regexp.MustCompile(`/smartldar(\?|$)`).ReplaceAllString(devURL, "/"+testDB("")+"$1")
	t.Setenv("SMARTLDAR_DB_URL", testURL)
	t.Setenv("SMARTLDAR_DATA", t.TempDir())
	llm := httptest.NewServer(http.HandlerFunc(fakeLLM))
	t.Cleanup(llm.Close)
	for k, v := range map[string]string{"SMARTLDAR_AI_ENABLED": "1", "SMARTLDAR_AI_BASE_URL": llm.URL, "SMARTLDAR_AI_API_KEY": "test",
		"SMARTLDAR_AI_MODEL": "fake-text", "SMARTLDAR_AI_VISION_MODEL": "fake-vision", "SMARTLDAR_AI_REPLAY_DIR": "", "SMARTLDAR_AI_MONTHLY_TOKENS": "0"} {
		t.Setenv(k, v)
	}
	a, err := newApp(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.DB.Close)
	if err := db.Upgrade(ctx, a.DB, nil); err != nil {
		t.Fatal(err)
	}
	lsvc := &ldar.Service{A: a}
	rsvc := &report.Service{A: a, L: lsvc}
	srv := &api.Server{A: a, Store: &meta.Store{DB: a.DB}, L: lsvc, R: rsvc, G: agent.New(a, lsvc, rsvc, &kb.Store{DB: a.DB})}
	hs := httptest.NewServer(srv.Router(nil))
	t.Cleanup(hs.Close)
	return a, hs
}

// fakeLLM stands in for an OpenAI-compatible model service. A vision request that carries
// an image gets fixed auto-marking points (one repeats an existing valve, one is new, one is
// below the confidence floor). A text request with tools first calls search_regulations and
// overview, then answers once the tool results are in.
func fakeLLM(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Model    string            `json:"model"`
		Messages []json.RawMessage `json:"messages"`
		Tools    []json.RawMessage `json:"tools"`
	}
	if r.URL.Path != "/chat/completions" || json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	raw, _ := json.Marshal(req.Messages)
	if req.Model == "fake-text" && bytes.Contains(raw, []byte("二开助手")) {
		_ = json.NewEncoder(w).Encode(map[string]any{"model": req.Model,
			"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": fakeCustomizer(req.Messages)}, "finish_reason": "stop"}},
			"usage":   map[string]int{"prompt_tokens": 3000, "completion_tokens": 300}})
		return
	}
	if req.Model == "fake-text" {
		msg := map[string]any{"role": "assistant", "content": "首次维修不晚于发现后 5 天 [1]。"}
		if bytes.Contains(raw, []byte("非标准的 LDAR 密封点台账")) {
			msg["content"] = `{"columns":{"unit":0,"group":1,"ext":2,"component":3,"medium":4,"material":5,"tag":3},` +
				`"values":{"component":{"闸阀":"valve","法兰盘":"flange"},"medium":{"液态":"light_liquid"}},"notes":"测试"}`
		}
		if len(req.Tools) > 0 && !bytes.Contains(raw, []byte(`"role":"tool"`)) {
			msg = map[string]any{"role": "assistant", "content": nil, "tool_calls": []any{
				map[string]any{"id": "c1", "type": "function", "function": map[string]any{"name": "search_regulations", "arguments": `{"query":"泄漏 修复 期限"}`}},
				map[string]any{"id": "c2", "type": "function", "function": map[string]any{"name": "overview", "arguments": `{}`}},
			}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"model": req.Model,
			"choices": []any{map[string]any{"message": msg, "finish_reason": "stop"}},
			"usage":   map[string]int{"prompt_tokens": 900, "completion_tokens": 40}})
		return
	}
	if req.Model != "fake-vision" || !bytes.Contains(raw, []byte("data:image/")) {
		http.Error(w, "expected a vision request with an image", http.StatusInternalServerError)
		return
	}
	content := `{"points":[{"type":"valve","x":200,"y":300,"confidence":0.95},` +
		`{"type":"flange","x":650,"y":400,"confidence":0.8,"insulated":true},` +
		`{"type":"connector","x":500,"y":800,"confidence":0.05}]}`
	_ = json.NewEncoder(w).Encode(map[string]any{"model": req.Model,
		"choices": []any{map[string]any{"message": map[string]any{"role": "assistant", "content": content}}},
		"usage":   map[string]int{"prompt_tokens": 1200, "completion_tokens": 80}})
}

type client struct {
	t      *testing.T
	base   string
	hc     *http.Client
	csrf   bool
	bearer string
}

func newClient(t *testing.T, base string) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: base, hc: &http.Client{Jar: jar, Timeout: 60 * time.Second}, csrf: true}
}

func (c *client) do(method, path string, body any, want int) map[string]any {
	c.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.base+path, rd)
	req.Header.Set("Content-Type", "application/json")
	if c.csrf {
		req.Header.Set("X-SmartLDAR", "1")
	}
	if c.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearer)
	}
	return c.send(req, want)
}

func (c *client) send(req *http.Request, want int) map[string]any {
	c.t.Helper()
	res, err := c.hc.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode != want {
		c.t.Fatalf("%s %s: status %d, want %d: %s", req.Method, req.URL.Path, res.StatusCode, want, raw)
	}
	out := map[string]any{}
	if strings.HasPrefix(res.Header.Get("Content-Type"), "application/json") {
		_ = json.Unmarshal(raw, &out)
	} else {
		out["_bytes"] = len(raw)
		out["_type"] = res.Header.Get("Content-Type")
	}
	return out
}

// raw fetches a download and returns its bytes and content type.
func (c *client) raw(path string, want int) ([]byte, string) {
	c.t.Helper()
	req, _ := http.NewRequest("GET", c.base+path, nil)
	if c.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearer)
	}
	res, err := c.hc.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != want {
		c.t.Fatalf("GET %s: status %d, want %d: %.300s", path, res.StatusCode, want, b)
	}
	return b, res.Header.Get("Content-Type")
}

// importLedger posts a workbook to the rule-based import.
func (c *client) importLedger(ent string, data []byte, commit bool) map[string]any {
	c.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("enterprise_id", ent)
	if commit {
		_ = mw.WriteField("commit", "1")
	}
	fw, _ := mw.CreateFormFile("file", "ledger.xlsx")
	_, _ = fw.Write(data)
	_ = mw.Close()
	req, _ := http.NewRequest("POST", c.base+"/api/import/ledger", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-SmartLDAR", "1")
	return c.send(req, 200)
}

func (c *client) login(user string) {
	c.t.Helper()
	c.do("POST", "/api/auth/login", map[string]string{"username": user, "password": testPW}, 200)
}

// postFile sends a multipart form with one file.
func (c *client) postFile(path, name string, data []byte, fields map[string]string, want int) map[string]any {
	c.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile("file", name)
	_, _ = fw.Write(data)
	_ = mw.Close()
	req, _ := http.NewRequest("POST", c.base+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-SmartLDAR", "1")
	return c.send(req, want)
}

// postFileRaw is postFile for a binary answer.
func (c *client) postFileRaw(path, name string, data []byte, fields map[string]string, want int) []byte {
	c.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile("file", name)
	_, _ = fw.Write(data)
	_ = mw.Close()
	req, _ := http.NewRequest("POST", c.base+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-SmartLDAR", "1")
	res, err := c.hc.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode != want {
		c.t.Fatalf("POST %s: status %d, want %d: %s", path, res.StatusCode, want, b)
	}
	return b
}

func (c *client) upload(name string, data []byte) string {
	c.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", name)
	_, _ = fw.Write(data)
	_ = mw.Close()
	req, _ := http.NewRequest("POST", c.base+"/api/files", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-SmartLDAR", "1")
	out := c.send(req, 201)
	return out["sha256"].(string)
}

func str(m map[string]any, path ...string) string {
	var v any = m
	for _, p := range path {
		mm, ok := v.(map[string]any)
		if !ok {
			return ""
		}
		v = mm[p]
	}
	if s, ok := v.(string); ok {
		return s
	}
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}

func testPNG(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x % 256), uint8(y % 256), 120, 255})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func TestAPI(t *testing.T) {
	a, hs := testApp(t)
	ctx := context.Background()
	orgA, err := createOrgAdmin(ctx, a, "测试检测公司甲", "agency", "admin-a", "管理员甲", testPW, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := createOrgAdmin(ctx, a, "测试企业乙", "enterprise", "admin-b", "管理员乙", testPW, false); err != nil {
		t.Fatal(err)
	}
	_ = orgA

	anon := newClient(t, hs.URL)
	if h := anon.do("GET", "/api/health", nil, 200); h["ok"] != true {
		t.Fatal("health", h)
	}
	// Security headers on every response (no HSTS without HTTPS).
	if res, err := http.Get(hs.URL + "/api/health"); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
		h := res.Header
		if h.Get("X-Content-Type-Options") != "nosniff" || h.Get("X-Frame-Options") != "DENY" ||
			!strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none'") || h.Get("Strict-Transport-Security") != "" {
			t.Fatal("security headers", h)
		}
	}
	anon.do("GET", "/api/auth/me", nil, 401)
	anon.do("POST", "/api/auth/login", map[string]string{"username": "admin-a", "password": "wrong-password"}, 401)

	A := newClient(t, hs.URL)
	A.login("admin-a")
	if str(A.do("GET", "/api/auth/me", nil, 200), "user", "username") != "admin-a" {
		t.Fatal("me")
	}
	// Cookie writes without the CSRF header are refused.
	A.csrf = false
	A.do("POST", "/api/e/enterprise", map[string]any{"name": "x", "industry": "other"}, 403)
	A.csrf = true

	ent := str(A.do("POST", "/api/e/enterprise", map[string]any{"name": "测试炼化", "industry": "refining", "key_region": false, "performance_grade": "A", "tax_rate": 10}, 201), "id")
	unit := str(A.do("POST", "/api/e/unit", map[string]any{"enterprise_id": ent, "code": "201001", "name": "测试装置", "unit_type": "petrochemical",
		"accounting_industry": "refining", "standard": "GB31570"}, 201), "id")
	area := str(A.do("POST", "/api/e/area", map[string]any{"enterprise_id": ent, "unit_id": unit, "code": "01", "name": "一区"}, 201), "id")
	mat := str(A.do("POST", "/api/e/material", map[string]any{"enterprise_id": ent, "name": "汽油", "state": "light_liquid", "wf_toc": 1, "wf_ch4": 0, "composition": map[string]any{"benzene": 0.01}}, 201), "id")

	// Ledger: group, photo, marking.
	g := A.do("POST", "/api/groups", map[string]any{"enterprise_id": ent, "unit_id": unit, "area_id": area, "material_id": mat, "tag_no": "T-1"}, 201)
	group, gcode := str(g, "id"), str(g, "code")
	if !strings.HasPrefix(gcode, "201001-01-") {
		t.Fatalf("group code %q", gcode)
	}
	sha := A.upload("p.png", testPNG(800, 600))
	photo := str(A.do("POST", "/api/groups/"+group+"/photos", map[string]any{"sha256": sha, "kind": "overview"}, 201), "id")
	pt := func(comp string, x, y float64) map[string]any {
		return map[string]any{"component": comp, "medium": "light_liquid", "material_id": mat, "x": x, "y": y}
	}
	mk := A.do("POST", "/api/groups/"+group+"/marking", map[string]any{"photo_id": photo, "points": []any{pt("valve", 0.2, 0.3), pt("flange", 0.5, 0.5), pt("pump", 0.8, 0.7)}}, 200)
	created := mk["created"].([]any)
	if len(created) != 3 {
		t.Fatal("created", mk)
	}
	codes := map[string]string{}
	for _, c := range created {
		cm := c.(map[string]any)
		codes[str(cm, "code")] = str(cm, "id")
	}
	valveCode := gcode + "-001LV"
	valve := codes[valveCode]
	if valve == "" {
		t.Fatalf("expected point %s in %v", valveCode, codes)
	}
	if r := A.do("GET", "/api/photos/"+photo+"/marked.jpg", nil, 200); r["_type"] != "image/jpeg" {
		t.Fatal("marked", r)
	}
	if l := A.do("GET", "/api/photos/"+photo+"/layout", nil, 200); len(l["points"].([]any)) != 3 {
		t.Fatal("layout", l)
	}
	detail := A.do("GET", "/api/groups/"+group, nil, 200)
	if len(detail["points"].([]any)) != 3 {
		t.Fatal("detail")
	}

	// A retried photo upload with the client's id does not create another version.
	pid := uuid.NewString()
	ph1 := A.do("POST", "/api/groups/"+group+"/photos", map[string]any{"id": pid, "sha256": sha, "kind": "detail"}, 201)
	ph2 := A.do("POST", "/api/groups/"+group+"/photos", map[string]any{"id": pid, "sha256": sha, "kind": "detail"}, 201)
	if ph2["duplicate"] != true || ph1["version"] != ph2["version"] || ph1["duplicate"] != false {
		t.Fatal("photo retry", ph1, ph2)
	}

	// Moving a point without sending label positions (the mobile app) keeps the label where it was.
	A.do("POST", "/api/groups/"+group+"/marking", map[string]any{"photo_id": photo, "points": []any{map[string]any{"id": valve, "x": 0.2, "y": 0.3, "label_x": 0.25, "label_y": 0.2}}}, 200)
	A.do("POST", "/api/groups/"+group+"/marking", map[string]any{"photo_id": photo, "points": []any{map[string]any{"id": valve, "x": 0.21, "y": 0.31}}}, 200)
	if v := A.do("GET", "/api/e/point/"+valve, nil, 200); v["label_x"] != 0.25 || v["x"] != 0.21 {
		t.Fatal("label kept", v["label_x"], v["x"])
	}
	A.do("POST", "/api/groups/"+group+"/marking", map[string]any{"photo_id": photo, "points": []any{map[string]any{"id": valve, "x": 0.2, "y": 0.3, "label_x": nil, "label_y": nil}}}, 200)
	if v := A.do("GET", "/api/e/point/"+valve, nil, 200); v["label_x"] != nil {
		t.Fatal("label reset to automatic", v["label_x"])
	}

	// Another organisation sees nothing of this one.
	B := newClient(t, hs.URL)
	B.login("admin-b")
	B.do("GET", "/api/groups/"+group, nil, 404)
	B.do("GET", "/api/files/"+sha, nil, 404)
	B.do("GET", "/api/photos/"+photo+"/marked.jpg", nil, 404)
	B.do("POST", "/api/groups/"+group+"/photos", map[string]any{"sha256": sha}, 404)
	if n := B.do("GET", "/api/e/point", nil, 200); len(n["items"].([]any)) != 0 {
		t.Fatal("org B sees points of org A")
	}
	// Even after uploading the same bytes, org B can attach the file only to its own groups.
	if B.upload("same.png", testPNG(800, 600)) != sha {
		t.Fatal("content addressing")
	}
	B.do("GET", "/api/files/"+sha, nil, 200)

	// Users: a detector and a client-portal user.
	det := A.do("POST", "/api/admin/users", map[string]any{"username": "det-a", "display_name": "检测员", "roles": []string{"detector"}, "password": testPW}, 201)
	A.do("POST", "/api/admin/users", map[string]any{"username": "client-a", "display_name": "企业用户", "roles": []string{"client"}, "password": testPW}, 400)
	A.do("POST", "/api/admin/users", map[string]any{"username": "client-a", "display_name": "企业用户", "roles": []string{"client"}, "enterprise_ids": []string{ent}, "password": testPW}, 201)
	B.do("GET", "/api/admin/users", nil, 200)
	A.do("PATCH", "/api/admin/users/"+str(det, "id"), map[string]any{"cert_no": "C-001"}, 200)

	inst := str(A.do("POST", "/api/e/instrument", map[string]any{"model": "EXPEC 3100", "serial": "T-1", "detector_type": "FID"}, 201), "id")

	// Plan and detection.
	year := time.Now().Year()
	plan := A.do("POST", "/api/plans", map[string]any{"enterprise_id": ent, "year": year, "period": "T", "starts_on": fmt.Sprintf("%d-01-01", year),
		"due_on": fmt.Sprintf("%d-12-31", year), "unit_ids": []string{unit}}, 201)
	if plan["tasks"].(float64) != 1 {
		t.Fatal("plan", plan)
	}
	D := newClient(t, hs.URL)
	D.login("det-a")
	tasks := D.do("GET", "/api/my/tasks", nil, 200)["items"].([]any)
	if len(tasks) != 1 {
		t.Fatal("my tasks", tasks)
	}
	task := str(tasks[0].(map[string]any), "id")
	tps := D.do("GET", "/api/tasks/"+task+"/points", nil, 200)["items"].([]any)
	if len(tps) != 3 {
		t.Fatal("task points", len(tps))
	}
	now := time.Now().Add(-2 * time.Hour).Truncate(time.Second)
	zero := 1.0
	chk := D.do("POST", "/api/qc/checks", map[string]any{"instrument_id": inst, "enterprise_id": ent, "kind": "zero_span", "checked_at": now.Add(-time.Hour),
		"zero": zero, "spans": []any{map[string]any{"standard": 2000, "reading": 2050}}}, 200)
	if chk["passed"] != true {
		t.Fatal("check", chk)
	}
	bad := D.do("POST", "/api/qc/checks", map[string]any{"instrument_id": inst, "kind": "zero_span", "zero": 0, "spans": []any{map[string]any{"standard": 2000, "reading": 2400}}}, 200)
	if bad["passed"] != false {
		t.Fatal("bad check passed", bad)
	}
	leakID := uuid.NewString()
	det1 := func(id, point string, reading float64, at time.Time) map[string]any {
		return map[string]any{"id": id, "point_id": point, "task_id": task, "kind": "periodic", "started_at": at, "ended_at": at.Add(20 * time.Second),
			"instrument_id": inst, "reading": reading, "background": 2.0, "source_level": "manual"}
	}
	res := D.do("POST", "/api/detections", map[string]any{"items": []any{det1(leakID, valve, 2002, now), det1(uuid.NewString(), codes[gcode+"-002LF"], 15, now.Add(time.Minute))}}, 200)["results"].([]any)
	r0 := res[0].(map[string]any)
	if r0["status"] != "created" || r0["is_leak"] != true || str(r0, "repair_id") == "" {
		t.Fatal("leak not detected (GB 31570 ≥2000 after background 2002-2=2000)", r0)
	}
	if r1 := res[1].(map[string]any); r1["status"] != "created" || r1["is_leak"] != false {
		t.Fatal("non-leak", r1)
	}
	// The app's reading series is kept as raw.series.
	rawID := uuid.NewString()
	withRaw := det1(rawID, codes[gcode+"-002LF"], 12, now.Add(2*time.Minute))
	withRaw["raw"] = []any{map[string]any{"t": now.Format(time.RFC3339Nano), "v": 8.5}, map[string]any{"t": now.Add(time.Second).Format(time.RFC3339Nano), "v": 12}}
	D.do("POST", "/api/detections", map[string]any{"items": []any{withRaw}}, 200)
	var series int
	if err := a.DB.QueryRow(ctx, `SELECT jsonb_array_length(raw->'series') FROM detection WHERE id = $1`, rawID).Scan(&series); err != nil || series != 2 {
		t.Fatal("raw series", series, err)
	}
	again := D.do("POST", "/api/detections", map[string]any{"items": []any{det1(leakID, valve, 2002, now)}}, 200)["results"].([]any)
	if again[0].(map[string]any)["status"] != "duplicate" {
		t.Fatal("idempotency", again)
	}
	// Mobile terminal: bearer token, device key, signed uploads, offline bundle (docs/mobile-api.md).
	M := &client{t: t, base: hs.URL, hc: &http.Client{Timeout: 60 * time.Second}}
	M.bearer = str(M.do("POST", "/api/auth/login", map[string]string{"username": "det-a", "password": testPW, "kind": "mobile", "device_id": "dev-1"}, 200), "token")
	if M.bearer == "" {
		t.Fatal("mobile token")
	}
	bundle := M.do("GET", "/api/my/tasks/"+task+"/bundle", nil, 200)
	bpts := bundle["points"].([]any)
	if len(bpts) != 3 || len(bundle["groups"].([]any)) != 1 || len(bundle["instruments"].([]any)) != 1 || bundle["qc"] == nil {
		t.Fatal("bundle", bundle)
	}
	if th, ok := bpts[0].(map[string]any)["threshold"].(float64); !ok || th <= 0 || str(bpts[0].(map[string]any), "threshold_ref") == "" {
		t.Fatal("bundle threshold", bpts[0])
	}
	B.do("GET", "/api/my/tasks/"+task+"/bundle", nil, 404)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	pubB64 := base64.StdEncoding.EncodeToString(pub)
	M.do("POST", "/api/devices", map[string]string{"id": "dev-1", "name": "测试终端", "public_key": pubB64}, 200)
	M.do("POST", "/api/devices", map[string]string{"id": "dev-1", "name": "测试终端", "public_key": pubB64}, 200)
	other, _, _ := ed25519.GenerateKey(rand.Reader)
	M.do("POST", "/api/devices", map[string]string{"id": "dev-1", "public_key": base64.StdEncoding.EncodeToString(other)}, 400)
	signed := func(rec map[string]any, key ed25519.PrivateKey) map[string]any {
		b, _ := json.Marshal(rec)
		return map[string]any{"signed": string(b), "device_id": "dev-1", "device_sig": base64.StdEncoding.EncodeToString(ed25519.Sign(key, b))}
	}
	_, wrongKey, _ := ed25519.GenerateKey(rand.Reader)
	sigID := uuid.NewString()
	sres := M.do("POST", "/api/detections", map[string]any{"items": []any{
		signed(det1(sigID, codes[gcode+"-002LF"], 12.5, now.Add(2*time.Minute)), priv),
		signed(det1(uuid.NewString(), codes[gcode+"-002LF"], 13, now.Add(3*time.Minute)), wrongKey),
	}}, 200)["results"].([]any)
	if s0 := sres[0].(map[string]any); s0["status"] != "created" {
		t.Fatal("signed detection", s0)
	}
	if s1 := sres[1].(map[string]any); s1["status"] != "rejected" {
		t.Fatal("bad signature accepted", s1)
	}
	var verified bool
	if err := a.DB.QueryRow(ctx, `SELECT device_verified FROM detection WHERE id = $1`, sigID).Scan(&verified); err != nil || !verified {
		t.Fatal("device_verified not set", err)
	}
	devs := A.do("GET", "/api/admin/devices", nil, 200)["items"].([]any)
	if len(devs) != 1 || devs[0].(map[string]any)["records"] != 1.0 {
		t.Fatal("devices", devs)
	}
	A.do("POST", "/api/admin/devices/dev-1/revoke", map[string]string{"reason": ""}, 400)
	A.do("POST", "/api/admin/devices/dev-1/revoke", map[string]string{"reason": "测试吊销"}, 200)
	rev := M.do("POST", "/api/detections", map[string]any{"items": []any{signed(det1(uuid.NewString(), codes[gcode+"-002LF"], 14, now.Add(4*time.Minute)), priv)}}, 200)["results"].([]any)
	if rev[0].(map[string]any)["status"] != "rejected" || rev[0].(map[string]any)["code"] != "device_revoked" {
		t.Fatal("revoked device accepted", rev)
	}
	// Idempotent QC uploads.
	chkID := uuid.NewString()
	c1 := M.do("POST", "/api/qc/checks", map[string]any{"id": chkID, "instrument_id": inst, "kind": "zero_span", "zero": 0, "spans": []any{map[string]any{"standard": 2000, "reading": 2010}}}, 200)
	c2 := M.do("POST", "/api/qc/checks", map[string]any{"id": chkID, "instrument_id": inst, "kind": "zero_span", "zero": 0, "spans": []any{map[string]any{"gas_ppm": 2000, "reading": 2010}}}, 200)
	if c2["duplicate"] != true || c1["passed"] != c2["passed"] {
		t.Fatal("check idempotency", c1, c2)
	}

	// Detection values cannot be changed, even directly in the database.
	if _, err := a.DB.Exec(ctx, `UPDATE detection SET sv = 1 WHERE id = $1`, leakID); err == nil {
		t.Fatal("detection value changed")
	}
	if _, err := a.DB.Exec(ctx, `DELETE FROM detection WHERE id = $1`, leakID); err == nil {
		t.Fatal("detection deleted")
	}

	// Repair and re-test.
	repair := str(r0, "repair_id")
	D.do("POST", "/api/repairs/"+repair+"/actions", map[string]any{"at": now, "method": "x"}, 403) // detector cannot repair
	A.do("POST", "/api/repairs/"+repair+"/actions", map[string]any{"at": now.Add(30 * time.Minute), "method": "更换填料", "substantive": true}, 200)
	rt := D.do("POST", "/api/detections", map[string]any{"items": []any{map[string]any{"id": uuid.NewString(), "point_id": valve, "repair_id": repair, "kind": "retest",
		"started_at": now.Add(time.Hour), "ended_at": now.Add(time.Hour + 20*time.Second), "instrument_id": inst, "reading": 30, "background": 2, "source_level": "manual"}}}, 200)["results"].([]any)
	if rt[0].(map[string]any)["status"] != "created" {
		t.Fatal("retest", rt)
	}
	rd := A.do("GET", "/api/repairs/"+repair, nil, 200)
	if str(rd, "repair", "status") != "closed" {
		t.Fatal("repair not closed", rd["repair"])
	}

	// Void needs a reason and permission.
	D.do("POST", "/api/detections/"+leakID+"/void", map[string]any{"reason": "x"}, 403)
	A.do("POST", "/api/detections/"+leakID+"/void", map[string]any{"reason": ""}, 400)

	// Client portal: read-only, own enterprise only.
	C := newClient(t, hs.URL)
	C.login("client-a")
	C.do("GET", "/api/groups/"+group, nil, 200)
	C.do("POST", "/api/groups", map[string]any{"enterprise_id": ent, "unit_id": unit}, 403)
	if d := C.do("GET", "/api/dashboard", nil, 200); d["points"].(float64) != 3 {
		t.Fatal("client dashboard", d)
	}

	// Accounting.
	sc := A.do("GET", fmt.Sprintf("/api/selfcheck?enterprise_id=%s&year=%d", ent, year), nil, 200)
	if sc["items"] == nil {
		t.Fatal("selfcheck", sc)
	}
	// The result stays on the server for paging: the next slice, a rule filter; other
	// organizations cannot read it.
	all := int(sc["items_all"].(float64))
	if str(sc, "run") == "" || all < 1 || int(sc["items_total"].(float64)) != all {
		t.Fatal("selfcheck head", sc["run"], sc["items_all"], sc["items_total"])
	}
	runQ := "/api/selfcheck?run=" + str(sc, "run")
	p0 := A.do("GET", runQ+"&limit=1", nil, 200)
	pEnd := A.do("GET", fmt.Sprintf("%s&limit=1&offset=%d", runQ, all), nil, 200)
	i0 := p0["items"].([]any)
	if len(i0) != 1 || p0["run"] != sc["run"] || len(pEnd["items"].([]any)) != 0 || int(pEnd["items_total"].(float64)) != all {
		t.Fatal("selfcheck pages", p0, pEnd)
	}
	if none := A.do("GET", runQ+"&rule=C99", nil, 200); int(none["items_total"].(float64)) != 0 || len(none["items"].([]any)) != 0 {
		t.Fatal("selfcheck unknown rule", none)
	}
	rule := i0[0].(map[string]any)["findings"].([]any)[0].(map[string]any)["rule"].(string)
	pr := A.do("GET", runQ+"&rule="+rule, nil, 200)
	if n := int(pr["items_total"].(float64)); n < 1 || n > all || int(pr["items_all"].(float64)) != all {
		t.Fatal("selfcheck rule", rule, pr["items_total"], pr["items_all"])
	}
	for _, it := range pr["items"].([]any) {
		found := false
		for _, f := range it.(map[string]any)["findings"].([]any) {
			found = found || f.(map[string]any)["rule"] == rule
		}
		if !found {
			t.Fatal("selfcheck rule filter", rule, it)
		}
	}
	B.do("GET", runQ, nil, 410)
	run := A.do("POST", "/api/emission/runs", map[string]any{"enterprise_id": ent, "year": year, "kind": "provisional"}, 200)
	runID := str(run, "id")
	if runID == "" {
		t.Fatal("run", run)
	}
	tax := A.do("GET", "/api/emission/runs/"+runID+"/tax", nil, 200)
	if tax["disclaimer"] == nil && tax["note"] == nil {
		t.Fatal("tax", tax)
	}
	B.do("GET", "/api/emission/runs/"+runID+"/tax", nil, 404)

	// Ledgers (修改单附录 B) and the annual report.
	q := fmt.Sprintf("?enterprise_id=%s&year=%d", ent, year)
	xb, ctype := A.raw("/api/reports/ledger.xlsx"+q, 200)
	if !strings.Contains(ctype, "spreadsheetml") {
		t.Fatal("ledger content type", ctype)
	}
	wb, xerr := excelize.OpenReader(bytes.NewReader(xb))
	if xerr != nil {
		t.Fatal(xerr)
	}
	if sh := wb.GetSheetList(); len(sh) != 3 {
		t.Fatal("ledger sheets", sh)
	}
	b1, _ := wb.GetRows(wb.GetSheetList()[0])
	if len(b1) != 3+3 || strings.Join(b1[2], "|") != strings.Join(report.B1Header, "|") {
		t.Fatal("表 B.1", len(b1), b1[2])
	}
	b2, _ := wb.GetRows(wb.GetSheetList()[1])
	if len(b2) < 3+2 || strings.Join(b2[2], "|") != strings.Join(report.B2Header, "|") {
		t.Fatal("表 B.2", len(b2))
	}
	B.raw("/api/reports/ledger.xlsx"+q, 404)
	ann := A.do("GET", "/api/reports/annual"+q, nil, 200)
	tot := ann["total"].(map[string]any)
	if tot["controlled"] != 3.0 || tot["detected"].(float64) < 2 || tot["leaks"].(float64) < 1 || tot["emission_kg"] == nil {
		t.Fatal("annual totals", tot)
	}
	db, _ := A.raw("/api/reports/annual.docx"+q, 200)
	if !bytes.HasPrefix(db, []byte("PK")) {
		t.Fatal("docx")
	}
	if os.Getenv("SMARTLDAR_SOFFICE") != "" {
		pdf, _ := A.raw("/api/reports/annual.pdf"+q, 200)
		if !bytes.HasPrefix(pdf, []byte("%PDF")) {
			t.Fatal("pdf")
		}
	}
	// Rule-based import: the exported 表 B.1 re-imports as unchanged; a new row is created.
	pre := A.importLedger(ent, xb, false)
	if sum := pre["summary"].(map[string]any); sum["unchanged"] != 3.0 || pre["committed"] != false {
		t.Fatal("import preview", pre)
	}
	sh1 := wb.GetSheetList()[0]
	_ = wb.SetSheetRow(sh1, "A7", &[]any{"4", b1[3][1], b1[3][2], b1[3][3], b1[3][4], b1[3][5], "9", "法兰", "", "", "轻液", "否", "是", "", "", "", "", "", "50"})
	nb, _ := wb.WriteToBuffer()
	badImp := A.importLedger(ent, nb.Bytes(), true)
	if badImp["committed"] != false || badImp["summary"].(map[string]any)["error"] != 1.0 {
		t.Fatal("inaccessible without reason must fail", badImp)
	}
	_ = wb.SetCellValue(sh1, "N7", "高处无平台，需搭脚手架")
	nb, _ = wb.WriteToBuffer()
	imp := A.importLedger(ent, nb.Bytes(), true)
	if imp["committed"] != true || imp["summary"].(map[string]any)["create"] != 1.0 {
		t.Fatal("import commit", imp)
	}
	if n := A.do("GET", "/api/e/point?f.enterprise_id="+ent, nil, 200)["total"]; n != 4.0 {
		t.Fatal("points after import", n)
	}

	dash := A.do("GET", "/api/dashboard?enterprise_id="+ent, nil, 200)
	if dash["points"].(float64) != 4 || dash["leaks_year"].(float64) < 1 {
		t.Fatal("dashboard", dash)
	}
	// The shell's live counts: present by permission, scoped like the dashboard.
	pulse := A.do("GET", "/api/pulse?enterprise_id="+ent, nil, 200)
	if _, ok := pulse["period"].(map[string]any); !ok || pulse["repairs_overdue"] == nil || pulse["devices"] == nil || pulse["calibration_due"] == nil {
		t.Fatal("pulse", pulse)
	}
	B.do("GET", "/api/pulse?enterprise_id="+ent, nil, 404)
	if v := A.do("POST", "/api/admin/audit/verify", nil, 200); v["OK"] != true && v["ok"] != true {
		t.Fatal("audit chain", v)
	}
	if n := len(A.do("GET", "/api/admin/audit?limit=5", nil, 200)["items"].([]any)); n != 5 {
		t.Fatal("audit list", n)
	}
	A.do("PUT", "/api/admin/settings/qc.min_dwell_seconds", 8, 200)
	A.do("PUT", "/api/admin/settings/unknown", 1, 400)
	if s := B.do("GET", "/api/admin/settings", nil, 200); len(s["values"].(map[string]any)) != 0 {
		t.Fatal("settings leak across organisations")
	}

	// AI marking (preview): suggestions are drafts; only points confirmed one by one and saved reach the ledger.
	B.do("POST", "/api/photos/"+photo+"/ai-marking", nil, 404)
	sg := A.do("POST", "/api/photos/"+photo+"/ai-marking", nil, 200)
	sugg := sg["points"].([]any)
	if len(sugg) != 2 {
		t.Fatal("ai suggestions", sg)
	}
	var aiFlange map[string]any
	for _, x := range sugg {
		m := x.(map[string]any)
		switch m["component"] {
		case "valve":
			if m["existing"] != valveCode {
				t.Fatal("suggested valve should be recognised as", valveCode, m)
			}
		case "flange":
			aiFlange = m
		}
	}
	if aiFlange == nil || aiFlange["insulated"] != true || aiFlange["existing"] != nil {
		t.Fatal("flange suggestion", sugg)
	}
	draft := str(sg, "draft_id")
	var dst string
	if err := a.DB.QueryRow(ctx, `SELECT status FROM ai_draft WHERE id = $1`, draft).Scan(&dst); err != nil || dst != "pending" {
		t.Fatal("draft before save", dst, err)
	}
	if n := A.do("GET", "/api/e/point?f.enterprise_id="+ent, nil, 200)["total"]; n != 4.0 {
		t.Fatal("a suggestion must not create points", n)
	}
	nf := pt("flange", aiFlange["x"].(float64), aiFlange["y"].(float64))
	nf["origin"] = "ai"
	nf["ai_ref"] = fmt.Sprintf("%s#%v", draft, aiFlange["index"])
	if c := A.do("POST", "/api/groups/"+group+"/marking", map[string]any{"photo_id": photo, "points": []any{nf}}, 200)["created"].([]any); len(c) != 1 {
		t.Fatal("confirmed AI point", c)
	}
	var origin string
	if err := a.DB.QueryRow(ctx, `SELECT origin FROM point WHERE photo_id = $1 AND component = 'flange' AND NOT removed ORDER BY code DESC LIMIT 1`, photo).Scan(&origin); err != nil || origin != "ai" {
		t.Fatal("origin", origin, err)
	}
	if err := a.DB.QueryRow(ctx, `SELECT status FROM ai_draft WHERE id = $1`, draft).Scan(&dst); err != nil || dst != "applied" {
		t.Fatal("draft after save", dst, err)
	}

	// Assistant: the model calls read-only skills with the user's own scope and cites the regulation base.
	if sk := A.do("GET", "/api/ai/skills", nil, 200); sk["ai"] != true || len(sk["items"].([]any)) < 8 {
		t.Fatal("skills", sk)
	}
	ans := A.do("POST", "/api/assistant", map[string]any{"question": "泄漏点多久内必须修好？", "enterprise_id": ent, "page": "/repairs"}, 200)
	steps := ans["steps"].([]any)
	if len(steps) != 2 || steps[0].(map[string]any)["ok"] != true || steps[1].(map[string]any)["ok"] != true {
		t.Fatal("assistant steps", ans)
	}
	if len(ans["sources"].([]any)) == 0 || !strings.Contains(str(ans, "text"), "[1]") || len(ans["links"].([]any)) == 0 {
		t.Fatal("assistant answer", ans)
	}
	A.do("POST", "/api/assistant", map[string]any{"question": "  "}, 400)
	B.do("POST", "/api/assistant", map[string]any{"question": "这家企业有多少点？", "enterprise_id": ent}, 404)
	A.do("POST", "/api/assistant/"+str(ans, "id")+"/feedback", map[string]any{"value": 1}, 200)
	B.do("POST", "/api/assistant/"+str(ans, "id")+"/feedback", map[string]any{"value": -1}, 404)
	var turns int
	_ = a.DB.QueryRow(ctx, `SELECT count(*) FROM ai_turn WHERE feedback = 1 AND ok`).Scan(&turns)
	if turns != 1 {
		t.Fatal("ai_turn log", turns)
	}

	// Command bar search stays inside the organisation.
	found := A.do("GET", "/api/search?q="+url.QueryEscape(valveCode), nil, 200)["items"].([]any)
	if len(found) == 0 || found[0].(map[string]any)["path"] != "/groups/"+group {
		t.Fatal("search", found)
	}
	if n := len(B.do("GET", "/api/search?q="+url.QueryEscape(gcode), nil, 200)["items"].([]any)); n != 0 {
		t.Fatal("search leaks across organisations", n)
	}

	// Regulation knowledge base: an organisation's own documents are searchable only by it.
	doc := A.postFile("/api/kb/docs", "企业制度.txt", []byte("第一条 适用范围。本制度适用于全厂。\n第二条 苯乙烯储罐呼吸阀每年校验一次，校验记录保存五年。"),
		map[string]string{"title": "储运部 LDAR 管理制度", "source": "Q/TEST 001-2026"}, 201)
	if doc["chunks"].(float64) < 1 {
		t.Fatal("kb doc", doc)
	}
	D.postFile("/api/kb/docs", "x.txt", []byte("第一条 测试"), nil, 403)
	A.postFile("/api/kb/docs", "x.pdf", []byte("%PDF-1.4"), nil, 400)
	hits := A.do("GET", "/api/kb/search?q="+url.QueryEscape("苯乙烯 呼吸阀 校验"), nil, 200)["items"].([]any)
	if len(hits) == 0 || hits[0].(map[string]any)["source"] != "Q/TEST 001-2026" {
		t.Fatal("kb search", hits)
	}
	for _, h := range B.do("GET", "/api/kb/search?q="+url.QueryEscape("苯乙烯 呼吸阀 校验"), nil, 200)["items"].([]any) {
		if h.(map[string]any)["source"] == "Q/TEST 001-2026" {
			t.Fatal("kb document leaks across organisations")
		}
	}
	if docs := A.do("GET", "/api/kb/docs", nil, 200)["items"].([]any); len(docs) != 1 {
		t.Fatal("kb docs", docs)
	}
	B.do("DELETE", "/api/kb/docs/"+str(doc, "id"), nil, 404)
	A.do("DELETE", "/api/kb/docs/"+str(doc, "id"), nil, 200)
	for _, h := range A.do("GET", "/api/kb/search?q="+url.QueryEscape("苯乙烯 呼吸阀 校验"), nil, 200)["items"].([]any) {
		if h.(map[string]any)["source"] == "Q/TEST 001-2026" {
			t.Fatal("deleted kb document still found")
		}
	}

	// Digital employees: a skill queues one draft per point; nothing changes until a person approves it.
	if _, err := a.DB.Exec(ctx, `UPDATE point SET medium = 'gas' WHERE id = $1`, valve); err != nil {
		t.Fatal(err)
	}
	if r := A.do("POST", "/api/ai/skills/check_medium/run", map[string]any{"enterprise_id": ent}, 200)["data"].(map[string]any); r["drafts"] != 1.0 {
		t.Fatal("check_medium", r)
	}
	if r := A.do("POST", "/api/ai/skills/check_medium/run", map[string]any{"enterprise_id": ent}, 200)["data"].(map[string]any); r["drafts"] != 0.0 {
		t.Fatal("a pending draft is not suggested twice", r)
	}
	B.do("POST", "/api/ai/skills/check_medium/run", map[string]any{"enterprise_id": ent}, 404)
	D.do("POST", "/api/ai/skills/check_medium/run", map[string]any{"enterprise_id": ent}, 403)
	dl := A.do("GET", "/api/ai/drafts?feature=medium_fix&enterprise_id="+ent, nil, 200)
	if dl["total"] != 1.0 {
		t.Fatal("drafts", dl)
	}
	md := dl["items"].([]any)[0].(map[string]any)
	if md["approvable"] != true || md["worker"] != "archivist" {
		t.Fatal("medium draft", md)
	}
	if v := A.do("GET", "/api/e/point/"+valve, nil, 200); v["medium"] != "gas" {
		t.Fatal("a draft must not change the ledger", v["medium"])
	}
	B.do("GET", "/api/ai/drafts/"+str(md, "id"), nil, 404)
	B.do("POST", "/api/ai/drafts/"+str(md, "id")+"/review", map[string]any{"action": "approve"}, 404)
	D.do("POST", "/api/ai/drafts/"+str(md, "id")+"/review", map[string]any{"action": "approve"}, 403)
	if r := A.do("POST", "/api/ai/drafts/"+str(md, "id")+"/review", map[string]any{"action": "approve", "note": "现场核实为轻液"}, 200); r["status"] != "applied" {
		t.Fatal("approve", r)
	}
	if v := A.do("GET", "/api/e/point/"+valve, nil, 200); v["medium"] != "light_liquid" {
		t.Fatal("approved draft applied", v["medium"])
	}
	A.do("POST", "/api/ai/drafts/"+str(md, "id")+"/review", map[string]any{"action": "reject"}, 400)

	// Dispatcher: an unassigned task gets a suggestion; the reviewer may pick someone else.
	nt := uuid.NewString()
	if _, err := a.DB.Exec(ctx, `INSERT INTO detect_task(id, enterprise_id, plan_id, name, unit_id, due_on) VALUES ($1, $2, $3, '补测任务', $4, current_date + 30)`, nt, ent, str(plan, "id"), unit); err != nil {
		t.Fatal(err)
	}
	if r := A.do("POST", "/api/ai/skills/suggest_assignees/run", map[string]any{"enterprise_id": ent}, 200)["data"].(map[string]any); r["drafts"].(float64) < 1 {
		t.Fatal("suggest_assignees", r)
	}
	var ad map[string]any
	for _, x := range A.do("GET", "/api/ai/drafts?feature=assign_task", nil, 200)["items"].([]any) {
		if m := x.(map[string]any); m["target"] == "detect_task:"+nt {
			ad = m
		}
	}
	if ad == nil || ad["payload"].(map[string]any)["assignees"].([]any)[0] != str(det, "id") {
		t.Fatal("assign draft", ad)
	}
	A.do("POST", "/api/ai/drafts/"+str(ad, "id")+"/review", map[string]any{"action": "approve", "payload": map[string]any{"assignees": []string{str(orgUser(t, a, "admin-a"), "id")}}}, 400)
	if r := A.do("POST", "/api/ai/drafts/"+str(ad, "id")+"/review", map[string]any{"action": "approve", "payload": map[string]any{"assignees": []string{str(det, "id")}}}, 200); r["status"] != "applied" {
		t.Fatal("assign approve", r)
	}
	var assigned []string
	if err := a.DB.QueryRow(ctx, `SELECT assignees::text[] FROM detect_task WHERE id = $1`, nt).Scan(&assigned); err != nil || len(assigned) != 1 || assigned[0] != str(det, "id") {
		t.Fatal("task assignees", assigned, err)
	}

	// Accountant: the analysis section is drafted by the model and appears in the report only after approval.
	ra := A.do("POST", "/api/ai/skills/draft_report_analysis/run", map[string]any{"enterprise_id": ent, "args": map[string]any{"year": year}}, 200)["data"].(map[string]any)
	if ra["drafts"] != 1.0 {
		t.Fatal("report analysis", ra)
	}
	ad2 := A.do("GET", "/api/ai/drafts/"+str(ra, "draft_id"), nil, 200)
	if ad2["feature"] != "report_analysis" || ad2["payload"].(map[string]any)["text"] == "" {
		t.Fatal("analysis draft", ad2)
	}
	if r := A.do("POST", "/api/ai/drafts/"+str(ad2, "id")+"/review", map[string]any{"action": "approve", "payload": map[string]any{"text": "（一）人工改写的分析段落。"}}, 200); r["status"] != "modified" {
		t.Fatal("analysis approve", r)
	}
	var body string
	if err := a.DB.QueryRow(ctx, `SELECT body FROM report_note WHERE enterprise_id = $1 AND year = $2`, ent, year).Scan(&body); err != nil || body != "（一）人工改写的分析段落。" {
		t.Fatal("report note", body, err)
	}
	ws := A.do("GET", "/api/ai/workers", nil, 200)
	for _, x := range ws["workers"].([]any) {
		m := x.(map[string]any)
		if m["key"] == "archivist" && (m["applied"] != 2.0 || m["adoption"] != 1.0) { // auto-marking draft + medium fix
			t.Fatal("archivist stats", m)
		}
		if m["key"] == "accountant" && m["modified"] != 1.0 {
			t.Fatal("accountant stats", m)
		}
	}

	// MCP: an API token (password asked again) gives an outside client the user's own skills.
	A.do("POST", "/api/auth/tokens", map[string]any{"name": "MCP 测试", "password": "wrong-password"}, 400)
	tk := A.do("POST", "/api/auth/tokens", map[string]any{"name": "MCP 测试", "password": testPW, "days": 7}, 201)
	mc := newClient(t, hs.URL)
	mc.csrf, mc.bearer = false, str(tk, "token")
	rpc := func(id int, method string, params any) map[string]any {
		t.Helper()
		return mc.do("POST", "/api/mcp", map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}, 200)
	}
	if v := rpc(1, "initialize", map[string]any{"protocolVersion": "2025-06-18"})["result"].(map[string]any); v["protocolVersion"] != "2025-06-18" {
		t.Fatal("mcp initialize", v)
	}
	mc.do("POST", "/api/mcp", map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}, 202)
	var hasFind bool
	for _, x := range rpc(2, "tools/list", nil)["result"].(map[string]any)["tools"].([]any) {
		m := x.(map[string]any)
		if m["name"] == "find_points" {
			_, hasEnt := m["inputSchema"].(map[string]any)["properties"].(map[string]any)["enterprise"]
			hasFind = hasEnt
		}
	}
	if !hasFind {
		t.Fatal("mcp tools/list")
	}
	call := rpc(3, "tools/call", map[string]any{"name": "find_points", "arguments": map[string]any{"enterprise": "测试炼化", "query": valveCode}})["result"].(map[string]any)
	if call["isError"] != false || !strings.Contains(call["content"].([]any)[0].(map[string]any)["text"].(string), valveCode) {
		t.Fatal("mcp tools/call", call)
	}
	if r := rpc(4, "tools/call", map[string]any{"name": "find_points", "arguments": map[string]any{"enterprise": "测试企业乙"}})["result"].(map[string]any); r["isError"] != true {
		t.Fatal("mcp must not reach another organisation's enterprise", r)
	}
	if e := rpc(5, "tools/call", map[string]any{"name": "no_such_tool"})["error"].(map[string]any); e["code"] != -32602.0 {
		t.Fatal("mcp unknown tool", e)
	}
	toks := A.do("GET", "/api/auth/tokens", nil, 200)["items"].([]any)
	if len(toks) != 1 {
		t.Fatal("tokens", toks)
	}
	A.do("DELETE", "/api/auth/tokens/"+str(toks[0].(map[string]any), "id"), nil, 200)
	mc.do("POST", "/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 6, "method": "ping"}, 401)

	// A customer's own sheet: AI suggests the column mapping, a person reviews it, the sheet is
	// converted to 表 B.1 and goes through the normal preview.
	own := excelize.NewFile()
	for i, row := range [][]any{{"某厂 LDAR 点位清单"}, {"所属装置单元", "群组号码", "点号", "组件", "介质", "物料"},
		{"测试装置", gcode, "011", "闸阀", "液态", "汽油"}, {"测试装置", gcode, "012", "法兰盘", "液态", "汽油"}} {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		_ = own.SetSheetRow("Sheet1", cell, &row)
	}
	ob, _ := own.WriteToBuffer()
	smp := A.postFile("/api/import/ledger/sample", "own.xlsx", ob.Bytes(), map[string]string{"enterprise_id": ent}, 200)
	if smp["sample"].(map[string]any)["header_row"] != 1.0 || len(smp["missing"].([]any)) == 0 {
		t.Fatal("sample", smp)
	}
	B.postFile("/api/import/ledger/sample", "own.xlsx", ob.Bytes(), map[string]string{"enterprise_id": ent}, 404)
	am := A.postFile("/api/import/ledger/ai-map", "own.xlsx", ob.Bytes(), map[string]string{"enterprise_id": ent}, 200)
	mp := am["mapping"].(map[string]any)
	if len(am["missing"].([]any)) != 0 || mp["columns"].(map[string]any)["component"] != 3.0 || mp["columns"].(map[string]any)["tag"] != nil {
		t.Fatal("ai mapping (one column, one field)", am)
	}
	mb, _ := json.Marshal(mp)
	conv := A.postFileRaw("/api/import/ledger/convert", "own.xlsx", ob.Bytes(), map[string]string{"enterprise_id": ent, "mapping": string(mb)}, 200)
	pv := A.importLedger(ent, conv, false)
	if sm := pv["summary"].(map[string]any); sm["create"] != 2.0 || sm["error"] != nil {
		t.Fatal("converted sheet preview", pv)
	}
	badMap, _ := json.Marshal(map[string]any{"sheet": "Sheet1", "header_row": 1, "columns": map[string]int{"unit": 0}})
	A.postFileRaw("/api/import/ledger/convert", "own.xlsx", ob.Bytes(), map[string]string{"enterprise_id": ent, "mapping": string(badMap)}, 400)
}

// orgUser returns a user row by username.
func orgUser(t *testing.T, a *app.App, username string) map[string]any {
	t.Helper()
	var id string
	if err := a.DB.QueryRow(context.Background(), `SELECT id::text FROM app_user WHERE username = $1`, username).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return map[string]any{"id": id}
}

func TestSeedDemo(t *testing.T) {
	a, _ := testApp(t)
	ctx := context.Background()
	if _, err := createOrgAdmin(ctx, a, "演示检测技术有限公司", "agency", "admin", "管理员", testPW, false); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SMARTLDAR_ADMIN_PASSWORD", testPW)
	if err := seedDemo(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := seedDemo(ctx, a); err != nil { // second run is a no-op
		t.Fatal(err)
	}
	var points, detections, open int
	_ = a.DB.QueryRow(ctx, `SELECT (SELECT count(*) FROM point), (SELECT count(*) FROM detection), (SELECT count(*) FROM repair WHERE status <> 'closed')`).Scan(&points, &detections, &open)
	if points < 150 || detections < 300 {
		t.Fatalf("points %d detections %d", points, detections)
	}
}
