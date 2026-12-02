package ui

import (
	"fmt"
	"runtime/debug"

	"github.com/egoist/mygo/internal/reactive"
)

// PanicError is the error an ErrorBoundary's fallback gets, and a
// Resource's Err when its fetch panicked: what the code panicked with,
// and the stack where it did. errors.Is and errors.As see through it to
// the value when that is an error.
type PanicError struct {
	// Value is what the code panicked with.
	Value any
	// Stack is the goroutine's stack where it panicked, as
	// runtime/debug.Stack writes it.
	Stack []byte
}

func (p *PanicError) Error() string { return fmt.Sprint(p.Value) }

// Unwrap returns Value when it is an error.
func (p *PanicError) Unwrap() error {
	err, _ := p.Value.(error)
	return err
}

// panicError makes a PanicError of what a deferred function recovered,
// before the stack unwinds.
func panicError(r any) error {
	if p, ok := r.(*PanicError); ok {
		return p
	}
	return &PanicError{Value: r, Stack: debug.Stack()}
}

// ErrorBoundary makes the elements of fn, and shows those of fallback in
// their place when making them panics, or a memo, effect or binding that
// they made panics later, however deep inside: in a Show's branch, a
// For's row, a component's child. What fn made goes (its elements, and
// its memos and effects, which stop), and fallback makes elements in its
// place with the error, a *PanicError, and reset. reset (for a button
// saying "Try again") takes fallback's elements away and makes fn's
// anew; a panic then shows fallback again. What is outside the boundary
// goes on as it was.
//
// A panic of fallback itself goes to the boundary around this one. A
// panic that no boundary takes goes on, as without one, and stops the
// app.
//
// A boundary takes the panics of the reactive graph, which runs the
// view's code at times the app does not choose. It does not take those
// of event handlers (OnClick, OnKey…), of Draw and Measure functions, or
// of what Context.After and Context.Post run, which the app calls when
// it chose to and can recover itself, as with React's and Solid's
// boundaries: such a panic goes on.
func ErrorBoundary(fallback func(err error, reset func()), fn func()) {
	c := here()
	id := c.group()
	e := c.e
	parent := reactive.CurrentOwner()
	b := reactive.NewOwner()
	var content, shown *reactive.Owner
	// failed says fallback shows; building that fn's elements are being
	// made, when an error waits in pending until they are done.
	var failed, building bool
	var pending error
	var reset func()
	showFallback := func(err error) {
		failed = true
		content.Dispose()
		e.clearGroup(id)
		// The fallback's errors go to the boundaries around this one.
		if parent != nil {
			parent.Run(func() { shown = reactive.NewOwner() })
		} else {
			shown = reactive.NewRoot()
		}
		shown.Run(func() {
			defer func() {
				if r := recover(); r != nil {
					shown.Throw(panicError(r))
				}
			}()
			c.in(id, 0, func() { fallback(err, reset) })
		})
	}
	b.OnError(func(r any) {
		err := panicError(r)
		switch {
		case building:
			if pending == nil {
				pending = err
			}
		case !failed:
			showFallback(err)
		}
	})
	mount := func() {
		building, pending = true, nil
		b.Run(func() {
			content = reactive.NewOwner()
			content.Run(func() {
				defer func() {
					if r := recover(); r != nil && pending == nil {
						pending = panicError(r)
					}
				}()
				c.in(id, 0, fn)
			})
		})
		building = false
		if err := pending; err != nil {
			pending = nil
			showFallback(err)
		}
	}
	reset = func() {
		if !failed || building {
			return
		}
		failed = false
		shown.Dispose()
		shown = nil
		e.clearGroup(id)
		mount()
	}
	b.Run(func() {
		reactive.OnCleanup(func() {
			if shown != nil {
				shown.Dispose()
			}
		})
	})
	mount()
}
