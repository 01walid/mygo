//go:build !mygo_noinspector

package ui

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// automationFixture is a view with what plugins/automation drives: a
// keyed button, keyed rows, a text input, a slider and a checkbox.
func automationFixture() (view func(c *Context), count *Signal[int], name *Signal[string], level *Signal[float64], dark *Signal[bool]) {
	count, name, level, dark = NewSignal(0), NewSignal(""), NewSignal(0.5), NewSignal(false)
	items := NewSignalFunc([]string{"one", "two"}, nil)
	view = func(c *Context) {
		Column(c).Children(func() {
			Button(c, "Add").Key("add").OnClick(func() { count.Update(func(n int) int { return n + 1 }) })
			For(c, items, func(s string) string { return s }, func(c *Context, s string) {
				Row(c).Children(func() { Button(c, "Row "+s) })
			})
			TextInput(c, name).Label("Name")
			Slider(c, level, 0, 1).Label("Level")
			Checkbox(c, dark, "Dark mode")
		})
	}
	return
}

// TestAutomationKeys: the keys an app gives elements, and those of the
// rows of a For, name elements assistive technology sees.
func TestAutomationKeys(t *testing.T) {
	view, _, _, _, _ := automationFixture()
	tt := NewTester(view, 400, 300)
	tree := tt.Access()
	keys := tt.e.automationKeys(tree)
	byKey := map[any]string{}
	for _, n := range tree.Nodes {
		if k, ok := keys[n.ID]; ok {
			byKey[k] = n.Label
		}
	}
	for k, label := range map[any]string{"add": "Add", "one": "Row one", "two": "Row two"} {
		if byKey[k] != label {
			t.Errorf("key %v names %q, not %q (keys %v)", k, byKey[k], label, byKey)
		}
	}
}

// TestAutomationActions: plugins/automation's actions, which come as
// assistive technology's, press, type into, step and check elements.
func TestAutomationActions(t *testing.T) {
	view, count, name, level, dark := automationFixture()
	tt := NewTester(view, 400, 300)
	id := func(label string) uint64 {
		for _, n := range tt.Access().Nodes {
			if n.Label == label {
				return n.ID
			}
		}
		t.Fatalf("no element %q", label)
		return 0
	}
	act := func(label string, a platform.AccessActionKind, text string, from, to int) {
		tt.send(platform.SurfaceEvent{Kind: platform.AccessAction, ID: id(label), Action: a, Text: text, From: from, To: to})
	}
	act("Add", platform.AccessPress, "", 0, 0)
	act("Add", platform.AccessPress, "", 0, 0)
	if count.Peek() != 2 {
		t.Errorf("two presses counted %d", count.Peek())
	}
	act("Name", platform.AccessSetValue, "Ada", 0, 0)
	if name.Peek() != "Ada" || !tt.Focused("Name") {
		t.Errorf("set to Ada, the input holds %q, focused %v", name.Peek(), tt.Focused("Name"))
	}
	act("Name", platform.AccessSelectText, "", 1, 3)
	act("Name", platform.AccessInsertText, "l", 0, 0)
	if name.Peek() != "Al" {
		t.Errorf("da replaced by l: %q", name.Peek())
	}
	act("Name", platform.AccessSetValue, "Grace", 0, 0)
	if name.Peek() != "Grace" {
		t.Errorf("set again: %q", name.Peek())
	}
	before := level.Peek()
	act("Level", platform.AccessIncrement, "", 0, 0)
	if level.Peek() <= before {
		t.Errorf("incremented, the slider went from %v to %v", before, level.Peek())
	}
	act("Level", platform.AccessDecrement, "", 0, 0)
	if level.Peek() != before {
		t.Errorf("decremented, the slider is at %v, not %v", level.Peek(), before)
	}
	act("Dark mode", platform.AccessPress, "", 0, 0)
	if !dark.Peek() || !tt.Checked("Dark mode") {
		t.Error("pressed, the checkbox is not checked")
	}
	act("Add", platform.AccessFocus, "", 0, 0)
	if !tt.Focused("Add") {
		t.Error("focus did not move to Add")
	}
}
