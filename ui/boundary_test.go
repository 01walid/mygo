package ui

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// A panic in making the boundary's elements shows the fallback in their
// place, and what is around it stays.
func TestErrorBoundaryBody(t *testing.T) {
	var got error
	tt := NewTester(func() {
		Text("before")
		ErrorBoundary(func(err error, reset func()) {
			got = err
			Text("failed: " + err.Error())
		}, func() {
			Text("half")
			panic("boom")
		})
		Text("after")
	}, 200, 200)
	if want := []string{"before", "failed: boom", "after"}; !slices.Equal(tt.Texts(), want) {
		t.Errorf("texts %q, want %q", tt.Texts(), want)
	}
	var pe *PanicError
	if !errors.As(got, &pe) || pe.Value != "boom" || !strings.Contains(string(pe.Stack), "boundary_test.go") {
		t.Errorf("fallback got %#v, want a *PanicError of boom with its stack", got)
	}
}

// A binding deep inside that panics later takes the boundary's elements
// away, stops its memos and effects, and reset makes them anew.
func TestErrorBoundaryLaterAndReset(t *testing.T) {
	n := NewSignal(1)
	effects := 0
	var reset func()
	tt := NewTester(func() {
		ErrorBoundary(func(err error, r func()) {
			reset = r
			Text("failed: " + err.Error())
		}, func() {
			Column().Children(func() {
				Show(true, func() {
					m := NewMemo(func() int {
						if n.Get() < 0 {
							panic("negative")
						}
						return n.Get() * 2
					})
					Text(func() string { return strconv.Itoa(m.Get()) })
				})
			})
			Effect(func() { n.Get(); effects++ })
		})
		Text("after")
	}, 200, 200)
	if want := []string{"2", "after"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts %q, want %q", tt.Texts(), want)
	}
	n.Set(-1)
	tt.Frame()
	if want := []string{"failed: negative", "after"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts %q after the panic, want %q", tt.Texts(), want)
	}
	before := effects
	n.Set(-2)
	if effects != before {
		t.Error("an effect of the failed elements still runs")
	}
	n.Set(3)
	reset()
	tt.Frame()
	if want := []string{"6", "after"}; !slices.Equal(tt.Texts(), want) {
		t.Errorf("texts %q after reset, want %q", tt.Texts(), want)
	}
	n.Set(4)
	tt.Frame()
	if want := []string{"8", "after"}; !slices.Equal(tt.Texts(), want) {
		t.Errorf("texts %q after a change, want %q", tt.Texts(), want)
	}
	// Failing again shows the fallback again.
	n.Set(-1)
	tt.Frame()
	if want := []string{"failed: negative", "after"}; !slices.Equal(tt.Texts(), want) {
		t.Errorf("texts %q after failing again, want %q", tt.Texts(), want)
	}
}

// The innermost boundary takes a panic; one of a fallback goes to the
// boundary around.
func TestErrorBoundaryNested(t *testing.T) {
	inner := NewSignal(false)
	fallbackFails := false
	tt := NewTester(func() {
		ErrorBoundary(func(err error, _ func()) { Text("outer: " + err.Error()) }, func() {
			Text("outer content")
			ErrorBoundary(func(err error, _ func()) {
				if fallbackFails {
					panic("fallback " + err.Error())
				}
				Text("inner: " + err.Error())
			}, func() {
				Text(func() string {
					if inner.Get() {
						panic("bad")
					}
					return "inner content"
				})
			})
		})
	}, 200, 200)
	inner.Set(true)
	tt.Frame()
	if want := []string{"outer content", "inner: bad"}; !slices.Equal(tt.Texts(), want) {
		t.Errorf("texts %q, want %q", tt.Texts(), want)
	}
	fallbackFails = true
	inner.Set(false)
	tt2 := NewTester(func() {
		ErrorBoundary(func(err error, _ func()) { Text("outer: " + err.Error()) }, func() {
			ErrorBoundary(func(err error, _ func()) { panic("fallback " + err.Error()) }, func() { panic("bad") })
		})
	}, 200, 200)
	if want := []string{"outer: fallback bad"}; !slices.Equal(tt2.Texts(), want) {
		t.Errorf("texts %q, want %q", tt2.Texts(), want)
	}
}

// A panic outside any boundary goes on, and one in an event handler is
// not a boundary's.
func TestErrorBoundaryLeavesOtherPanics(t *testing.T) {
	n := NewSignal(0)
	NewTester(func() {
		Text(func() string {
			if n.Get() == 1 {
				panic("unbounded")
			}
			return "x"
		})
	}, 100, 100)
	if got := panicText(func() { n.Set(1) }); got != "unbounded" {
		t.Errorf("a panic outside any boundary: %q, want it to go on", got)
	}
	tt := NewTester(func() {
		ErrorBoundary(func(err error, _ func()) { Text("caught") }, func() {
			Button("go").OnClick(func() { panic("in a handler") })
		})
	}, 100, 100)
	if got := panicText(func() { tt.Click("go") }); got != "in a handler" {
		t.Errorf("a panic in a handler: %q, want it to go on", got)
	}
	if tt.HasText("caught") {
		t.Error("the boundary took a handler's panic")
	}
}

// A panic in one of 100 rows' boundaries makes that row's elements anew,
// and nothing of the others.
func TestErrorBoundaryRowsBudget(t *testing.T) {
	vals := make([]*Signal[int], 100)
	for i := range vals {
		vals[i] = NewSignal(i)
	}
	ids := make([]int, 100)
	for i := range ids {
		ids[i] = i
	}
	resets := make([]func(), 100)
	tt := NewTester(func() {
		Column().Children(func() {
			For(ids, func(i int) int { return i }, func(i int) {
				ErrorBoundary(func(err error, reset func()) {
					resets[i] = reset
					Text("row failed")
				}, func() {
					Row().Children(func() {
						Text(func() string {
							if vals[i].Get() < 0 {
								panic("negative")
							}
							return "row " + strconv.Itoa(vals[i].Get())
						})
						Text("label")
					})
				})
			})
		})
	}, 400, 4000)
	before := tt.Stats()
	vals[42].Set(-1)
	tt.Frame()
	d := tt.Stats()
	if made := d.Made - before.Made; made != 1 {
		t.Errorf("the panic made %d nodes, want 1 (the fallback's text)", made)
	}
	if runs := d.Bindings - before.Bindings; runs != 1 {
		t.Errorf("the panic ran %d bindings, want 1 (the one that panicked)", runs)
	}
	if !tt.HasText("row failed") || tt.HasText("row -1") || !tt.HasText("row 41") || !tt.HasText("row 43") {
		t.Errorf("texts after the panic: %q", tt.Texts()[80:90])
	}
	vals[42].Set(42)
	before = tt.Stats()
	resets[42]()
	tt.Frame()
	d = tt.Stats()
	if made := d.Made - before.Made; made != 3 {
		t.Errorf("reset made %d nodes, want 3 (the row and its texts)", made)
	}
	if !tt.HasText("row 42") || tt.HasText("row failed") {
		t.Error("reset did not bring the row back")
	}
}
