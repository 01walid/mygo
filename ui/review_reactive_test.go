package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A read in the body of a Show's branch or a For's row never updates,
// as one in a component's: the Tester reports both.
func TestUntrackedReadInsideFlow(t *testing.T) {
	n := NewSignal(1)
	on := NewSignal(true)
	items := NewSignalFunc([]int{1}, nil)
	tt := NewTester(func() {
		Show(on, func() { n.Get() })
		For(items, func(int) int { return 0 }, func(int) { n.Get() })
	}, 200, 100)
	if u := tt.Untracked(); len(u) != 2 {
		t.Errorf("untracked reads: %v, want the Show's and the For's", u)
	}
}

// A binding of an element made by another component, which outlives
// the element, leaves the node its id comes to name alone.
func TestBindingOutlivesElement(t *testing.T) {
	on := NewSignal(true)
	other := NewSignal(false)
	w := NewSignal[float32](10)
	label := NewSignal("a")
	var inner Element
	tt := NewTester(func() {
		Show(on, func() { inner = Text("inner") })
		inner.Style(func() Style { return Style{Width: style.Px(w.Get())} }).Label(label)
		Show(other, func() { Text("other") })
	}, 300, 100)
	on.Set(false)
	tt.Frame()
	other.Set(true)
	tt.Frame()
	w.Set(50)
	label.Set("b")
	tt.Frame()
	if r, ok := tt.Find("other"); !ok || r.W == 50 {
		t.Errorf("other at %v (found %v): the binding styled it", r, ok)
	}
	if _, ok := tt.AccessNamed("b"); ok {
		t.Error("the binding labelled another element")
	}
}

// For and List take items of an interface type whose values do not
// compare, as slices in an any: such an item counts as changed.
func TestForNonComparableInterfaceItems(t *testing.T) {
	items := NewSignalFunc([]any{[]int{1}}, nil)
	tt := NewTester(func() {
		For(items, func(any) int { return 0 }, func(any) { Text("row") })
		List(items, func(any) int { return 0 }, func(any, ListRow) { Text("item") })
	}, 300, 300)
	items.Set([]any{[]int{2}})
	tt.Frame()
	if _, ok := tt.Find("row"); !ok {
		t.Error("no row")
	}
}
