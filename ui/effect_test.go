package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// layerSpy is an effect that draws nothing, and counts what it is asked
// to paint.
type layerSpy struct{ paints int }

func (s *layerSpy) EffectMargin() Point { return Point{X: 3, Y: 3} }

func (s *layerSpy) PaintEffect(p *Painter, box Rect, content *Bitmap, inset Point) { s.paints++ }

// The bitmap of an element's effect is drawn anew as it changes, so
// renderers may free its texture once frames stop drawing it; a Repaint
// of the effect alone paints it from the bitmap as it is.
func TestEffectLayerTransient(t *testing.T) {
	fx := &layerSpy{}
	var el Element
	tt := NewTester(func() {
		el = sized(50, 20, Style{Background: gBlue}).Effect(fx)
	}, 100, 100)
	st := layerOf(tt, el)
	if st == nil || st.img == nil || !st.img.Transient {
		t.Fatalf("layer %+v, not transient", st)
	}
	before, paints := tt.Stats(), fx.paints
	el.Repaint()
	tt.Frame()
	if d := diff(tt.Stats(), before); d.Layers != 0 || fx.paints != paints+1 {
		t.Errorf("a Repaint rendered the layer %d times and painted the effect %d, want 0 and 1", d.Layers, fx.paints-paints)
	}
	el.Effect(nil)
	tt.Frame()
	if layerOf(tt, el) != nil {
		t.Error("the layer outlived its effect")
	}
}

// imageEffect draws its content as an image, through ImageRegion or
// Image, over the box and its margin.
type imageEffect struct{ region bool }

func (imageEffect) EffectMargin() Point { return Point{X: 3, Y: 3} }

func (fx imageEffect) PaintEffect(p *Painter, box Rect, content *Bitmap, inset Point) {
	s := p.Scale()
	w, h := content.Size()
	area := Rect{X: box.X - inset.X/s, Y: box.Y - inset.Y/s, W: float32(w) / s, H: float32(h) / s}
	if fx.region {
		p.ImageRegion(content, Rect{W: float32(w), H: float32(h)}, area, ImageOptions{})
	} else {
		p.Image(content, area, FillBox)
	}
}

// An effect drawing its content as an image draws the content where it
// lies.
func TestEffectDrawsItsPart(t *testing.T) {
	for _, region := range []bool{true, false} {
		img := NewTester(func() {
			Box().Style(Style{Width: style.Fill, Height: style.Fill, Background: gWhite, Padding: style.Pad(10), Align: style.Start}).Children(func() {
				sized(70, 20, Style{Background: gRed}).Effect(imageEffect{region})
			})
		}, 200, 100).Image()
		for _, x := range []int{12, 45, 77} { // the box spans 10 to 80
			if p := img.RGBAAt(x, 20); p.R != 255 || p.G > 10 {
				t.Errorf("region %v: at x %d %v, want red", region, x, p)
			}
		}
		if p := img.RGBAAt(85, 20); p.G < 245 {
			t.Errorf("region %v: beyond the box %v, want white", region, p)
		}
	}
}

// What an element with an effect paints beyond its box and the effect's
// margin is not drawn into its layer.
func TestEffectLayerClipsOverflow(t *testing.T) {
	img := NewTester(func() {
		Box().Style(Style{Width: style.Fill, Height: style.Fill, Background: gWhite, Padding: style.Pad(10), Align: style.Start}).Children(func() {
			sized(70, 20, Style{}).Effect(imageEffect{true}).Children(func() {
				sized(60, 20, Style{Position: style.Absolute, Left: 60, Top: 0, Background: gRed})
			})
		})
	}, 300, 100).Image()
	if p := img.RGBAAt(81, 20); p.R != 255 || p.G > 10 { // the margin, from 80 to 83
		t.Errorf("in the margin %v, want red", p)
	}
	if p := img.RGBAAt(100, 20); p.G < 245 {
		t.Errorf("beyond the margin %v, want white", p)
	}
}
