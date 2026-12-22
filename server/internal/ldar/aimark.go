package ldar

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // decode thumbnails
	"math"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/ai"
	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
)

// Automatic marking (自动标点, plan §5.3): the vision model proposes seal points on a group photo;
// rules order and de-duplicate them; a person confirms every point in the marking editor. Nothing is
// written to the ledger here — suggestions are kept as an AI draft (待批队列) until confirmed.

// MarkPromptVersion is stored with every draft and evaluation run.
const MarkPromptVersion = "mark-2026.12.2"

// MarkMaxSide is the long side of the image sent to the model.
const MarkMaxSide = 1600

const markPrompt = `你是 LDAR（泄漏检测与修复）建档工程师，要给这张现场照片“标点”：找出照片里每一个需要建档的密封点。
密封点类型（type 字段用英文代码）：
- valve 阀门：点标在阀杆填料函（盘根，阀杆进入阀盖处）；阀门两端若是法兰连接，两端法兰另算 flange
- flange 法兰：一对法兰算 1 个点，标在两片法兰的接合缝上
- connector 连接件：螺纹接头、活接头、快速接头（压力表、仪表的螺纹接口也算）
- open_ended 开口阀或开口管线：标在管口、盲帽或丝堵处
- pump 泵、compressor 压缩机、agitator 搅拌器：标在轴封处
- relief 泄压设备：安全阀、呼吸阀，标在阀上
- sampling 取样连接系统：标在取样阀或取样口
- other 其他
规则：
- 只标照片里能看到的组件；看不清或被遮挡但能判断出的，也列出，confidence 给低。
- 坐标为归一化到 0～1000 的整数：x 从左到右，y 从上到下，落在组件本身上。
- insulated：组件被保温层包裹时为 true；occluded：被遮挡时为 true。
- tag：组件上挂着能读出的标签牌号码时填写，否则留空；不要猜。
%s
只输出 JSON，不要其他文字：
{"points":[{"type":"flange","x":0,"y":0,"confidence":0.0,"insulated":false,"occluded":false,"tag":"","note":"简短说明"}]}`

// Suggestion is one proposed seal point.
type Suggestion struct {
	Index      int     `json:"index"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Component  string  `json:"component"`
	Confidence float64 `json:"confidence"`
	Insulated  bool    `json:"insulated"`
	Occluded   bool    `json:"occluded"`
	Tag        string  `json:"tag,omitempty"`
	Note       string  `json:"note,omitempty"`
	Existing   string  `json:"existing,omitempty"` // code of an existing point at the same place
}

// ExistingMark is a point already placed on the photo.
type ExistingMark struct {
	Code      string
	Component string
	X, Y      float64
}

// SuggestFromImage asks the vision model for seal points on a JPEG (long side ≤ MarkMaxSide) and
// post-processes the answer. It is shared by the server and the evaluation command.
func SuggestFromImage(ctx context.Context, gw *ai.Gateway, userID string, img []byte, w, h int, hint string, existing []ExistingMark) ([]Suggestion, *ai.Response, error) {
	extra := ""
	if hint != "" {
		extra = "- 受控范围说明：" + hint + "\n"
	}
	if MarkGrid {
		g, err := gridOverlay(img)
		if err != nil {
			return nil, nil, err
		}
		img = g
		extra += markGridNote
	}
	temp := 0.0
	resp, err := gw.Chat(ctx, ai.Request{Feature: "auto_marking", UserID: userID, Vision: true, MaxTokens: 4000, Temperature: &temp,
		Messages: []ai.Message{{Role: "user", Content: []ai.Part{ai.TextPart(fmt.Sprintf(markPrompt, extra)), ai.ImagePart("image/jpeg", img)}}}})
	if err != nil {
		return nil, nil, err
	}
	var out struct {
		Points []struct {
			Type       string  `json:"type"`
			X          float64 `json:"x"`
			Y          float64 `json:"y"`
			Confidence float64 `json:"confidence"`
			Insulated  bool    `json:"insulated"`
			Occluded   bool    `json:"occluded"`
			Tag        string  `json:"tag"`
			Note       string  `json:"note"`
		} `json:"points"`
	}
	if err := json.Unmarshal([]byte(ai.ExtractJSON(resp.Text)), &out); err != nil {
		return nil, resp, app.Fail("ai_output", "模型返回的内容无法解析，请重试")
	}
	var sugg []Suggestion
	for _, p := range out.Points {
		c := ParseComponent(p.Type)
		if c == "" {
			c = "other"
		}
		if p.Confidence == 0 {
			p.Confidence = 0.5
		}
		if p.Confidence < 0.15 || p.X < 0 || p.Y < 0 || p.X > 1000 || p.Y > 1000 {
			continue
		}
		sugg = append(sugg, Suggestion{X: round4(p.X / 1000), Y: round4(p.Y / 1000), Component: c, Confidence: math.Min(p.Confidence, 1),
			Insulated: p.Insulated, Occluded: p.Occluded, Tag: strings.TrimSpace(p.Tag), Note: strings.TrimSpace(p.Note)})
	}
	sugg = dedupe(sugg, w, h)
	orderForNumbering(sugg)
	for i := range sugg {
		sugg[i].Index = i
		sugg[i].Existing = matchExisting(sugg[i], existing, w, h)
	}
	return sugg, resp, nil
}

// matchExisting returns the code of the existing point a suggestion most likely
// repeats: any point within 3% of the long side, or one of the same component
// within 6% (a valve can be marked at its body or at its stem/packing).
func matchExisting(sg Suggestion, existing []ExistingMark, w, h int) string {
	best, bestD := "", math.Inf(1)
	for _, e := range existing {
		d := dist(sg.X, sg.Y, e.X, e.Y, w, h)
		limit := 0.03
		if e.Component == sg.Component {
			limit = 0.06
		}
		if d < limit && d < bestD {
			best, bestD = e.Code, d
		}
	}
	return best
}

func round4(v float64) float64 { return math.Round(v*10000) / 10000 }

// dist is the distance between two relative points as a fraction of the image's long side.
func dist(x1, y1, x2, y2 float64, w, h int) float64 {
	l := math.Max(float64(w), float64(h))
	if l == 0 {
		return math.Hypot(x1-x2, y1-y2)
	}
	return math.Hypot((x1-x2)*float64(w), (y1-y2)*float64(h)) / l
}

// dedupe drops a suggestion of the same type within 2.5 % of a more confident one.
func dedupe(s []Suggestion, w, h int) []Suggestion {
	sort.SliceStable(s, func(i, j int) bool { return s[i].Confidence > s[j].Confidence })
	var out []Suggestion
	for _, a := range s {
		dup := false
		for _, b := range out {
			if a.Component == b.Component && dist(a.X, a.Y, b.X, b.Y, w, h) < 0.025 {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, a)
		}
	}
	return out
}

// orderForNumbering sorts top to bottom in bands, left to right within a band (the default rule).
func orderForNumbering(s []Suggestion) {
	sort.SliceStable(s, func(i, j int) bool { return s[i].Y < s[j].Y })
	band := 0
	bands := make([]int, len(s))
	start := -1.0
	for i := range s {
		if start < 0 || s[i].Y-start > 0.06 {
			band++
			start = s[i].Y
		}
		bands[i] = band
	}
	idx := make([]int, len(s))
	for i := range idx {
		idx[i] = i
	}
	sort.SliceStable(idx, func(a, b int) bool {
		if bands[idx[a]] != bands[idx[b]] {
			return bands[idx[a]] < bands[idx[b]]
		}
		return s[idx[a]].X < s[idx[b]].X
	})
	cp := append([]Suggestion(nil), s...)
	for i, k := range idx {
		s[i] = cp[k]
	}
}

// SuggestMarking runs automatic marking on a group photo and stores the result as an AI draft.
func (s *Service) SuggestMarking(ctx context.Context, p *auth.Principal, photoID string) (map[string]any, error) {
	if !p.Can(auth.PermLedgerWrite) || !p.Can(auth.PermAIUse) {
		return nil, app.ErrForbidden
	}
	ent, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "group_photo", photoID)
	if err != nil {
		return nil, err
	}
	var sha, groupCode, scope string
	var version int
	if err := s.A.DB.QueryRow(ctx, `SELECT ph.file_sha256, ph.version, ph.scope_note, g.code FROM group_photo ph JOIN point_group g ON g.id = ph.group_id WHERE ph.id = $1`,
		photoID).Scan(&sha, &version, &scope, &groupCode); err != nil {
		return nil, err
	}
	img, err := s.A.Files.Thumbnail(sha, MarkMaxSide)
	if err != nil {
		return nil, err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(img))
	if err != nil {
		return nil, err
	}
	var existing []ExistingMark
	rows, err := s.A.DB.Query(ctx, `SELECT code, component, x, y FROM point WHERE photo_id = $1 AND NOT removed AND x IS NOT NULL AND y IS NOT NULL`, photoID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var e ExistingMark
		if err := rows.Scan(&e.Code, &e.Component, &e.X, &e.Y); err != nil {
			rows.Close()
			return nil, err
		}
		existing = append(existing, e)
	}
	rows.Close()
	sugg, resp, err := SuggestFromImage(ctx, s.A.AI, p.UserID, img, cfg.Width, cfg.Height, scope, existing)
	if err != nil {
		switch {
		case errors.Is(err, ai.ErrDisabled):
			return nil, app.Fail("ai_disabled", "AI 功能未启用：请手工标点，或请管理员配置模型")
		case errors.Is(err, ai.ErrBudget):
			return nil, app.Fail("ai_budget", "本月 AI 用量已达预算上限")
		}
		var ue *app.UserError
		if errors.As(err, &ue) {
			return nil, err
		}
		s.A.Log.Error("auto marking failed", "err", err)
		return nil, app.Fail("ai_failed", "模型调用失败，请稍后重试或手工标点")
	}
	if sugg == nil {
		sugg = []Suggestion{}
	}
	draftID := app.NewID()
	basis := map[string]any{"model": resp.Model, "prompt_version": MarkPromptVersion, "photo_sha256": sha, "image": []int{cfg.Width, cfg.Height},
		"latency_ms": resp.LatencyMS, "prompt_tokens": resp.PromptTokens, "completion_tokens": resp.CompletionTokens, "replay": resp.Replay}
	pj, _ := json.Marshal(map[string]any{"photo_id": photoID, "points": sugg})
	bj, _ := json.Marshal(basis)
	title := fmt.Sprintf("群组 %s 照片 v%d 自动标点 %d 个", groupCode, version, len(sugg))
	err = s.A.Tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO ai_draft(id, enterprise_id, worker, feature, level, title, target, payload, basis) VALUES ($1,$2,'archivist','auto_marking','L1',$3,$4,$5,$6)`,
			draftID, ent, title, "group_photo:"+photoID, string(pj), string(bj)); err != nil {
			return err
		}
		return s.A.Audit(ctx, tx, p, "suggest", "ai_draft", draftID, ent, map[string]any{"feature": "auto_marking", "photo_id": photoID, "points": len(sugg), "model": resp.Model})
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"draft_id": draftID, "points": sugg, "model": resp.Model, "latency_ms": resp.LatencyMS, "prompt_version": MarkPromptVersion,
		"replay": resp.Replay, "note": "AI 建议须逐点确认后保存才写入台账"}, nil
}

// settleMarkingDrafts records which suggestions were confirmed (回流，plan §5.3 step 7).
func (s *Service) settleMarkingDrafts(ctx context.Context, p *auth.Principal, ent, photoID string, specs []PointSpec) {
	byDraft := map[string][]map[string]any{}
	for _, sp := range specs {
		if sp.Origin != "ai" || sp.AIRef == "" {
			continue
		}
		draft, idx, _ := strings.Cut(sp.AIRef, "#")
		byDraft[draft] = append(byDraft[draft], map[string]any{"index": idx, "component": sp.Component, "x": sp.X, "y": sp.Y})
	}
	for draft, acc := range byDraft {
		rj, _ := json.Marshal(map[string]any{"accepted": acc})
		_, _ = s.A.DB.Exec(ctx, `UPDATE ai_draft SET status = 'applied', reviewed_by = $2, reviewed_at = now(), result = $3
			WHERE id::text = $1 AND feature = 'auto_marking' AND status = 'pending' AND enterprise_id::text = $4 AND target = $5`,
			draft, p.UserID, string(rj), ent, "group_photo:"+photoID)
	}
}
