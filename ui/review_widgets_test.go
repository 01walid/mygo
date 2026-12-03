package ui

import (
	"image"
	"testing"
	"time"
)

// Typing that swaps the options for as many others highlights the first
// of the new ones, which Enter chooses.
func TestComboboxSameCountFilter(t *testing.T) {
	sel := NewSignal("")
	opts := []string{"ax", "ay", "az", "bx", "by", "bz"}
	tt := NewTester(func() {
		Combobox(sel, opts).Label("Pick")
	}, 400, 400)
	tt.Focus("Pick")
	tt.Type("a")
	tt.Frame()
	tt.Key(Cmd, KeyA)
	tt.Type("b")
	tt.Frame()
	tt.Key(0, KeyEnter)
	if sel.Peek() != "bx" {
		t.Errorf("Enter chose %q, want bx", sel.Peek())
	}
}

// A bitmap that never changes forgets the Images showing it as they go.
func TestStaticBitmapForgetsImages(t *testing.T) {
	bmp := NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	on := NewSignal(true)
	tt := NewTester(func() {
		Show(on, func() { Image(bmp) })
	}, 100, 100)
	for range 3 {
		on.Set(false)
		tt.Frame()
		on.Set(true)
		tt.Frame()
	}
	if len(bmp.views) != 1 {
		t.Errorf("the bitmap holds %d views, want 1", len(bmp.views))
	}
	on.Set(false)
	if len(bmp.views) != 0 {
		t.Errorf("the bitmap holds %d views with none shown", len(bmp.views))
	}
}

// A page replaced slides away as the new one comes, and the window keeps
// no inert root of a page gone.
func TestRouterReplaceSlides(t *testing.T) {
	r := NewRouter("/a")
	tt := NewTester(func() {
		r.View(func(rt *Route) {
			switch {
			case rt.Match("/a"):
				Text("Page a")
			case rt.Match("/a/b"):
				Text("Page b")
			}
		})
	}, 400, 300)
	r.Replace("/a/b")
	tt.Frame()
	if !tt.HasText("Page a") || !tt.HasText("Page b") {
		t.Errorf("mid-way, %q: the page replaced does not slide away", tt.Texts())
	}
	for _, id := range tt.e.inertRoots {
		if tt.e.n(id).flags&flagRemoved != 0 {
			t.Errorf("inert root %d is gone", id)
		}
	}
	tt.Advance(2 * time.Second)
	if tt.HasText("Page a") || len(tt.e.inertRoots) != 0 {
		t.Errorf("settled: %q, inert roots %v", tt.Texts(), tt.e.inertRoots)
	}
}
