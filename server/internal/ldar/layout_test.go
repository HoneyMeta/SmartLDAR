package ldar

import (
	"math/rand"
	"testing"
)

func TestLayoutLabelsAvoidsOverlap(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	const W, H = 1600.0, 1200.0
	var ms []Marker
	// a dense cluster on one pipe plus scattered points
	for i := 0; i < 8; i++ {
		ms = append(ms, Marker{X: 600 + float64(i)*45, Y: 600, W: 90, H: 27})
	}
	for i := 0; i < 12; i++ {
		ms = append(ms, Marker{X: 100 + rng.Float64()*1400, Y: 100 + rng.Float64()*1000, W: 90, H: 27})
	}
	pos := LayoutLabels(ms, W, H, 10)
	overlaps := 0
	for i := range ms {
		bi := boxAt(pos[i][0], pos[i][1], ms[i].W, ms[i].H)
		if outside(bi, W, H) > 0 {
			t.Errorf("label %d outside the image", i)
		}
		for j := i + 1; j < len(ms); j++ {
			if overlap(bi, boxAt(pos[j][0], pos[j][1], ms[j].W, ms[j].H)) > 0 {
				overlaps++
			}
		}
	}
	if overlaps > 0 {
		t.Errorf("%d overlapping label pairs", overlaps)
	}
}

func TestLayoutLabelsKeepsFixed(t *testing.T) {
	lx, ly := 300.0, 200.0
	pos := LayoutLabels([]Marker{{X: 100, Y: 100, W: 80, H: 24, LX: &lx, LY: &ly}}, 1000, 800, 10)
	if pos[0] != [2]float64{300, 200} {
		t.Fatalf("fixed label moved: %v", pos[0])
	}
}

func TestShortLabel(t *testing.T) {
	if got := shortLabel("101001-01-01-0001-003LV", "101001-01-01-0001"); got != "003LV" {
		t.Fatal(got)
	}
}
