// Native-module is an app of native UI that calls native modules, Go
// interfaces implemented in Swift: package language in modules/language,
// with Apple's NaturalLanguage framework, tells the language and the
// sentences of the text typed; package places in modules/places shows a
// map of MapKit, a view of the platform, in the window, and the system's
// share menu.
//
//	go run ./cmd/mygo dev examples/native-module
//
// mygo dev and mygo build generate the modules and build their Swift
// packages into the app (see docs/native-modules.md).
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/examples/native-module/modules/language"
	"github.com/egoist/mygo/examples/native-module/modules/places"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type app struct {
	win      *mygo.Window
	analyzer language.Analyzer
	err      error
	text     *ui.Signal[string]

	// The map, a view of the platform, made once and shown by the view.
	m       places.Map
	sharing places.Sharing
	center  *ui.Signal[places.Place]
	moved   io.Closer
}

var (
	page    = ui.Style{Width: s.Fill, Height: s.Fill, Padding: s.Pad(24), Gap: 24, Align: s.Stretch}
	half    = ui.Style{Grow: 1, Gap: 12}
	mapView = ui.Style{Grow: 1, Radius: 12}
	coords  = ui.Style{Position: s.Absolute, Right: 8, Bottom: 8, Padding: s.Pad(8), Background: s.Palette.Surface, Radius: 6}
	muted   = ui.Style{TextColor: s.Palette.TextMuted}
	bold    = ui.Style{FontWeight: s.Bold}
)

func (a *app) view(c *ui.Context) {
	ui.Row(c).Style(page).Children(func() {
		ui.Column(c).Style(half).Children(func() { a.analysis(c) })
		if a.m == nil {
			return
		}
		ui.Column(c).Style(half).Children(func() {
			// What the view paints after the map shows over it.
			ui.NativeView(c, a.m).Style(mapView).Children(func() {
				ui.Text(c, func() string {
					p := a.center.Get()
					return fmt.Sprintf("%.3f, %.3f", p.Latitude, p.Longitude)
				}).Style(coords)
			})
			ui.Row(c).Style(ui.Style{Gap: 8}).Children(func() {
				var share ui.Element
				share = ui.Button(c, "Share").OnClick(func() { a.sharing.Share(a.win, share.Bounds(), a.text.Peek()) })
				ui.Button(c, "Paris").OnClick(func() {
					a.visit(places.Place{Latitude: 48.8566, Longitude: 2.3522}, 0.2, "Bienvenue à Paris")
				})
				ui.Button(c, "Tokyo").OnClick(func() {
					a.visit(places.Place{Latitude: 35.6762, Longitude: 139.6503}, 0.3, "東京へようこそ")
				})
			})
		})
	})
}

// visit shows a place on the map, pinned with a greeting whose language the
// language module tells: the places module calls the analyzer itself.
func (a *app) visit(p places.Place, span float64, greeting string) {
	a.m.Show(p, span)
	if a.analyzer != nil {
		a.m.Pin(p, a.analyzer, greeting)
	}
}

// analysis shows the text typed, its language and its sentences, made
// again as the text changes.
func (a *app) analysis(c *ui.Context) {
	ui.TextArea(c, a.text).Placeholder("Type in any language…").Style(ui.Style{Height: s.Px(120)})
	if a.err != nil {
		ui.Text(c, a.err.Error()).Style(muted)
		return
	}
	ui.Dynamic(c, func() {
		text := a.text.Get()
		lang, err := a.analyzer.DetectLanguage(text)
		switch {
		case errors.Is(err, language.ErrUndetermined):
			ui.Text(c, "Language: undetermined").Style(muted)
		case err != nil:
			ui.Text(c, err.Error())
		default:
			ui.Textf(c, "Language: %s", lang).Style(bold)
		}
		n := 0
		for tok, err := range a.analyzer.Tokens(context.Background(), text, language.Sentence) {
			if err != nil {
				break
			}
			n++
			ui.Text(c, fmt.Sprintf("%d. %s", n, tok.Text))
		}
	})
}

func main() {
	a := &app{
		text:   ui.NewSignal("Bonjour tout le monde. Comment allez-vous ?"),
		center: ui.NewSignal(places.Place{}),
	}
	// errors.ErrUnsupported where a module has no implementation.
	a.analyzer, a.err = language.NewAnalyzer()
	mygo.App.WhenReady(func() {
		// Views are made on the main thread, once the app runs.
		if m, err := places.NewMap(); err == nil {
			a.m = m
			a.sharing, _ = places.NewSharing()
			m.Show(places.Place{Latitude: 48.8566, Longitude: 2.3522}, 0.2)
			a.center.Set(m.Center())
			a.moved = m.OnMove(a.center.Set)
		}
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:   "Native modules",
			Width:   900,
			Height:  520,
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
