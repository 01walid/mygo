package main

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/egoist/mygo/ui"
)

// motionItem is an item of the Motion page's list.
type motionItem struct {
	id   int
	name string
}

var (
	motionColors = []ui.Color{ui.Hex("#2563eb"), ui.Hex("#16a34a"), ui.Hex("#d97706"), ui.Hex("#db2777"), ui.Hex("#7c3aed")}
	// itemMotion moves an item where the list puts it, and fades and
	// slides it in and out as it comes and goes.
	itemMotion = &ui.Transition{Animation: ui.Snappy, Position: true, Opacity: true, Pose: true}
	itemRow    = ui.Style{Direction: ui.Horizontal, Padding: ui.Pad(8, 10), Gap: 10, Align: ui.Center, Background: ui.Palette.Background,
		Transition: itemMotion, Enter: &ui.Style{Opacity: ui.Frac(0), Pose: ui.Pose{X: -16}}, Exit: &ui.Style{Opacity: ui.Frac(0), Pose: ui.Pose{X: 16}}}
	itemsBox   = ui.Style{Radius: 8, BorderWidth: 1, BorderColor: ui.Palette.Border, Overflow: ui.Clip, MinHeight: 40}
	dot        = ui.Style{Width: 10, Height: 10, Radius: 5}
	panelStage = ui.Style{Direction: ui.Horizontal, Height: 120, Radius: 8, BorderWidth: 1, BorderColor: ui.Palette.Border, Overflow: ui.Clip}
	panelOpen  = ui.Style{Width: 170, NoShrink: true, Padding: ui.Pad(10), Gap: 8, Background: ui.Palette.Surface, Overflow: ui.Clip,
		Transition: &ui.Transition{Animation: ui.Smooth, Size: true}}
	panelShut = panelOpen.With(ui.Style{Width: ui.Px(0), Padding: ui.Pad(0)})
	counter   = ui.Style{FontSize: 32, FontWeight: ui.Bold, Width: 80, TextAlign: ui.AlignCenter}
	tile      = ui.Style{Width: 56, Height: 40, Radius: 8, Transition: &ui.Transition{Animation: ui.Snappy, Pose: true, Shadow: true},
		Hover: &ui.Style{Pose: ui.Pose{Y: -4, Scale: 1.05}, Shadow: ui.Shadow{Y: 6, Blur: 12, Color: ui.RGBA(0, 0, 0, 0.2)}}}
)

func (g *gallery) motion(c *ui.Context) {
	ui.Text(c, "Transitions move elements where the layout puts them, and in and out as they come and go, in frames that only paint.").Style(muted)
	columns(c,
		func() {
			card(c, "A list that moves", func() {
				items := ui.NewSignalFunc([]motionItem{{1, "Item 1"}, {2, "Item 2"}, {3, "Item 3"}}, nil)
				next := 3
				ui.Row(c).Style(row).Children(func() {
					ui.Button(c, "Add").OnClick(func() {
						next++
						is := slices.Clone(items.Peek())
						at := rand.IntN(len(is) + 1)
						items.Set(slices.Insert(is, at, motionItem{next, fmt.Sprintf("Item %d", next)}))
					})
					ui.Button(c, "Shuffle").Disabled(func() bool { return len(items.Get()) < 2 }).OnClick(func() {
						is := slices.Clone(items.Peek())
						rand.Shuffle(len(is), func(i, j int) { is[i], is[j] = is[j], is[i] })
						items.Set(is)
					})
					ui.Button(c, "Sort").Disabled(func() bool { return len(items.Get()) < 2 }).OnClick(func() {
						is := slices.Clone(items.Peek())
						slices.SortFunc(is, func(a, b motionItem) int { return a.id - b.id })
						items.Set(is)
					})
				})
				ui.Column(c).Style(itemsBox).Children(func() {
					ui.For(c, items, func(it motionItem) int { return it.id }, func(c *ui.Context, it motionItem) {
						ui.Row(c).Style(itemRow).Children(func() {
							ui.Box(c).Style(dot.With(ui.Style{Background: motionColors[it.id%len(motionColors)]}))
							ui.Text(c, it.name).Style(grow)
							ui.Button(c, "Remove").Label("Remove " + it.name).OnClick(func() {
								items.Set(slices.DeleteFunc(slices.Clone(items.Peek()), func(o motionItem) bool { return o.id == it.id }))
							})
						})
					})
				})
				ui.Show(c, func() bool { return len(items.Get()) == 0 }, func() { ui.Text(c, "No items: add some.").Style(muted) })
			})
		},
		func() {
			card(c, "A panel that opens", func() {
				open := ui.NewSignal(true)
				ui.Button(c, "Toggle the panel").OnClick(func() { open.Set(!open.Peek()) })
				ui.Row(c).Style(panelStage).Children(func() {
					ui.Column(c).Style(func() ui.Style {
						if open.Get() {
							return panelOpen
						}
						return panelShut
					}).Children(func() {
						for _, p := range pages[:3] {
							ui.Row(c).Style(row).Children(func() {
								ui.Icon(c, pageIcons[p]).Style(ui.Style{FontSize: 18, NoShrink: true})
								ui.Text(c, p).Style(noWrap)
							})
						}
					})
					ui.Column(c).Style(ui.Style{Grow: 1, Padding: ui.Pad(12)}).Children(func() {
						ui.Text(c, "The content beside the panel.").Style(muted)
					})
				})
			})
		},
		func() {
			card(c, "Counters and lifts", func() {
				ui.Text(c, "Digits roll as they change, and tiles lift as the pointer rests on them, in frames that only paint.").Style(small)
				n := ui.NewSignal(0)
				ui.Row(c).Style(row.With(ui.Style{Gap: 16})).Children(func() {
					ui.Button(c, "−").Label("Count down").OnClick(func() { n.Update(dec) })
					ui.Textf(c, "%d", n).Style(counter).ContentTransition(ui.ContentTransition{Numeric: true})
					ui.Button(c, "+").Label("Count up").OnClick(func() { n.Update(inc) })
				})
				ui.Row(c).Style(row.With(ui.Style{Gap: 10})).Children(func() {
					for _, col := range motionColors {
						ui.Box(c).Style(tile.With(ui.Style{Background: col}))
					}
				})
			})
		},
		func() {
			card(c, "Springs, keyframes, flings and shared elements", func() {
				ui.Text(c, "Springs that retarget, keyframe sequences, cards thrown and landing, tiles flying into a detail view, and cards turning over in 3D.").Style(small)
				notYet(c, "keyframes and timelines, Draggable, shared elements (Match, Fly), and turns in 3D")
			})
		},
	)
}
