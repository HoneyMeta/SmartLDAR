package ldar

import "math"

// Marker is a seal point on a photo, in pixels, with the size of its label.
type Marker struct {
	X, Y   float64
	W, H   float64  // label box size
	LX, LY *float64 // label centre fixed by a person; nil lets the layout choose
}

type box struct{ x0, y0, x1, y1 float64 }

func boxAt(cx, cy, w, h float64) box { return box{cx - w/2, cy - h/2, cx + w/2, cy + h/2} }

func overlap(a, b box) float64 {
	w := math.Min(a.x1, b.x1) - math.Max(a.x0, b.x0)
	h := math.Min(a.y1, b.y1) - math.Max(a.y0, b.y0)
	if w <= 0 || h <= 0 {
		return 0
	}
	return w * h
}

func outside(a box, w, h float64) float64 {
	in := overlap(a, box{0, 0, w, h})
	return (a.x1-a.x0)*(a.y1-a.y0) - in
}

// segmentsCross reports whether segment p1-p2 crosses q1-q2.
func segmentsCross(p1x, p1y, p2x, p2y, q1x, q1y, q2x, q2y float64) bool {
	d := func(ax, ay, bx, by, cx, cy float64) float64 { return (bx-ax)*(cy-ay) - (by-ay)*(cx-ax) }
	d1 := d(q1x, q1y, q2x, q2y, p1x, p1y)
	d2 := d(q1x, q1y, q2x, q2y, p2x, p2y)
	d3 := d(p1x, p1y, p2x, p2y, q1x, q1y)
	d4 := d(p1x, p1y, p2x, p2y, q2x, q2y)
	return ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) && ((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0))
}

// LayoutLabels places each free label near its marker so that labels avoid each other, the
// markers and the image border, and leader lines do not cross. Fixed labels keep their place.
// The result holds label centres in pixels, in the order of ms.
func LayoutLabels(ms []Marker, imgW, imgH, markerR float64) [][2]float64 {
	out := make([][2]float64, len(ms))
	var placed []box
	type leader struct{ x0, y0, x1, y1 float64 }
	var leaders []leader
	markerBox := make([]box, len(ms))
	for i, m := range ms {
		markerBox[i] = boxAt(m.X, m.Y, 2*markerR+4, 2*markerR+4)
	}
	free := make([]int, 0, len(ms))
	for i, m := range ms {
		if m.LX != nil && m.LY != nil {
			out[i] = [2]float64{*m.LX, *m.LY}
			placed = append(placed, boxAt(*m.LX, *m.LY, m.W, m.H))
			leaders = append(leaders, leader{m.X, m.Y, *m.LX, *m.LY})
			continue
		}
		free = append(free, i)
	}
	// Crowded markers first: they have the fewest good places.
	crowd := func(i int) int {
		n := 0
		for j, m := range ms {
			if j != i && math.Hypot(m.X-ms[i].X, m.Y-ms[i].Y) < 4*ms[i].H {
				n++
			}
		}
		return n
	}
	for a := 1; a < len(free); a++ {
		for b := a; b > 0 && crowd(free[b]) > crowd(free[b-1]); b-- {
			free[b], free[b-1] = free[b-1], free[b]
		}
	}
	dirs := [][2]float64{{1, 0}, {0, -1}, {-1, 0}, {0, 1}, {0.7, -0.7}, {-0.7, -0.7}, {-0.7, 0.7}, {0.7, 0.7},
		{0.92, -0.38}, {-0.92, -0.38}, {-0.92, 0.38}, {0.92, 0.38}, {0.38, -0.92}, {-0.38, -0.92}, {-0.38, 0.92}, {0.38, 0.92}}
	for _, i := range free {
		m := ms[i]
		best, bestCost := [2]float64{m.X + markerR + m.W/2 + 6, m.Y}, math.Inf(1)
		for step := 1; step <= 5; step++ {
			for _, d := range dirs {
				// distance from the marker to the box edge along the direction, plus a gap
				reach := markerR + 6 + float64(step-1)*m.H*1.2
				cx := m.X + d[0]*(reach+m.W/2*math.Abs(d[0]))
				cy := m.Y + d[1]*(reach+m.H/2*math.Abs(d[1]))
				b := boxAt(cx, cy, m.W, m.H)
				cost := float64(step) * m.H * 0.5
				for _, q := range placed {
					cost += overlap(b, q) * 4
				}
				for j, q := range markerBox {
					if j != i {
						cost += overlap(b, q) * 6
					}
				}
				cost += outside(b, imgW, imgH) * 10
				for _, l := range leaders {
					if segmentsCross(m.X, m.Y, cx, cy, l.x0, l.y0, l.x1, l.y1) {
						cost += m.W * m.H * 0.6
					}
				}
				if cost < bestCost {
					bestCost, best = cost, [2]float64{cx, cy}
				}
			}
			if bestCost < float64(step)*m.H*0.5+1 {
				break // free spot found at this distance
			}
		}
		out[i] = best
		placed = append(placed, boxAt(best[0], best[1], m.W, m.H))
		leaders = append(leaders, leader{m.X, m.Y, best[0], best[1]})
	}
	return out
}
