// Loading shows the 29 loading indicators of the loading plugin, after
// loading.dev, in native UI, with their options: size, color, easing, the
// ends of their strokes, and a pause.
//
//	go run ./examples/loading
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/loading"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// gallery is what the window shows: the options chosen.
type gallery struct {
	size, color, easing, cap *ui.Signal[int]
	paused                   *ui.Signal[bool]
}

func newGallery() *gallery {
	return &gallery{size: ui.NewSignal(1), color: ui.NewSignal(0), easing: ui.NewSignal(0), cap: ui.NewSignal(0), paused: ui.NewSignal(false)}
}

var (
	sizes  = [...]float32{16, 24, 32, 48}
	colors = [...]s.Color{s.Palette.Text, s.Palette.Accent, s.Palette.TextMuted}

	page    = ui.Style{Width: s.Fill, Height: s.Fill}
	toolbar = ui.Style{Direction: s.Horizontal, Wrap: true, Gap: 12, Padding: s.Pad(16), Align: s.Center}
	grid    = ui.Style{Gap: 12, Padding: s.Pad(0, 16, 16, 16)}
	row     = ui.Style{Direction: s.Horizontal, Gap: 12}
	card    = ui.Style{Width: s.Px(132), Height: s.Px(116), Align: s.Center, Justify: s.Center, Gap: 14,
		Radius: 8, Background: s.Palette.Surface, BorderWidth: 1, BorderColor: s.Palette.Border}
	stage = ui.Style{Height: s.Px(48), Align: s.Center, Justify: s.Center}
	name  = ui.Style{FontSize: 12, TextColor: s.Palette.TextMuted}
)

// perRow is how many indicators a row of the gallery shows.
const perRow = 5

func (g *gallery) view() {
	ui.Column().Style(page).Children(func() {
		ui.Row().Style(toolbar).Children(func() {
			ui.Segmented(g.size, "16", "24", "32", "48").Label("Size")
			ui.Segmented(g.color, "Text", "Accent", "Muted").Label("Color")
			ui.Segmented(g.easing, "Linear", "Ease in out", "Stacked").Label("Easing")
			ui.Segmented(g.cap, "Round", "Flat").Label("Cap")
			ui.Checkbox(g.paused, "Paused")
		})
		ui.ScrollView().Children(func() {
			// The indicators are made again as an option changes; the
			// pause they follow.
			ui.Dynamic(func() {
				o := loading.Options{
					Size:   sizes[g.size.Get()],
					Color:  colors[g.color.Get()],
					Easing: loading.Easing(g.easing.Get()),
					Cap:    loading.Cap(g.cap.Get()),
					Paused: g.paused.Get,
				}
				all := loading.All()
				ui.Column().Style(grid).Children(func() {
					for i := 0; i < len(all); i += perRow {
						ui.Row().Style(row).Children(func() {
							for _, s := range all[i:min(i+perRow, len(all))] {
								ui.Column().Style(card).Children(func() {
									ui.Column().Style(stage).Children(func() { s.New(o).Label(s.Name) })
									ui.Text(s.Name).Style(name)
								})
							}
						})
					}
				})
			})
		})
	})
}

func main() {
	g := newGallery()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Loading",
			Width:   780,
			Height:  640,
			Content: ui.View(g.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
