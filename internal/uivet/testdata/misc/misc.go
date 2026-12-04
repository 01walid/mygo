// Package misc has bindings that write, unstable keys and styles setting
// zeros.
package misc

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type todo struct {
	ID    int
	Title string
}

var (
	cell  = ui.Style{Grow: 1, Width: 0}         // want `Width is set to its zero value.*s.Px\(0\)`
	box   = ui.Style{Gap: 0, Padding: s.Pad(0)} // want `Gap is set to its zero value.*leave it out`
	plain = ui.Style{NoWrap: false, Font: ""}   // want `NoWrap is set` `Font is set`
	fine  = ui.Style{Width: s.Px(0), Opacity: s.Frac(0)}
)

func view() {
	count := ui.NewSignal(0)
	seen := ui.NewSignal(0)
	todos := ui.NewSignalFunc([]todo(nil), nil)
	ui.Text(func() string {
		seen.Set(count.Get()) // want `seen.Set\(count.Get\(\)\) writes a signal while a binding runs`
		return ""
	})
	doubled := ui.NewMemo(func() int {
		seen.Update(func(n int) int { return n + 1 }) // want `writes a signal while a binding runs`
		return count.Get() * 2
	})
	ui.Dynamic(func() {
		if count.Get() > 2 {
			count.Set(2) // want `writes a signal while ui.Dynamic runs`
		}
	})
	ui.Effect(func() { seen.Set(count.Get()) }) // want `seen.Set\(count.Get\(\)\) writes a signal in an Effect`
	ui.Watch(count.Get, func(n, _ int) { seen.Set(n) })
	ui.Button("+").OnClick(func() { count.Set(count.Peek() + 1) })
	ui.Textf("%d", doubled)
	ui.Text(func() string {
		local := ui.NewSignal(0) // want `ui.NewSignal in a binding makes a new one`
		return string(rune(local.Get()))
	})
	ui.For(todos, func(t todo) *todo { return &t }, func(t todo) { // want `the key is the address of the key function's copy`
		ui.Text(t.Title)
	})
	ui.For(todos, func(t todo) *string { return &t.Title }, func(t todo) { // want `the key is the address`
		ui.Text(t.Title)
	})
	ui.For(todos, func(t todo) int { return 0 }, func(t todo) { // want `the key is the same for every item`
		ui.Text(t.Title)
	})
	ui.For(todos, func(t todo) int { return t.ID }, func(t todo) {
		ui.Text(t.Title)
	})
	ptrs := ui.NewSignalFunc([]*todo(nil), nil)
	ui.For(ptrs, func(t *todo) *todo { return t }, func(t *todo) {
		ui.Text(t.Title)
	})
	ui.Box().Style(cell)
	ui.Box().Style(box)
	ui.Box().Style(plain)
	ui.Box().Style(fine)
}

func main() { ui.View(view) }
