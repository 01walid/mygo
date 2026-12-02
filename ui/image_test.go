package ui

import (
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/style"
)

var testSVG = MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="24" height="24"><circle cx="12" cy="12" r="10" fill="#ff0000"/></svg>`))

// pixel returns the color of the frame at p, in DIPs at scale 1.
func pixel(tt *Tester, p Point) color.RGBA {
	img := tt.Image()
	return img.RGBAAt(int(p.X), int(p.Y))
}

func TestImageShowsBitmapAndSVG(t *testing.T) {
	bm := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range bm.Pix {
		bm.Pix[i] = 0xff
	}
	for i := 0; i < len(bm.Pix); i += 4 {
		bm.Pix[i] = 0 // cyan
	}
	b := NewBitmap(bm)
	tt := NewTester(func(c *Context) {
		Row(c).Style(Style{Align: style.Start}).Children(func() {
			Image(c, b).Label("bitmap").Style(Style{Width: 40, Height: 40})
			Image(c, testSVG).Label("svg")
			Row(c).Style(Style{TextColor: style.RGB(0, 0, 255), FontSize: 20}).Children(func() {
				Icon(c, testSVG).Label("icon")
			})
		})
	}, 200, 100)
	if r := box(t, tt, "svg"); r.W != 24 || r.H != 24 {
		t.Errorf("svg box %v, want its own 24×24", r)
	}
	if r := box(t, tt, "icon"); r.H != 20 {
		t.Errorf("icon box %v, want as high as the font", r)
	}
	if c := pixel(tt, box(t, tt, "bitmap").Center()); c.R != 0 || c.G != 255 {
		t.Errorf("bitmap shows %v", c)
	}
	if c := pixel(tt, box(t, tt, "svg").Center()); c.R < 250 || c.G > 5 {
		t.Errorf("svg shows %v, want its own red", c)
	}
	if c := pixel(tt, box(t, tt, "icon").Center()); c.B < 250 || c.R > 5 {
		t.Errorf("icon shows %v, want the text's blue", c)
	}
}
