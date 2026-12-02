// Rust-native calls a Rust crate from native UI. The crate is in
// adder/rust, and adder/mygo-plugin.json tells the CLI to build it with
// cargo: mygo dev and mygo build put the library into the app, and package
// ffi binds its functions. Run it with
//
//	go run ./cmd/mygo dev examples/rust-native
//
// or, after building the library for this machine,
//
//	go run ./cmd/mygo native build -target host examples/rust-native
//	go run ./examples/rust-native
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/examples/rust-native/adder"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// state is the window's: the number whose Fibonacci number shows, and the
// library's error loading, if any.
type state struct {
	n   *ui.Signal[uint32]
	err error
}

var (
	page   = ui.Style{Width: s.Fill, Height: s.Fill, Align: s.Center, Justify: s.Center, Gap: 12}
	failed = ui.Style{TextColor: s.Palette.Danger, MaxWidth: 420}
	muted  = ui.Style{FontSize: 12, TextColor: s.Palette.TextMuted}
	big    = ui.Style{FontSize: 28, FontWeight: s.Bold}
	row    = ui.Style{Direction: s.Horizontal, Gap: 8}
	square = ui.Style{Width: 44}
)

func (s *state) view(c *ui.Context) {
	ui.Column(c).Style(page).Children(func() {
		if s.err != nil {
			ui.Text(c, s.err.Error()).Style(failed)
			return
		}
		ui.Text(c, adder.Version()).Style(muted)
		ui.Text(c, func() string {
			n := s.n.Get()
			return fmt.Sprintf("fibonacci(%d) = %d", n, adder.Fibonacci(n))
		}).Style(big)
		ui.Row(c).Style(row).Children(func() {
			ui.Button(c, "−").Label("Previous").Style(square).Disabled(func() bool { return s.n.Get() == 0 }).
				OnClick(func() { s.n.Set(s.n.Peek() - 1) })
			ui.PrimaryButton(c, "+").Label("Next").Style(square).Disabled(func() bool { return s.n.Get() == 93 }).
				OnClick(func() { s.n.Set(s.n.Peek() + 1) })
		})
		ui.Textf(c, "add(40, 2) = %d · %d vowels in “MyGo calls Rust”", adder.Add(40, 2), adder.CountVowels("MyGo calls Rust")).
			Style(muted)
	})
}

func main() {
	s := &state{n: ui.NewSignal[uint32](10), err: adder.Load()}
	if s.err != nil {
		log.Print(s.err)
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Rust",
			Width:   420,
			Height:  260,
			Content: ui.View(s.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
