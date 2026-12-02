package ui

import "testing"

// A path filled with a linear gradient shows its first color at the start
// of the line and its last at its end, whichever way the line goes.
func TestFillPathGradient(t *testing.T) {
	for _, tc := range []struct {
		g          LinearGradient
		start, end [2]int
	}{
		{LinearGradient{From: RGB(255, 0, 0), To: RGB(0, 0, 255), Angle: 90}, [2]int{12, 50}, [2]int{88, 50}},
		{LinearGradient{Stops: []GradientStop{{RGB(255, 0, 0), 0}, {RGB(0, 0, 255), 1}}, Angle: 180}, [2]int{50, 12}, [2]int{50, 88}},
	} {
		tt := NewTester(func(c *Context) {
			Box(c).Style(Style{Width: 100, Height: 100}).Draw(func(p *Painter, r Rect) {
				var path Path
				path.MoveTo(r.X+10, r.Y+10).LineTo(r.X+90, r.Y+10).LineTo(r.X+90, r.Y+90).LineTo(r.X+10, r.Y+90).Close()
				p.FillPathGradient(&path, tc.g)
			})
		}, 100, 100)
		img := tt.Image()
		at := func(pt [2]int) (r, b uint8) {
			i := img.PixOffset(pt[0], pt[1])
			return img.Pix[i], img.Pix[i+2]
		}
		if r, b := at(tc.start); r < 200 || b > 60 {
			t.Errorf("%+v: the start is r %d b %d, want red", tc.g, r, b)
		}
		if r, b := at(tc.end); b < 200 || r > 60 {
			t.Errorf("%+v: the end is r %d b %d, want blue", tc.g, r, b)
		}
	}
}

// Render draws a view without a window, at the scale it is given.
func TestRender(t *testing.T) {
	img := Render(func(c *Context) {
		c.Root().Style(Style{Background: Transparent})
		Box(c).Style(Style{Width: 10, Height: 10, Background: RGB(255, 0, 0)})
	}, 20, 20, 2)
	if img.Bounds().Dx() != 40 {
		t.Fatalf("rendered %v", img.Bounds())
	}
	if i := img.PixOffset(5, 5); img.Pix[i] != 255 || img.Pix[i+3] != 255 {
		t.Errorf("the box is %v", img.Pix[i:i+4])
	}
	if i := img.PixOffset(30, 30); img.Pix[i+3] != 0 {
		t.Errorf("the transparent root is %v", img.Pix[i:i+4])
	}
}
