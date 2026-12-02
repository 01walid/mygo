// Counter-native is a counter in native UI: a window MyGo draws itself from
// Go, with no web page. The arrow keys count too.
//
//	go run ./examples/counter-native
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	page   = ui.Style{Width: s.Fill, Height: s.Fill, Align: s.Center, Justify: s.Center, Gap: 16}
	big    = ui.Style{FontSize: 56, FontWeight: s.Bold}
	square = ui.Style{Width: 44}
	muted  = ui.Style{FontSize: 12, TextColor: s.Palette.TextMuted}
)

func inc(n int) int { return n + 1 }
func dec(n int) int { return n - 1 }

// counter is the window's view: it runs once, and the count's text is the
// only element that changes as n does.
func counter(c *ui.Context) {
	n := ui.NewSignal(0)
	ui.Shortcut(c, 0, ui.KeyUp, func() { n.Update(inc) })
	ui.Shortcut(c, 0, ui.KeyDown, func() { n.Update(dec) })
	ui.Column(c).Style(page).Children(func() {
		ui.Textf(c, "%d", n).Style(big)
		ui.Row(c).Style(ui.Style{Gap: 8}).Children(func() {
			ui.Button(c, "−").Label("Decrement").Style(square).OnClick(func() { n.Update(dec) })
			ui.Button(c, "Reset").Disabled(func() bool { return n.Get() == 0 }).OnClick(func() { n.Set(0) })
			ui.PrimaryButton(c, "+").Label("Increment").Style(square).OnClick(func() { n.Update(inc) })
		})
		ui.Text(c, "↑ and ↓ count too").Style(muted)
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Counter",
			Width:   360,
			Height:  260,
			Content: ui.View(counter),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
