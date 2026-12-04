package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// TestPopoverLastPressDecides: of presses that come between two frames,
// as a page's presses reach the window, the last decides whether the
// popover is open: one elsewhere and then on its anchor leaves it open,
// one on the anchor and then elsewhere closes it.
func TestPopoverLastPressDecides(t *testing.T) {
	open, behind := NewSignal(false), 0
	tt := NewTester(func() {
		Row().Style(Style{Padding: style.Pad(10), Gap: 100, Align: style.Start}).Children(func() {
			more := ButtonBase().Label("more").Style(Style{Width: 60, Height: 20}).OnClick(func() { open.Set(true) })
			ButtonBase().Label("behind").Style(Style{Width: 60, Height: 20}).OnClick(func() { behind++ })
			PopoverBase(more, open, func(Element) {
				ButtonBase().Label("item").Style(Style{Width: 80, Height: 20})
			})
		})
	}, 400, 300)
	press := func(r Rect) {
		x, y := float64(r.X+r.W/2), float64(r.Y+r.H/2)
		tt.send(platform.SurfaceEvent{Kind: platform.PointerMove, X: x, Y: y})
		tt.send(platform.SurfaceEvent{Kind: platform.PointerDown, X: x, Y: y, Clicks: 1})
		tt.send(platform.SurfaceEvent{Kind: platform.PointerUp, X: x, Y: y})
	}
	more, _ := tt.Find("more")
	elsewhere, _ := tt.Find("behind")
	press(elsewhere)
	press(more)
	tt.Frame()
	tt.Frame()
	if !open.Peek() || behind != 1 {
		t.Fatalf("a press elsewhere then on the anchor: open %v, behind clicked %d times", open.Peek(), behind)
	}
	// Then a press elsewhere closes it.
	press(more)
	press(elsewhere)
	tt.Frame()
	tt.Frame()
	if open.Peek() {
		t.Error("a press on the anchor then elsewhere left the popover open")
	}
}

// TestWebViewOpacity: a web view in an element at half opacity punches a
// hole of half the white under it, which blends the page with it, the page
// itself staying opaque, or it would fade twice; over nothing painted, the
// page itself fades.
func TestWebViewOpacity(t *testing.T) {
	page := newTestWebView()
	opacity := func(tt *Tester) (float64, int) {
		p, ok := webPlaced(tt, page)
		if !ok {
			return -1, len(tt.h.plat.placed)
		}
		return p.Opacity, len(tt.h.plat.placed)
	}
	opaque := NewTester(func() {
		Box().Style(Style{Width: style.Fill, Height: style.Fill, Background: style.RGB(255, 255, 255)}).Children(func() {
			Box().Style(Style{Width: style.Fill, Height: style.Fill, Padding: style.Pad(20), Opacity: style.Frac(0.5)}).Children(func() {
				WebView(page).Style(Style{Grow: 1})
			})
		})
	}, 200, 140)
	img := opaque.Image()
	o := img.PixOffset(100, 70)
	if c := img.Pix[o : o+4]; c[3] < 126 || c[3] > 129 {
		t.Errorf("the hole of a web view at half opacity is %v: want half the white under it", c)
	}
	if op, n := opacity(opaque); n != 1 || op != 1 {
		t.Errorf("placed %d web views at %v over an opaque background: want one at 1, the hole fading for it", n, op)
	}
	clear := NewTester(func() {
		cur().Root().Style(Style{Background: style.Transparent})
		Box().Style(Style{Width: style.Fill, Height: style.Fill, Padding: style.Pad(20), Opacity: style.Frac(0.5)}).Children(func() {
			WebView(page).Style(Style{Grow: 1})
		})
	}, 200, 140)
	if op, n := opacity(clear); n != 1 || op != 0.5 {
		t.Errorf("placed %d web views at %v: want one at 0.5 over nothing painted", n, op)
	}
	// Over a panel painted through, as a flyout's fading over a live
	// parent window, the hole blends the page with the panel as it does
	// with an opaque one: fading the page too would fade it twice, and
	// leave the white of the panel hazing through.
	through := NewTester(func() {
		cur().Root().Style(Style{Background: style.Transparent})
		Box().Style(Style{Width: style.Fill, Height: style.Fill, Background: style.RGBA(255, 255, 255, 128), Padding: style.Pad(20), Opacity: style.Frac(0.5)}).Children(func() {
			WebView(page).Style(Style{Grow: 1})
		})
	}, 200, 140)
	if op, n := opacity(through); n != 1 || op != 1 {
		t.Errorf("placed %d web views at %v: want one at 1 over the panel painted under it", n, op)
	}
	// One the content faded out nothing of shows: its place carries an
	// opacity of none, for the host to fade the page away by.
	none := NewTester(func() {
		Box().Style(Style{Width: style.Fill, Height: style.Fill, Background: style.RGB(255, 255, 255)}).Children(func() {
			Box().Style(Style{Width: style.Fill, Height: style.Fill, Padding: style.Pad(20), Opacity: style.Frac(0)}).Children(func() {
				WebView(page).Style(Style{Grow: 1})
			})
		})
	}, 200, 140)
	if op, n := opacity(none); n != 1 || op != 0 {
		t.Errorf("placed %d web views at %v: want one faded out", n, op)
	}
	// Faded out after it showed, and back.
	fade := NewSignal(float32(1))
	fading := NewTester(func() {
		cur().Root().Style(Style{Background: style.Transparent})
		Box().Style(func() Style {
			return Style{Width: style.Fill, Height: style.Fill, Padding: style.Pad(20), Opacity: style.Frac(fade.Get())}
		}).Children(func() {
			WebView(page).Style(Style{Grow: 1})
		})
	}, 200, 140)
	for _, f := range []float32{1, 0.5, 0, 1} {
		fade.Set(f)
		fading.Frame()
		if op, n := opacity(fading); n != 1 || op != float64(f) {
			t.Errorf("faded to %v: placed %d web views at %v", f, n, op)
		}
	}
}
