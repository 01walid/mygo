package ui

import (
	"image"
	"testing"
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
