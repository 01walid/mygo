package ui

import "testing"

// Mounted and unmounted again and again, OnFocusLeave and ObserveInput
// run their handlers once per leave and per event.
func TestFocusLeaveObserveRemount(t *testing.T) {
	on := NewSignal(true)
	leaves, seen := 0, 0
	tt := NewTester(func() {
		Show(on, func() {
			Column().ObserveInput(func(ev InputEvent) {
				if ev.Kind == InputKeyDown {
					seen++
				}
			}).Children(func() {
				Button("a").OnFocusLeave(func() { leaves++ })
			})
		})
		Button("b")
	}, 300, 200)
	for range 3 {
		on.Set(false)
		tt.Frame()
		on.Set(true)
		tt.Frame()
	}
	tt.Focus("a")
	tt.Key(0, KeyA)
	tt.Focus("b")
	if leaves != 1 || seen != 1 {
		t.Errorf("after 3 remounts: %d leaves, %d keys seen, want 1 and 1", leaves, seen)
	}
}

// An observer whose handler takes away an inner observer: the inner one
// sees nothing more, and nothing panics.
func TestObserverRemovesInnerObserver(t *testing.T) {
	inner := NewSignal(true)
	seen := 0
	tt := NewTester(func() {
		Column().ObserveInput(func(ev InputEvent) {
			if ev.Kind == InputKeyDown {
				inner.Set(false)
			}
		}).Children(func() {
			Show(inner, func() {
				Column().ObserveInput(func(InputEvent) { seen++ }).Children(func() { Button("a") })
			})
		})
	}, 300, 200)
	tt.Focus("a")
	tt.Key(0, KeyA)
	if seen != 0 {
		t.Errorf("the observer taken away saw %d events", seen)
	}
}

// A FocusBind outlives the first element bound to its signal: the
// others still take the focus as the signal asks.
func TestFocusBindOutlivesFirstElement(t *testing.T) {
	first := NewSignal(true)
	focus := NewSignal(0)
	tt := NewTester(func() {
		Show(first, func() { Button("one").FocusBind(focus, 1) })
		Button("two").FocusBind(focus, 2)
	}, 300, 200)
	first.Set(false)
	tt.Frame()
	focus.Set(2)
	tt.Frame()
	if !tt.Focused("two") {
		t.Error("two is not focused after the first bound element went")
	}
	tt.Focus("two")
	if focus.Peek() != 2 {
		t.Errorf("focus = %d, want 2", focus.Peek())
	}
}
