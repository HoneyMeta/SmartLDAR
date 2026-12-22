package kb

import (
	"strings"
	"testing"
)

func TestTokens(t *testing.T) {
	got := strings.Join(Tokens("GB 31570 的泄漏认定浓度 5.7.1"), "|")
	for _, want := range []string{"gb", "31570", "泄漏", "认定", "浓度", "5.7.1"} {
		if !strings.Contains("|"+got+"|", "|"+want+"|") {
			t.Fatalf("%q missing in %s", want, got)
		}
	}
	if strings.Contains("|"+got+"|", "|的|") {
		t.Fatal("stop word kept")
	}
}

func TestBuiltinSearch(t *testing.T) {
	s := &Store{}
	b := s.Builtin()
	if len(b) < 60 {
		t.Fatalf("only %d built-in entries", len(b))
	}
	for _, e := range b {
		if e.Text == "" || e.Doc == "" {
			t.Fatalf("empty entry %+v", e)
		}
		if strings.Contains(e.Text, "%!") {
			t.Fatalf("format error in %+v", e)
		}
	}
	cases := []struct{ q, source, clause string }{
		{"石油炼制 泄漏认定浓度是多少", "GB 31570", "5.3.4"},
		{"GB 37822 法兰多久检测一次", "GB 37822", "8.3.1 c)"},
		{"环境本底值至少测几个点", "HJ 1230", "6.1.5.2"},
		{"修复时限 发现当日 计不计", "民法典", ""},
		{"污染当量值", "财税〔2026〕50号", ""},
	}
	for _, c := range cases {
		hits := Rank(b, c.q, 3)
		ok := false
		for _, h := range hits {
			if strings.Contains(h.Source, c.source) && (c.clause == "" || strings.Contains(h.Clause, c.clause)) {
				ok = true
			}
		}
		if !ok {
			t.Errorf("%q: want %s %s in top 3, got %+v", c.q, c.source, c.clause, hits)
		}
	}
}

func TestSplit(t *testing.T) {
	text := "5.7 不可达密封点\n5.7.1 需要借助工具才能检测的。\n第十条 具体计算方法另行规定。\n" + strings.Repeat("长段落。", 300)
	parts := Split(text, 200)
	if len(parts) != 2 || parts[0].Clause != "5.7" || !strings.Contains(parts[0].Text, "第十条") {
		t.Fatalf("%d parts, first %q", len(parts), parts[0].Clause)
	}
	for _, p := range parts {
		if len([]rune(p.Text)) > 1300 {
			t.Fatalf("part too long: %d", len([]rune(p.Text)))
		}
	}
}

func TestDocxText(t *testing.T) {
	if _, err := TextOf("a.pdf", nil); err == nil {
		t.Fatal("pdf accepted")
	}
	if s, _ := TextOf("a.md", []byte("\xef\xbb\xbf# 标题")); s != "# 标题" {
		t.Fatalf("bom: %q", s)
	}
}
