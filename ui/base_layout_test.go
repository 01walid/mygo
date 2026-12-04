package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// TestBasesKeepTheirSize: the bases that kept their size before 1.0 keep
// it in a column too short for them, as a sidebar's: a button, a check
// box, a switch, a radio, a toggle, a list of tabs and its tabs, a
// segmented control and its segments, and a
// collapsible's trigger, which is a row, as it was, and its panel.
func TestBasesKeepTheirSize(t *testing.T) {
	on, state, tab, open := NewSignal(false), NewSignal(CheckOff), NewSignal(0), NewSignal(false)
	choice := NewSignal(1)
	square := func(name string) func() {
		return func() {
			Box().Style(Style{Width: 30, Height: 30}).Label(name + " a")
			Box().Style(Style{Width: 30, Height: 30}).Label(name + " b")
		}
	}
	names := []string{"button", "checkbox", "checkstate", "switch", "radio", "toggle", "tab", "segment", "collapsible", "accordion"}
	tt := NewTester(func() {
		Column().Style(Style{Height: 60, Width: 300, Align: style.Start}).Children(func() {
			ButtonBase().Label("button").Children(square("button"))
			CheckboxBase(on).Label("checkbox").Children(square("checkbox"))
			CheckboxStateBase(state).Label("checkstate").Children(square("checkstate"))
			SwitchBase(on).Label("switch").Children(square("switch"))
			RadioBase(choice, 1).Label("radio").Children(square("radio"))
			ToggleBase(on).Label("toggle").Children(square("toggle"))
			tb := TabsBase(tab)
			tb.List.Label("tabs").Children(func() { tb.Tab().Label("tab").Children(square("tab")) })
			sg := SegmentedBase(tab)
			sg.Group.Label("segments").Children(func() { sg.Segment().Label("segment").Children(square("segment")) })
			co := CollapsibleBase(open)
			co.Trigger.Label("collapsible").Children(square("collapsible"))
			co.Panel(func(p Element) { p.Label("panel").Children(square("panel")) })
			acc := AccordionBase()
			acc.Root.Children(func() {
				it := acc.Item(open)
				it.Trigger.Label("accordion").Children(square("accordion"))
			})
		})
	}, 400, 600)
	for _, name := range names {
		if r := box(t, tt, name); r.H != 30 {
			t.Errorf("%s is %v high in a column too short for it, want 30", name, r.H)
		}
	}
	open.Set(true)
	tt.Frame()
	if r := box(t, tt, "panel"); r.H != 60 {
		t.Errorf("a collapsible's panel is %v high in a column too short for it, want 60", r.H)
	}
	for _, name := range []string{"tabs", "segments"} {
		if r := box(t, tt, name); r.H != 30 {
			t.Errorf("the %s are %v high in a column too short for them, want 30", name, r.H)
		}
	}
	for _, name := range []string{"collapsible", "accordion"} {
		a, b := box(t, tt, name+" a"), box(t, tt, name+" b")
		if b.X < a.X+a.W || b.Y != a.Y {
			t.Errorf("%s's trigger stacks its children: %v and %v", name, a, b)
		}
	}
}
