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
	colors = [...]ui.Color{ui.Palette.Text, ui.Palette.Accent, ui.Palette.TextMuted}

	page    = ui.Style{Width: ui.Fill, Height: ui.Fill}
	toolbar = ui.Style{Direction: ui.Horizontal, Gap: 12, Padding: ui.Pad(16), Align: ui.Center}
	grid    = ui.Style{Gap: 12, Padding: ui.Pad(0, 16, 16, 16)}
	row     = ui.Style{Direction: ui.Horizontal, Gap: 12}
	card    = ui.Style{Width: ui.Px(132), Height: ui.Px(116), Align: ui.Center, Justify: ui.JustifyCenter, Gap: 14,
		Radius: 8, Background: ui.Palette.Surface, BorderWidth: 1, BorderColor: ui.Palette.Border}
	stage = ui.Style{Height: ui.Px(48), Align: ui.Center, Justify: ui.JustifyCenter}
	name  = ui.Style{FontSize: 12, TextColor: ui.Palette.TextMuted}
)

// perRow is how many indicators a row of the gallery shows.
const perRow = 5

func (g *gallery) view(c *ui.Context) {
	ui.Column(c).Style(page).Children(func() {
		ui.Row(c).Style(toolbar).Children(func() {
			ui.Segmented(c, g.size, "16", "24", "32", "48").Label("Size")
			ui.Segmented(c, g.color, "Text", "Accent", "Muted").Label("Color")
			ui.Segmented(c, g.easing, "Linear", "Ease in out", "Stacked").Label("Easing")
			ui.Segmented(c, g.cap, "Round", "Flat").Label("Cap")
			ui.Checkbox(c, g.paused, "Paused")
		})
		ui.ScrollView(c).Children(func() {
			// The indicators are made again as an option changes; the
			// pause they follow.
			ui.Dynamic(c, func() {
				o := loading.Options{
					Size:   sizes[g.size.Get()],
					Color:  colors[g.color.Get()],
					Easing: loading.Easing(g.easing.Get()),
					Cap:    loading.Cap(g.cap.Get()),
					Paused: g.paused.Get,
				}
				all := loading.All()
				ui.Column(c).Style(grid).Children(func() {
					for i := 0; i < len(all); i += perRow {
						ui.Row(c).Style(row).Children(func() {
							for _, s := range all[i:min(i+perRow, len(all))] {
								ui.Column(c).Style(card).Children(func() {
									ui.Column(c).Style(stage).Children(func() { s.New(c, o).Label(s.Name) })
									ui.Text(c, s.Name).Style(name)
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
