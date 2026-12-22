package ldar

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/files"
)

var (
	fontOnce sync.Once
	fontTTF  *opentype.Font
)

func labelFont(size float64) (font.Face, error) {
	var err error
	fontOnce.Do(func() { fontTTF, err = opentype.Parse(gobold.TTF) })
	if err != nil {
		return nil, err
	}
	return opentype.NewFace(fontTTF, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
}

// MarkedPoint is a point drawn on a photo; coordinates are 0..1 of the photo size.
type MarkedPoint struct {
	ID     string   `json:"id"`
	Label  string   `json:"label"`
	X      float64  `json:"x"`
	Y      float64  `json:"y"`
	LabelX *float64 `json:"label_x"`
	LabelY *float64 `json:"label_y"`
	Leak   bool     `json:"leak"`
}

// shortLabel is the part of the point code after the group code: 扩展号 + 物料状态 + 类型.
func shortLabel(code, groupCode string) string {
	if len(code) > len(groupCode)+1 && code[:len(groupCode)] == groupCode {
		return code[len(groupCode)+1:]
	}
	return code
}

// photoPoints loads the photo and the points marked on it.
func (s *Service) photoPoints(ctx context.Context, p *auth.Principal, photoID string) (string, string, []MarkedPoint, error) {
	if !p.Can(auth.PermLedgerRead) {
		return "", "", nil, app.ErrForbidden
	}
	if _, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "group_photo", photoID); err != nil {
		return "", "", nil, err
	}
	var sha, groupCode string
	if err := s.A.DB.QueryRow(ctx, `SELECT ph.file_sha256, g.code FROM group_photo ph JOIN point_group g ON g.id = ph.group_id WHERE ph.id = $1`, photoID).
		Scan(&sha, &groupCode); err != nil {
		return "", "", nil, err
	}
	rows, err := s.A.DB.Query(ctx, `SELECT pt.id::text, pt.code, pt.x, pt.y, pt.label_x, pt.label_y,
			EXISTS (SELECT 1 FROM repair r WHERE r.point_id = pt.id AND r.status IN ('open', 'attempted', 'delayed'))
		FROM point pt WHERE pt.photo_id = $1 AND NOT pt.removed AND pt.x IS NOT NULL AND pt.y IS NOT NULL ORDER BY pt.ext_no`, photoID)
	if err != nil {
		return "", "", nil, err
	}
	defer rows.Close()
	var pts []MarkedPoint
	for rows.Next() {
		var m MarkedPoint
		var code string
		if err := rows.Scan(&m.ID, &code, &m.X, &m.Y, &m.LabelX, &m.LabelY, &m.Leak); err != nil {
			return "", "", nil, err
		}
		m.Label = shortLabel(code, groupCode)
		pts = append(pts, m)
	}
	return sha, groupCode, pts, rows.Err()
}

// RenderMarked draws the points of a photo with their labels, as a JPEG no larger than maxSide.
// The photo itself is never changed; this is a view for printing and reports.
func (s *Service) RenderMarked(ctx context.Context, p *auth.Principal, photoID string, maxSide int) ([]byte, error) {
	sha, groupCode, pts, err := s.photoPoints(ctx, p, photoID)
	if err != nil {
		return nil, err
	}
	f, err := s.A.Files.Open(sha)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		return nil, app.Fail("image", "照片无法解码")
	}
	if maxSide <= 0 || maxSide > 4096 {
		maxSide = 2400
	}
	scaled := files.Resize(src, maxSide)
	b := scaled.Bounds()
	img := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(img, img.Bounds(), scaled, b.Min, draw.Src)
	return drawMarks(img, groupCode, pts)
}

// LabelLayout returns suggested label positions (0..1) for the points of a photo whose labels
// have not been placed by a person, for the marking editor.
func (s *Service) LabelLayout(ctx context.Context, p *auth.Principal, photoID string) ([]MarkedPoint, error) {
	sha, _, pts, err := s.photoPoints(ctx, p, photoID)
	if err != nil {
		return nil, err
	}
	info, err := s.A.Files.Lookup(ctx, sha)
	if err != nil || info.Width == 0 {
		return nil, app.Fail("image", "照片尺寸未知")
	}
	W, H := float64(info.Width), float64(info.Height)
	size := math.Max(12, math.Max(W, H)/90)
	face, err := labelFont(size)
	if err != nil {
		return nil, err
	}
	defer face.Close()
	ms := markers(pts, face, size, W, H)
	pos := LayoutLabels(ms, W, H, size*0.6)
	for i := range pts {
		lx, ly := pos[i][0]/W, pos[i][1]/H
		pts[i].LabelX, pts[i].LabelY = &lx, &ly
	}
	return pts, nil
}

func markers(pts []MarkedPoint, face font.Face, size, W, H float64) []Marker {
	ms := make([]Marker, len(pts))
	for i, pt := range pts {
		tw := float64(font.MeasureString(face, pt.Label).Ceil())
		m := Marker{X: pt.X * W, Y: pt.Y * H, W: tw + size*0.8, H: size * 1.5}
		if pt.LabelX != nil && pt.LabelY != nil {
			lx, ly := *pt.LabelX*W, *pt.LabelY*H
			m.LX, m.LY = &lx, &ly
		}
		ms[i] = m
	}
	return ms
}

var (
	colMarker = color.RGBA{0xE5, 0x39, 0x35, 0xFF}
	colLeak   = color.RGBA{0xFF, 0xD6, 0x00, 0xFF}
	colText   = color.RGBA{0x1A, 0x1A, 0x1A, 0xFF}
	colBox    = color.RGBA{0xFF, 0xFF, 0xFF, 0xE8}
)

func drawMarks(img *image.RGBA, groupCode string, pts []MarkedPoint) ([]byte, error) {
	W, H := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	size := math.Max(12, math.Max(W, H)/90)
	face, err := labelFont(size)
	if err != nil {
		return nil, err
	}
	defer face.Close()
	ms := markers(pts, face, size, W, H)
	r := size * 0.6
	pos := LayoutLabels(ms, W, H, r)
	lw := math.Max(2, size/7)
	for i, m := range ms {
		ring := colMarker
		if pts[i].Leak {
			ring = colLeak
		}
		bx := boxAt(pos[i][0], pos[i][1], m.W, m.H)
		ex, ey := edgePoint(bx, m.X, m.Y)
		line(img, m.X, m.Y, ex, ey, lw, ring)
		circle(img, m.X, m.Y, r, lw*1.3, ring)
	}
	for i, m := range ms {
		ring := colMarker
		if pts[i].Leak {
			ring = colLeak
		}
		bx := boxAt(pos[i][0], pos[i][1], m.W, m.H)
		fillRect(img, bx, colBox)
		strokeRect(img, bx, lw, ring)
		d := &font.Drawer{Dst: img, Src: image.NewUniform(colText), Face: face}
		tw := font.MeasureString(face, pts[i].Label)
		d.Dot = fixed.Point26_6{X: fixed.I(int(pos[i][0])) - tw/2, Y: fixed.I(int(pos[i][1] + size*0.36))}
		d.DrawString(pts[i].Label)
	}
	// caption: group code, bottom left
	if groupCode != "" {
		cw := float64(font.MeasureString(face, groupCode).Ceil())
		cb := box{size * 0.5, H - size*2.2, size*1.3 + cw, H - size*0.5}
		fillRect(img, cb, color.RGBA{0x1A, 0x1A, 0x1A, 0xD0})
		d := &font.Drawer{Dst: img, Src: image.NewUniform(color.White), Face: face}
		d.Dot = fixed.Point26_6{X: fixed.I(int(size * 0.9)), Y: fixed.I(int(H - size*0.95))}
		d.DrawString(groupCode)
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 88}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// edgePoint is where the line from (x, y) to the centre of b meets the border of b.
func edgePoint(b box, x, y float64) (float64, float64) {
	cx, cy := (b.x0+b.x1)/2, (b.y0+b.y1)/2
	dx, dy := x-cx, y-cy
	if dx == 0 && dy == 0 {
		return cx, cy
	}
	hw, hh := (b.x1-b.x0)/2, (b.y1-b.y0)/2
	t := math.Min(hw/math.Max(math.Abs(dx), 1e-9), hh/math.Max(math.Abs(dy), 1e-9))
	if t > 1 {
		t = 1
	}
	return cx + dx*t, cy + dy*t
}

func blend(img *image.RGBA, x, y int, c color.RGBA) {
	if !(image.Point{x, y}.In(img.Rect)) {
		return
	}
	if c.A == 0xFF {
		img.SetRGBA(x, y, c)
		return
	}
	o := img.RGBAAt(x, y)
	a := float64(c.A) / 255
	mix := func(s, d uint8) uint8 { return uint8(float64(s)*a + float64(d)*(1-a)) }
	img.SetRGBA(x, y, color.RGBA{mix(c.R, o.R), mix(c.G, o.G), mix(c.B, o.B), 0xFF})
}

func fillRect(img *image.RGBA, b box, c color.RGBA) {
	for y := int(b.y0); y < int(b.y1); y++ {
		for x := int(b.x0); x < int(b.x1); x++ {
			blend(img, x, y, c)
		}
	}
}

func strokeRect(img *image.RGBA, b box, w float64, c color.RGBA) {
	line(img, b.x0, b.y0, b.x1, b.y0, w, c)
	line(img, b.x1, b.y0, b.x1, b.y1, w, c)
	line(img, b.x1, b.y1, b.x0, b.y1, w, c)
	line(img, b.x0, b.y1, b.x0, b.y0, w, c)
}

// line draws a thick segment by filling the pixels within w/2 of it.
func line(img *image.RGBA, x0, y0, x1, y1, w float64, c color.RGBA) {
	h := w / 2
	minX, maxX := int(math.Min(x0, x1)-h-1), int(math.Max(x0, x1)+h+1)
	minY, maxY := int(math.Min(y0, y1)-h-1), int(math.Max(y0, y1)+h+1)
	dx, dy := x1-x0, y1-y0
	l2 := dx*dx + dy*dy
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			t := 0.0
			if l2 > 0 {
				t = math.Max(0, math.Min(1, ((px-x0)*dx+(py-y0)*dy)/l2))
			}
			if math.Hypot(px-(x0+t*dx), py-(y0+t*dy)) <= h {
				blend(img, x, y, c)
			}
		}
	}
}

func circle(img *image.RGBA, cx, cy, r, w float64, c color.RGBA) {
	for y := int(cy - r - w); y <= int(cy+r+w); y++ {
		for x := int(cx - r - w); x <= int(cx+r+w); x++ {
			d := math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)
			if math.Abs(d-r) <= w/2 {
				blend(img, x, y, c)
			}
		}
	}
}
