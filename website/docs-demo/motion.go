package main

import (
	"github.com/egoist/mygo/ui"
)

var (
	track = ui.Style{Width: 300, Height: 90, Radius: 12, BorderWidth: 1, BorderColor: ui.Palette.Border, Overflow: ui.Clip}
	card  = ui.Style{Position: ui.Absolute, Left: 12, Top: 15, Width: 96, Height: 60, Align: ui.Center, Justify: ui.JustifyCenter,
		Radius: 10, Background: ui.Palette.Accent, TextColor: ui.Palette.AccentText, FontSize: 12, FontWeight: ui.Bold,
		Cursor: ui.CursorPointer, Pressed: &ui.Style{Pose: ui.Pose{Scale: 1.06}}}
)

func init() {
	// A card a click sends to the other end of its track, on the spring
	// chosen: its pose follows a signal, and its Transition moves it there.
	styles := []ui.Animation{ui.Smooth, ui.Snappy, ui.Bouncy}
	transitions := make([]*ui.Transition, len(styles))
	for i, a := range styles {
		transitions[i] = &ui.Transition{Animation: a, Pose: true}
	}
	demo("motion", func(c *ui.Context) {
		style, right := ui.NewSignal(1), ui.NewSignal(false)
		const travel = 180
		ui.Segmented(c, style, "Smooth", "Snappy", "Bouncy").Label("Spring")
		ui.Box(c).Style(track).Children(func() {
			ui.Box(c).Label("Card").Role(ui.RoleButton).Focusable().Style(func() ui.Style {
				s := card.With(ui.Style{Transition: transitions[style.Get()]})
				if right.Get() {
					s = s.With(ui.Style{Pose: ui.Pose{X: travel}})
				}
				return s
			}).OnClick(func() { right.Set(!right.Peek()) }).Children(func() {
				ui.Text(c, "Click me")
			})
		})
		status(c, "Click the card: throwing it waits for Draggable in MyGo 1.0")
	})

	notYet("transforms", "Turns in 3D (RotateY, Perspective)")
	notYet("transitions", "Shared elements (Match)")
}
