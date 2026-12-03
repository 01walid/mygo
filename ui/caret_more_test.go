package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// The window taking the keyboard back blinks no caret for an element
// with the focus that has none, nor for a read-only input, while an
// input still blinks.
func TestNoBlinkWithoutACaret(t *testing.T) {
	v := NewSignal("text")
	tt := NewTester(func() {
		Column().Children(func() {
			TextInput(v).Label("field")
			TextInput(v).ReadOnly(true).Label("shown")
			Button("other")
		})
	}, 400, 200)
	away := func() {
		tt.send(platform.SurfaceEvent{Kind: platform.SurfaceBlur})
		tt.send(platform.SurfaceEvent{Kind: platform.SurfaceFocus})
		tt.Frame()
	}
	tt.Focus("other")
	away()
	if tt.e.blink.cancel != nil {
		t.Error("a button with the focus blinks once the window has the keyboard again")
	}
	tt.Focus("shown")
	tt.Frame()
	if tt.e.blink.cancel != nil {
		t.Error("a read-only input blinks")
	}
	tt.Focus("field")
	tt.Frame()
	away()
	if tt.e.blink.cancel == nil {
		t.Error("the input with the focus does not blink once the window has the keyboard again")
	}
}
