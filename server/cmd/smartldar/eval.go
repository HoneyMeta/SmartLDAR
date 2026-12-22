package main

// eval-marking scores automatic marking (自动标点) against an annotated photo set (eval/README.md):
// recall, precision, "on the component" rate and type accuracy, overall and by component type.

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/ai"
	"github.com/HoneyMeta/SmartLDAR/server/internal/config"
	"github.com/HoneyMeta/SmartLDAR/server/internal/files"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
)

type gtFile struct {
	Image  string `json:"image"`
	Scene  string `json:"scene"`
	Points []struct {
		Component string  `json:"component"`
		X         float64 `json:"x"`
		Y         float64 `json:"y"`
		Insulated bool    `json:"insulated"`
		Occluded  bool    `json:"occluded"`
		Small     bool    `json:"small"`
	} `json:"points"`
}

type evalImage struct {
	Name      string            `json:"name"`
	Scene     string            `json:"scene"`
	GT        int               `json:"gt"`
	Pred      int               `json:"pred"`
	Matched   int               `json:"matched"`
	OnComp    int               `json:"on_component"`
	TypeOK    int               `json:"type_ok"`
	ByType    map[string][2]int `json:"by_type"` // component -> {matched, total}
	ByFlag    map[string][2]int `json:"by_flag"` // occluded/small/insulated -> {matched, total}
	Latency   int               `json:"latency_ms"`
	Tokens    int               `json:"tokens"`
	Error     string            `json:"error,omitempty"`
	Predicted []ldar.Suggestion `json:"predicted"`
}

func ratio(a, b int) float64 {
	if b == 0 {
		return math.NaN()
	}
	return float64(a) / float64(b)
}

func pctS(a, b int) string {
	if b == 0 {
		return "—"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(a)/float64(b))
}

func evalMarking(args []string) error {
	fs := flag.NewFlagSet("eval-marking", flag.ExitOnError)
	dir := fs.String("dir", "eval/photos", "folder with <name>.jpg and <name>.json ground truth")
	out := fs.String("out", "", "report folder (default eval/runs/<time>)")
	limit := fs.Int("limit", 0, "score only the first N photos")
	model := fs.String("model", "", "vision model (default SMARTLDAR_AI_VISION_MODEL)")
	workers := fs.Int("workers", 3, "parallel model calls")
	radius := fs.Float64("radius", 0.035, "match radius as a fraction of the long side")
	onComp := fs.Float64("on", 0.02, "radius counted as on the component")
	grid := fs.Bool("grid", ldar.MarkGrid, "draw the coordinate grid on the image sent to the model")
	_ = fs.Parse(args)
	ldar.MarkGrid = *grid
	if os.Getenv("SMARTLDAR_DB_URL") == "" {
		_ = os.Setenv("SMARTLDAR_DB_URL", "postgres://unused/eval") // evaluation does not touch the database
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if *model != "" {
		cfg.AI.VisionModel = *model
	}
	if !cfg.AI.Enabled {
		return fmt.Errorf("AI 未配置（SMARTLDAR_AI_BASE_URL、SMARTLDAR_AI_API_KEY）")
	}
	gw := ai.New(cfg.AI, nil)
	if *out == "" {
		*out = filepath.Join("eval", "runs", time.Now().Format("20060102-150405"))
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	gts, _ := filepath.Glob(filepath.Join(*dir, "*.json"))
	sort.Strings(gts)
	if *limit > 0 && len(gts) > *limit {
		gts = gts[:*limit]
	}
	if len(gts) == 0 {
		return fmt.Errorf("%s 下没有标注文件", *dir)
	}
	results := make([]evalImage, len(gts))
	sem := make(chan struct{}, *workers)
	var wg sync.WaitGroup
	for i, g := range gts {
		wg.Add(1)
		go func(i int, g string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[i] = evalOne(gw, g, *out, *radius, *onComp)
			r := results[i]
			fmt.Printf("%-12s gt=%-3d pred=%-3d matched=%-3d %s\n", r.Name, r.GT, r.Pred, r.Matched, r.Error)
		}(i, g)
	}
	wg.Wait()
	return writeEvalReport(*out, cfg.AI.VisionModel, *radius, *onComp, results)
}

func evalOne(gw *ai.Gateway, gtPath, outDir string, radius, onComp float64) evalImage {
	name := strings.TrimSuffix(filepath.Base(gtPath), ".json")
	res := evalImage{Name: name, ByType: map[string][2]int{}, ByFlag: map[string][2]int{}}
	var gt gtFile
	b, err := os.ReadFile(gtPath)
	if err == nil {
		err = json.Unmarshal(b, &gt)
	}
	if err != nil {
		res.Error = err.Error()
		return res
	}
	res.Scene, res.GT = gt.Scene, len(gt.Points)
	imgPath := filepath.Join(filepath.Dir(gtPath), gt.Image)
	if gt.Image == "" {
		imgPath = strings.TrimSuffix(gtPath, ".json") + ".jpg"
	}
	f, err := os.Open(imgPath)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	src, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		res.Error = err.Error()
		return res
	}
	small := files.Resize(src, ldar.MarkMaxSide)
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, small, &jpeg.Options{Quality: 85})
	w, h := small.Bounds().Dx(), small.Bounds().Dy()
	var pred []ldar.Suggestion
	var resp *ai.Response
	for attempt := 0; attempt < 3; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
		pred, resp, err = ldar.SuggestFromImage(ctx, gw, "", buf.Bytes(), w, h, "", nil)
		cancel()
		if err == nil {
			break
		}
		time.Sleep(time.Duration(5*(attempt+1)) * time.Second)
	}
	if err != nil {
		res.Error = err.Error()
		return res
	}
	res.Pred, res.Predicted = len(pred), pred
	if resp != nil {
		res.Latency, res.Tokens = resp.LatencyMS, resp.PromptTokens+resp.CompletionTokens
	}
	// Greedy one-to-one matching by distance.
	type pair struct {
		g, p int
		d    float64
	}
	var pairs []pair
	long := math.Max(float64(w), float64(h))
	d := func(x1, y1, x2, y2 float64) float64 {
		return math.Hypot((x1-x2)*float64(w), (y1-y2)*float64(h)) / long
	}
	for gi, g := range gt.Points {
		for pi, p := range pred {
			if dd := d(g.X, g.Y, p.X, p.Y); dd <= radius {
				pairs = append(pairs, pair{gi, pi, dd})
			}
		}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].d < pairs[j].d })
	gUsed, pUsed := map[int]bool{}, map[int]bool{}
	for _, pr := range pairs {
		if gUsed[pr.g] || pUsed[pr.p] {
			continue
		}
		gUsed[pr.g], pUsed[pr.p] = true, true
		res.Matched++
		if pr.d <= onComp {
			res.OnComp++
		}
		if pred[pr.p].Component == gt.Points[pr.g].Component {
			res.TypeOK++
		}
	}
	for gi, g := range gt.Points {
		m := 0
		if gUsed[gi] {
			m = 1
		}
		t := res.ByType[g.Component]
		res.ByType[g.Component] = [2]int{t[0] + m, t[1] + 1}
		for flag, on := range map[string]bool{"occluded": g.Occluded, "small": g.Small, "insulated": g.Insulated} {
			if on {
				t := res.ByFlag[flag]
				res.ByFlag[flag] = [2]int{t[0] + m, t[1] + 1}
			}
		}
	}
	// Overlay: green ring = ground truth found, orange ring = missed; blue dot = matched, red cross = extra.
	canvas := image.NewRGBA(small.Bounds())
	draw.Draw(canvas, canvas.Bounds(), small, image.Point{}, draw.Src)
	r := int(radius * long)
	for gi, g := range gt.Points {
		c := color.RGBA{40, 200, 60, 255}
		if !gUsed[gi] {
			c = color.RGBA{255, 150, 0, 255}
		}
		ring(canvas, int(g.X*float64(w)), int(g.Y*float64(h)), r, 3, c)
	}
	for pi, p := range pred {
		x, y := int(p.X*float64(w)), int(p.Y*float64(h))
		if pUsed[pi] {
			dot(canvas, x, y, 6, color.RGBA{30, 110, 255, 255})
		} else {
			cross(canvas, x, y, 10, color.RGBA{235, 30, 30, 255})
		}
	}
	if of, err := os.Create(filepath.Join(outDir, name+"_eval.jpg")); err == nil {
		_ = jpeg.Encode(of, canvas, &jpeg.Options{Quality: 80})
		of.Close()
	}
	return res
}

func ring(img *image.RGBA, cx, cy, r, t int, c color.RGBA) {
	for y := cy - r - t; y <= cy+r+t; y++ {
		for x := cx - r - t; x <= cx+r+t; x++ {
			d := math.Hypot(float64(x-cx), float64(y-cy))
			if d >= float64(r-t/2) && d <= float64(r+t/2+1) && image.Pt(x, y).In(img.Bounds()) {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

func dot(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			if math.Hypot(float64(x-cx), float64(y-cy)) <= float64(r) && image.Pt(x, y).In(img.Bounds()) {
				img.SetRGBA(x, y, c)
			}
		}
	}
}

func cross(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for i := -r; i <= r; i++ {
		for t := -1; t <= 1; t++ {
			for _, p := range []image.Point{{cx + i, cy + i + t}, {cx + i, cy - i + t}} {
				if p.In(img.Bounds()) {
					img.SetRGBA(p.X, p.Y, c)
				}
			}
		}
	}
}

func writeEvalReport(out, model string, radius, onComp float64, rs []evalImage) error {
	var gt, pred, matched, on, typeOK, lat, tok, n int
	byType, byFlag := map[string][2]int{}, map[string][2]int{}
	for _, r := range rs {
		if r.Error != "" {
			continue
		}
		n++
		gt += r.GT
		pred += r.Pred
		matched += r.Matched
		on += r.OnComp
		typeOK += r.TypeOK
		lat += r.Latency
		tok += r.Tokens
		for k, v := range r.ByType {
			t := byType[k]
			byType[k] = [2]int{t[0] + v[0], t[1] + v[1]}
		}
		for k, v := range r.ByFlag {
			t := byFlag[k]
			byFlag[k] = [2]int{t[0] + v[0], t[1] + v[1]}
		}
	}
	summary := map[string]any{"model": model, "prompt_version": ldar.MarkPromptVersion, "grid": ldar.MarkGrid, "radius": radius, "on_component_radius": onComp,
		"images": n, "failed": len(rs) - n, "gt": gt, "pred": pred, "matched": matched,
		"recall": ratio(matched, gt), "precision": ratio(matched, pred), "on_component": ratio(on, matched), "type_accuracy": ratio(typeOK, matched),
		"by_type": byType, "by_flag": byFlag, "avg_latency_ms": lat / max(n, 1), "avg_tokens": tok / max(n, 1), "at": time.Now().Format(time.RFC3339)}
	clean := func(v any) any { // NaN is not valid JSON
		if f, ok := v.(float64); ok && math.IsNaN(f) {
			return nil
		}
		return v
	}
	for k, v := range summary {
		summary[k] = clean(v)
	}
	jb, _ := json.MarshalIndent(map[string]any{"summary": summary, "images": rs}, "", " ")
	if err := os.WriteFile(filepath.Join(out, "report.json"), jb, 0o644); err != nil {
		return err
	}
	var md strings.Builder
	gridS := "无"
	if ldar.MarkGrid {
		gridS = "有"
	}
	fmt.Fprintf(&md, "# 自动标点评测\n\n- 模型：%s；提示词版本：%s；坐标网格：%s；时间：%s\n- 照片 %d 张（失败 %d）；匹配半径为长边的 %.1f%%，“落在组件上”按 %.1f%% 计\n\n",
		model, ldar.MarkPromptVersion, gridS, time.Now().Format("2006-01-02 15:04"), n, len(rs)-n, radius*100, onComp*100)
	fmt.Fprintf(&md, "| 指标 | 结果 | 验收线（方案 5.3，云端） |\n|---|---|---|\n")
	fmt.Fprintf(&md, "| 召回率 | %s（%d/%d） | ≥90%% |\n", pctS(matched, gt), matched, gt)
	fmt.Fprintf(&md, "| 精确率 | %s（%d/%d） | ≥85%% |\n", pctS(matched, pred), matched, pred)
	fmt.Fprintf(&md, "| 落点在组件上 | %s | ≥85%% |\n", pctS(on, matched))
	fmt.Fprintf(&md, "| 类型正确率（已匹配的点） | %s | — |\n", pctS(typeOK, matched))
	fmt.Fprintf(&md, "| 平均耗时 / token | %.1f 秒 / %d | — |\n\n", float64(lat)/float64(max(n, 1))/1000, tok/max(n, 1))
	md.WriteString("## 分类型召回\n\n| 类型 | 召回 |\n|---|---|\n")
	for _, c := range ldar.Components {
		if v, ok := byType[c]; ok {
			fmt.Fprintf(&md, "| %s | %s（%d/%d） |\n", ldar.ComponentName(c), pctS(v[0], v[1]), v[0], v[1])
		}
	}
	md.WriteString("\n## 难例召回\n\n| 情形 | 召回 |\n|---|---|\n")
	for _, k := range []string{"occluded", "small", "insulated"} {
		if v, ok := byFlag[k]; ok {
			fmt.Fprintf(&md, "| %s | %s（%d/%d） |\n", map[string]string{"occluded": "被遮挡", "small": "小目标", "insulated": "保温"}[k], pctS(v[0], v[1]), v[0], v[1])
		}
	}
	md.WriteString("\n## 逐张\n\n| 照片 | 场景 | 标准答案 | 预测 | 匹配 | 召回 | 精确率 |\n|---|---|---|---|---|---|---|\n")
	for _, r := range rs {
		if r.Error != "" {
			fmt.Fprintf(&md, "| %s | %s | %d | 失败：%s | | | |\n", r.Name, r.Scene, r.GT, r.Error)
			continue
		}
		fmt.Fprintf(&md, "| %s | %s | %d | %d | %d | %s | %s |\n", r.Name, r.Scene, r.GT, r.Pred, r.Matched, pctS(r.Matched, r.GT), pctS(r.Matched, r.Pred))
	}
	md.WriteString("\n叠图 `<照片>_eval.jpg`：绿圈为找到的标准答案点，橙圈为漏标，蓝点为匹配上的预测，红叉为多标。\n")
	if err := os.WriteFile(filepath.Join(out, "report.md"), []byte(md.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("recall=%s precision=%s on_component=%s type=%s -> %s\n", pctS(matched, gt), pctS(matched, pred), pctS(on, matched), pctS(typeOK, matched), out)
	return nil
}
