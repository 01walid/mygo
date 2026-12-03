package main

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tileMatch is the identity a tile of the transitions' demo shares with
// its detail view.
type tileMatch struct{ i int }

var (
	track = ui.Style{Width: 300, Height: 90, Radius: 12, BorderWidth: 1, BorderColor: s.Palette.Border, Overflow: s.Clip}
	card  = ui.Style{Position: s.Absolute, Left: 12, Top: 15, Width: 96, Height: 60, Align: s.Center, Justify: s.Center,
		Radius: 10, Background: s.Palette.Accent, TextColor: s.Palette.AccentText, FontSize: 12, FontWeight: s.Bold,
		Cursor: s.CursorGrab}
	lifted = ui.Style{Pose: s.Pose{Scale: 1.06}, Cursor: s.CursorGrabbing}
	lift   = &ui.Transition{Animation: ui.Snappy, Pose: true}

	flipStage = ui.Style{Width: 220, Height: 130}
	flipFace  = ui.Style{Position: s.Absolute, Left: s.Px(0), Top: s.Px(0), Right: s.Px(0), Bottom: s.Px(0), Align: s.Center, Justify: s.Center,
		Radius: 14, Cursor: s.CursorPointer, FontWeight: s.Bold, BackfaceHidden: true,
		Transition: &ui.Transition{Animation: ui.Animation{Spring: ui.SpringOptions{Duration: 600 * time.Millisecond, Bounce: 0.15}}, Pose: true}}
	flipFront = flipFace.With(ui.Style{Background: s.Palette.Surface, BorderWidth: 1, BorderColor: s.Palette.Border})
	flipBack  = flipFace.With(ui.Style{Background: s.Palette.Accent, TextColor: s.Palette.AccentText})

	tileStage  = ui.Style{Width: 300, Height: 190, Radius: 12, BorderWidth: 1, BorderColor: s.Palette.Border, Overflow: s.Clip, Padding: s.Pad(12)}
	tileRow    = ui.Style{Direction: s.Horizontal, Gap: 12}
	tileOpen   = ui.Style{Gap: 10}
	tileSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 450 * time.Millisecond, Bounce: 0.12}}
)

func init() {
	// A card thrown by the pointer, which a spring lands on the side the
	// throw carries it to; a click sends it to the other side.
	styles := []ui.Animation{ui.Smooth, ui.Snappy, ui.Bouncy}
	demo("motion", func() {
		style, thrown, dragging := ui.NewSignal(1), ui.NewSignal(ui.Point{}), ui.NewSignal(false)
		const travel = 180
		ui.Segmented(style, "Smooth", "Snappy", "Bouncy").Label("Spring")
		ui.Box().Style(track).Children(func() {
			ui.Dynamic(func() {
				ui.Box().Label("Card").Role(ui.RoleButton).Focusable().Style(func() ui.Style {
					if dragging.Get() {
						return card.With(lifted).With(ui.Style{Transition: lift})
					}
					return card.With(ui.Style{Transition: lift})
				}).Draggable(thrown, ui.DraggableOptions{
					Axis:      s.Horizontal,
					Bounds:    &ui.Rect{W: travel},
					Snap:      ui.Nearest(ui.Point{}, ui.Point{X: travel}),
					Animation: styles[style.Get()],
					Dragging:  dragging,
				}).OnClick(func() {
					thrown.Set(ui.Point{X: travel - thrown.Peek().X})
				}).Children(func() {
					ui.Text("Throw me")
				})
			})
		})
		status("Drag and let go, or click")
	})

	// A card turning over in 3D.
	demo("transforms", func() {
		flipped := ui.NewSignal(false)
		turn := func(face ui.Style, by float32) func() ui.Style {
			return func() ui.Style {
				t := by
				if flipped.Get() {
					t += 180
				}
				return face.With(ui.Style{Pose: s.Pose{RotateY: t, Perspective: 800}})
			}
		}
		flip := func() { flipped.Set(!flipped.Peek()) }
		ui.Box().Style(flipStage).Children(func() {
			ui.Column().Label("Front").Role(ui.RoleButton).Style(turn(flipFront, 0)).OnClick(flip).Children(func() {
				ui.Text("Front")
			})
			ui.Column().Label("Back").Role(ui.RoleButton).Style(turn(flipBack, 180)).OnClick(flip).Children(func() {
				ui.Text("Back")
			})
		})
		status("Click the card")
	})

	// Tiles opening into a detail view from where they were.
	colors := []s.Color{s.Hex("#2563eb"), s.Hex("#16a34a"), s.Hex("#d97706")}
	moves := make([]*ui.Transition, len(colors))
	for i := range colors {
		moves[i] = &ui.Transition{Animation: tileSpring, Match: tileMatch{i}}
	}
	demo("transitions", func() {
		open := ui.NewSignal(0)
		ui.Column().Style(tileStage).Children(func() {
			ui.Show(func() bool { return open.Get() == 0 }, func() {
				ui.Row().Style(tileRow).Children(func() {
					for i, col := range colors {
						ui.Box().Label(fmt.Sprintf("Tile %d", i+1)).Role(ui.RoleButton).
							Style(ui.Style{Width: 64, Height: 64, Radius: 12, Background: col, Cursor: s.CursorPointer, Transition: moves[i]}).
							OnClick(func() { open.Set(i + 1) })
					}
				})
			}, func() {
				ui.Dynamic(func() {
					i := open.Get() - 1
					if i < 0 {
						return
					}
					ui.Column().Style(tileOpen).Children(func() {
						ui.Box().Style(ui.Style{Width: 276, Height: 116, Radius: 16, Background: colors[i], Transition: moves[i]})
						ui.Row().Style(row).Children(func() {
							ui.Text(fmt.Sprintf("Tile %d", i+1)).Style(bold.With(grow))
							ui.Button("Back").OnClick(func() { open.Set(0) })
						})
					})
				})
			})
		})
		status("Click a tile")
	})
}
