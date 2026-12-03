package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// TestAccessActions checks what the access tree offers assistive
// technology to do to each element, which the platforms gate their
// actions on (VoiceOver's press, UIA's patterns, ATK's actions): pressing
// buttons, focusing what takes the focus, stepping sliders, setting the
// text of inputs, and scrolling into view what a scroll container holds;
// an unavailable button only focused, a disabled one nothing, and a
// read-only input no new value.
func TestAccessActions(t *testing.T) {
	text, fixed := NewSignal("hello"), NewSignal("fixed")
	level := NewSignal(0.5)
	tt := NewTester(func() {
		Column().Style(Style{Height: 200, Overflow: style.Scroll}).Children(func() {
			Button("Save").OnClick(func() {})
			Button("Delete").AccessDisabled(true).OnClick(func() {})
			Button("Close").Disabled(true).OnClick(func() {})
			Slider(level, 0, 1).Label("Level")
			TextInput(text).Label("Name")
			TextInput(fixed).Label("Fixed").ReadOnly(true)
			Box().Style(Style{Height: 600})
		})
	}, 300, 200)
	tt.Frame()
	tree := tt.e.accessTree()
	actions := func(label string) platform.AccessActions {
		t.Helper()
		for _, n := range tree.Nodes {
			if n.Label == label {
				return n.Actions
			}
		}
		t.Fatalf("no %q in the tree", label)
		return 0
	}
	const (
		focus  = platform.ActionFocus
		press  = platform.ActionPress
		scroll = platform.ActionScrollIntoView
		step   = platform.ActionIncrement | platform.ActionDecrement
		set    = platform.ActionSetValue
	)
	for _, c := range []struct {
		label     string
		want, not platform.AccessActions
	}{
		{"Save", focus | press | scroll, set | step},
		{"Delete", focus | scroll, press},
		{"Close", 0, focus | press | scroll},
		{"Level", focus | step | scroll, set},
		{"Name", focus | set | scroll, step},
		{"Fixed", focus | scroll, set},
	} {
		got := actions(c.label)
		if got&c.want != c.want || got&c.not != 0 {
			t.Errorf("%s: actions %b, want %b and none of %b", c.label, got, c.want, c.not)
		}
	}
}
