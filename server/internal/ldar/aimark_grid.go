package ldar

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"strconv"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// MarkGrid draws a light 0–1000 coordinate grid on the copy of the photo sent to the vision
// model. Without it the model sometimes places every point of a photo with the same vertical
// offset (seen on the synthetic evaluation set); with ruled lines it reads positions instead of
// estimating them. The stored photo is never changed.
var MarkGrid = true

const markGridNote = "- 照片上叠加了浅色坐标网格：竖线、横线每 100 一条，边上标有刻度（0～1000）。先看组件落在哪一格，再按格内位置读出坐标。网格线不是管线，不要因为网格线标点。\n"

// gridOverlay returns the JPEG with the grid drawn on it.
func gridOverlay(src []byte) ([]byte, error) {
	im, err := jpeg.Decode(bytes.NewReader(src))
	if err != nil {
		return nil, err
	}
	b := im.Bounds()
	W, H := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, W, H))
	draw.Draw(dst, dst.Bounds(), im, b.Min, draw.Src)

	light := color.NRGBA{255, 255, 255, 120}
	dark := color.NRGBA{0, 0, 0, 70}
	line := func(x0, y0, x1, y1 int, c color.Color) {
		draw.Draw(dst, image.Rect(x0, y0, x1, y1), image.NewUniform(c), image.Point{}, draw.Over)
	}
	for i := 1; i < 10; i++ {
		x := W * i / 10
		y := H * i / 10
		line(x-1, 0, x, H, dark)
		line(x, 0, x+1, H, light)
		line(0, y-1, W, y, dark)
		line(0, y, W, y+1, light)
	}

	size := float64(W) / 75
	if size < 11 {
		size = 11
	}
	face, err := labelFont(size)
	if err != nil {
		return nil, err
	}
	defer face.Close()
	m := face.Metrics()
	asc, desc := m.Ascent.Ceil(), m.Descent.Ceil()
	label := func(s string, cx, top int, alignLeft bool) {
		tw := font.MeasureString(face, s).Ceil()
		x := cx - tw/2
		if alignLeft {
			x = cx
		}
		pad := 3
		box := image.Rect(x-pad, top, x+tw+pad, top+asc+desc+2)
		draw.Draw(dst, box, image.NewUniform(color.NRGBA{0, 0, 0, 150}), image.Point{}, draw.Over)
		d := &font.Drawer{Dst: dst, Src: image.NewUniform(color.White), Face: face, Dot: fixed.P(x, top+asc+1)}
		d.DrawString(s)
	}
	for i := 1; i < 10; i++ {
		v := strconv.Itoa(i * 100)
		label(v, W*i/10, 2, false)                                                      // top
		label(v, 3, H*i/10-(asc+desc+2)/2, true)                                        // left
		label(v, W*i/10, H-(asc+desc+2)-2, false)                                       // bottom
		label(v, W-3-font.MeasureString(face, v).Ceil()-3, H*i/10-(asc+desc+2)/2, true) // right
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 88}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
