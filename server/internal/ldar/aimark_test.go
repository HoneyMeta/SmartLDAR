package ldar

import "testing"

func TestOrderForNumbering(t *testing.T) {
	s := []Suggestion{{X: 0.8, Y: 0.52}, {X: 0.2, Y: 0.5}, {X: 0.5, Y: 0.1}, {X: 0.1, Y: 0.9}, {X: 0.6, Y: 0.54}}
	orderForNumbering(s)
	want := [][2]float64{{0.5, 0.1}, {0.2, 0.5}, {0.6, 0.54}, {0.8, 0.52}, {0.1, 0.9}}
	for i, w := range want {
		if s[i].X != w[0] || s[i].Y != w[1] {
			t.Fatalf("position %d: got (%v,%v), want %v", i, s[i].X, s[i].Y, w)
		}
	}
}

func TestDedupe(t *testing.T) {
	s := []Suggestion{
		{X: 0.5, Y: 0.5, Component: "flange", Confidence: 0.6},
		{X: 0.51, Y: 0.5, Component: "flange", Confidence: 0.9}, // same flange, more confident
		{X: 0.505, Y: 0.5, Component: "valve", Confidence: 0.7}, // different type kept
		{X: 0.7, Y: 0.5, Component: "flange", Confidence: 0.5},  // far away kept
	}
	out := dedupe(s, 1600, 1000)
	if len(out) != 3 {
		t.Fatalf("got %d suggestions, want 3: %+v", len(out), out)
	}
	for _, o := range out {
		if o.Component == "flange" && o.X == 0.5 {
			t.Fatal("the less confident duplicate was kept")
		}
	}
}

func TestParseComponent(t *testing.T) {
	for in, want := range map[string]string{"flange": "flange", "法兰": "flange", "V": "valve", "安全阀": "relief", "开口管线": "open_ended", "x": ""} {
		if got := ParseComponent(in); got != want {
			t.Errorf("ParseComponent(%q) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[string]string{"G": "gas", "轻液": "light_liquid", "挥发性有机液体（轻液）": "light_liquid", "重液体": "heavy_liquid", "气体": "gas"} {
		if got := ParseMedium(in); got != want {
			t.Errorf("ParseMedium(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMatchExisting(t *testing.T) {
	ex := []ExistingMark{{Code: "002HV", Component: "valve", X: 0.30, Y: 0.80}, {Code: "003HF", Component: "flange", X: 0.20, Y: 0.80}}
	// valve stem 4.5% above the valve body: same valve
	if got := matchExisting(Suggestion{Component: "valve", X: 0.30, Y: 0.75}, ex, 1600, 1200); got != "002HV" {
		t.Fatalf("stem: %q", got)
	}
	// a flange at the same distance is a different point
	if got := matchExisting(Suggestion{Component: "flange", X: 0.30, Y: 0.75}, ex, 1600, 1200); got != "" {
		t.Fatalf("flange: %q", got)
	}
	// very close, any type: treated as the same place
	if got := matchExisting(Suggestion{Component: "connector", X: 0.205, Y: 0.80}, ex, 1600, 1200); got != "003HF" {
		t.Fatalf("near: %q", got)
	}
}
