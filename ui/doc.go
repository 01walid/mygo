// Package ui is MyGo's native user interface: windows whose content MyGo
// draws itself, from Go, with the system's text and the GPU.
//
// A view is a tree of elements made once. State lives in signals, and
// what changes is bound to them: when a signal changes, only the
// properties that read it change, and only what they affect is laid out
// and painted again.
//
//	func counter(c *ui.Context) {
//		n := ui.NewSignal(0)
//		ui.Column(c).Style(ui.Style{Gap: 12, Align: ui.Center}).Children(func() {
//			ui.Textf(c, "%d", n).Style(ui.Style{FontSize: 48})
//			ui.Button(c, "Increment").OnClick(func() { n.Update(func(v int) int { return v + 1 }) })
//		})
//	}
//
// A component is a plain function taking the window's *Context. It runs
// once, as its element is made: a plain if or for in it decides once.
// Structure that changes is made with Show, For and Dynamic, and values
// that change with properties taking a signal, a memo or a function, as
// Text, Style and Disabled do. Reading a signal in a component's body,
// outside such a property, reads it once: development builds and Tester
// report it.
//
// Everything in package ui runs on the main thread. Change signals from
// other goroutines through Context.Post or mygo's Window.Update.
package ui
