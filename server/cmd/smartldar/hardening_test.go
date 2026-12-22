package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestHardening: with an https SMARTLDAR_PUBLIC_URL the session cookie is Secure and a browser
// request from another origin is refused; the command-line password reset works and is audited;
// /api/health reports a database outage with 503.
func TestHardening(t *testing.T) {
	t.Setenv("SMARTLDAR_PUBLIC_URL", "https://ldar.example.com/")
	t.Setenv("SMARTLDAR_SECURE_COOKIE", "")
	a, hs := testApp(t)
	ctx := context.Background()
	if _, err := createOrgAdmin(ctx, a, "加固测试", "agency", "admin-h", "管理员", testPW, false); err != nil {
		t.Fatal(err)
	}
	login := func(origin string) *http.Response {
		t.Helper()
		req, _ := http.NewRequest("POST", hs.URL+"/api/auth/login", strings.NewReader(`{"username":"admin-h","password":"`+testPW+`"}`))
		req.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}
	if r := login("https://evil.example.org"); r.StatusCode != http.StatusForbidden {
		t.Fatal("foreign origin", r.StatusCode)
	}
	r := login("https://LDAR.example.com")
	if r.StatusCode != http.StatusOK || !strings.Contains(r.Header.Get("Set-Cookie"), "Secure") {
		t.Fatal("own origin", r.StatusCode, r.Header.Get("Set-Cookie"))
	}
	if r := login(""); r.StatusCode != http.StatusOK { // native clients send no Origin
		t.Fatal("no origin", r.StatusCode)
	}

	// Command-line reset: prints a temporary password once; the old one stops working.
	old := os.Stdout
	rd, wr, _ := os.Pipe()
	os.Stdout = wr
	err := adminCmd([]string{"reset-password", "-user", "admin-h"})
	wr.Close()
	os.Stdout = old
	out, _ := io.ReadAll(rd)
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`temporary password for admin-h: (\S+)`).FindSubmatch(out)
	if m == nil {
		t.Fatal("reset output", string(out))
	}
	if r := login(""); r.StatusCode == http.StatusOK {
		t.Fatal("old password still works")
	}
	req, _ := http.NewRequest("POST", hs.URL+"/api/auth/login", bytes.NewReader([]byte(`{"username":"admin-h","password":"`+string(m[1])+`"}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatal("temporary password", err, resp.StatusCode)
	}
	resp.Body.Close()
	var actor string
	if err := a.DB.QueryRow(ctx, `SELECT actor FROM audit_log WHERE action = 'reset_password' ORDER BY seq DESC LIMIT 1`).Scan(&actor); err != nil || actor != "system" {
		t.Fatal("reset audit", actor, err)
	}
	if err := adminCmd([]string{"reset-password", "-user", "nobody"}); err == nil {
		t.Fatal("unknown user")
	}

	// Health: 200 while the database answers, 503 when it does not.
	if r, _ := http.Get(hs.URL + "/api/health"); r.StatusCode != http.StatusOK {
		t.Fatal("health", r.StatusCode)
	}
	a.DB.Close()
	if r, _ := http.Get(hs.URL + "/api/health"); r.StatusCode != http.StatusServiceUnavailable {
		t.Fatal("health without database", r.StatusCode)
	}
}
