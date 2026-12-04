package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// motionItem is an item of the Motion page's list.
type motionItem struct {
	id   int
	name string
}

var (
	motionColors = []s.Color{s.Hex("#2563eb"), s.Hex("#16a34a"), s.Hex("#d97706"), s.Hex("#db2777"), s.Hex("#7c3aed")}
	// itemMotion moves an item where the list puts it, and fades and
	// slides it in and out as it comes and goes.
	itemMotion = &ui.Transition{Animation: ui.Snappy, Position: true, Opacity: true, Pose: true}
	itemRow    = ui.Style{Direction: s.Horizontal, Padding: s.Pad(8, 10), Gap: 10, Align: s.Center, Background: s.Palette.Background,
		Transition: itemMotion, Enter: &ui.Style{Opacity: s.Frac(0), Pose: s.Pose{X: -16}}, Exit: &ui.Style{Opacity: s.Frac(0), Pose: s.Pose{X: 16}}}
	itemsBox   = ui.Style{Radius: 8, BorderWidth: 1, BorderColor: s.Palette.Border, Overflow: s.Clip, MinHeight: 40}
	dot        = ui.Style{Width: 10, Height: 10, Radius: 5}
	panelStage = ui.Style{Direction: s.Horizontal, Height: 120, Radius: 8, BorderWidth: 1, BorderColor: s.Palette.Border, Overflow: s.Clip}
	// The panel clips what it holds as its width goes to nothing: what it
	// holds keeps its width and padding, and slides under the clip.
	panelOpen = ui.Style{Width: 170, NoShrink: true, Background: s.Palette.Surface, Overflow: s.Clip,
		Transition: &ui.Transition{Animation: ui.Smooth, Size: true}}
	panelShut  = panelOpen.With(ui.Style{Width: s.Px(0)})
	panelInner = ui.Style{Width: 170, NoShrink: true, Padding: s.Pad(10), Gap: 8}
	counter    = ui.Style{FontSize: 32, FontWeight: s.Bold, Width: 80, TextAlign: s.Center}
	tile       = ui.Style{Width: 56, Height: 40, Radius: 8, Transition: &ui.Transition{Animation: ui.Snappy, Pose: true, Shadow: true},
		Hover: &ui.Style{Pose: s.Pose{Y: -4, Scale: 1.05}, Shadow: s.Shadow{Y: 6, Blur: 12, Color: s.RGBA(0, 0, 0, 0.2)}}}
)

// The cards thrown, the tiles flying into a detail view, and the card
// turning over.
var (
	flingTrack = ui.Style{Height: 110, Radius: 10, BorderWidth: 1, BorderColor: s.Palette.Border, Overflow: s.Clip}
	flingCard  = ui.Style{Position: s.Absolute, Left: 16, Top: 24, Width: 90, Height: 60, Radius: 10, Background: s.Palette.Accent,
		Align: s.Center, Justify: s.Center, Cursor: s.CursorGrab, Transition: &ui.Transition{Animation: ui.Snappy, Pose: true}}
	flingLifted  = flingCard.With(ui.Style{Pose: s.Pose{Scale: 1.06}, Cursor: s.CursorGrabbing})
	flingSprings = []ui.Animation{ui.Smooth, ui.Snappy, ui.Bouncy}
	onAccent     = ui.Style{FontSize: 12, FontWeight: s.Bold, TextColor: s.Palette.AccentText}

	tileSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 450 * time.Millisecond, Bounce: 0.12}}
	tileStage  = ui.Style{Height: 190, Radius: 10, BorderWidth: 1, BorderColor: s.Palette.Border, Overflow: s.Clip}
	tileFade   = &ui.Transition{Animation: tileSpring}
	tilesView  = ui.Style{Position: s.Absolute, Left: s.Px(0), Top: s.Px(0), Right: s.Px(0), Bottom: s.Px(0), Direction: s.Horizontal, Padding: s.Pad(12), Gap: 12,
		Transition: tileFade, Enter: &ui.Style{Opacity: s.Frac(0)}, Exit: &ui.Style{Opacity: s.Frac(0)}}
	detailView   = tilesView.With(ui.Style{Direction: s.Vertical, Gap: 10})
	tileMorph    = ui.ContentTransition{Morph: true, Animation: tileSpring}
	tileNames    = []string{"Ocean", "Forest", "Desert"}
	tileHeadings = []string{"Ocean at dusk", "Forest in the rain", "Desert at noon"}

	flipStage    = ui.Style{Height: 150, Align: s.Center, Justify: s.Center}
	flipCard     = ui.Style{Width: 200, Height: 120}
	heart        = ui.Style{Width: 28, Height: 28, Radius: 14, Background: s.Hex("#e11d48")}
	timelineLane = ui.Style{Height: 44, Padding: s.Pad(6), Radius: 8, Background: s.Palette.Surface}
	block        = ui.Style{Width: 32, Height: 32, Radius: 6, Background: s.Palette.Accent}
	flipTurn     = &ui.Transition{Animation: ui.Animation{Spring: ui.SpringOptions{Duration: 600 * time.Millisecond, Bounce: 0.15}}, Pose: true}
	flipFront    = ui.Style{Position: s.Absolute, Left: s.Px(0), Top: s.Px(0), Right: s.Px(0), Bottom: s.Px(0), Align: s.Center, Justify: s.Center, Gap: 4, Radius: 14,
		Background: s.Palette.Surface, BorderWidth: 1, BorderColor: s.Palette.Border, Shadow: s.Shadow{Y: 4, Blur: 16, Color: s.RGBA(0, 0, 0, 0.12)},
		BackfaceHidden: true, Transition: flipTurn, Cursor: s.CursorPointer}
	flipBack = flipFront.With(ui.Style{Background: s.Palette.Accent, Borders: s.Pad(0)})
)

// tileMatch and tileTitle are what a tile and its title share with the
// detail view (Transition.Match).
type (
	tileMatch struct{ i int }
	tileTitle struct{ i int }
)

// shared returns the transition of what tile i shares with its detail
// view: it flies from one to the other.
func shared(id any) *ui.Transition {
	return &ui.Transition{Animation: tileSpring, Match: id, Fly: true}
}

func (g *gallery) motion() {
	ui.Text("Transitions move elements where the layout puts them, and in and out as they come and go, in frames that only paint.").Style(muted)
	columns(func() {
		card("A list that moves", func() {
			items := ui.NewSignalFunc([]motionItem{{1, "Item 1"}, {2, "Item 2"}, {3, "Item 3"}}, nil)
			next := 3
			ui.Row().Style(row).Children(func() {
				ui.Button("Add").OnClick(func() {
					next++
					is := slices.Clone(items.Peek())
					at := rand.IntN(len(is) + 1)
					items.Set(slices.Insert(is, at, motionItem{next, fmt.Sprintf("Item %d", next)}))
				})
				ui.Button("Shuffle").Disabled(func() bool { return len(items.Get()) < 2 }).OnClick(func() {
					is := slices.Clone(items.Peek())
					rand.Shuffle(len(is), func(i, j int) { is[i], is[j] = is[j], is[i] })
					items.Set(is)
				})
				ui.Button("Sort").Disabled(func() bool { return len(items.Get()) < 2 }).OnClick(func() {
					is := slices.Clone(items.Peek())
					slices.SortFunc(is, func(a, b motionItem) int { return a.id - b.id })
					items.Set(is)
				})
			})
			ui.Column().Style(itemsBox).Children(func() {
				ui.For(items, func(it motionItem) int { return it.id }, func(it motionItem) {
					ui.Row().Style(itemRow).Children(func() {
						ui.Box().Style(dot.With(ui.Style{Background: motionColors[it.id%len(motionColors)]}))
						ui.Text(it.name).Style(grow)
						ui.Button("Remove").Label("Remove " + it.name).OnClick(func() {
							items.Set(slices.DeleteFunc(slices.Clone(items.Peek()), func(o motionItem) bool { return o.id == it.id }))
						})
					})
				})
			})
			ui.Show(func() bool { return len(items.Get()) == 0 }, func() { ui.Text("No items: add some.").Style(muted) })
		})
	},
		func() {
			card("A panel that opens", func() {
				open := ui.NewSignal(true)
				ui.Button("Toggle the panel").OnClick(func() { open.Set(!open.Peek()) })
				ui.Row().Style(panelStage).Children(func() {
					ui.Column().Style(func() ui.Style {
						if open.Get() {
							return panelOpen
						}
						return panelShut
					}).Children(func() {
						ui.Column().Style(panelInner).Children(func() {
							for _, p := range pages[:3] {
								ui.Row().Style(row).Children(func() {
									ui.Icon(pageIcons[p]).Style(ui.Style{FontSize: 18, NoShrink: true})
									ui.Text(p).Style(noWrap)
								})
							}
						})
					})
					ui.Column().Style(ui.Style{Grow: 1, Padding: s.Pad(12)}).Children(func() {
						ui.Text("The content beside the panel.").Style(muted)
					})
				})
			})
		},
		func() {
			card("Counters and lifts", func() {
				ui.Text("Digits roll as they change, and tiles lift as the pointer rests on them, in frames that only paint.").Style(small)
				n := ui.NewSignal(0)
				ui.Row().Style(row.With(ui.Style{Gap: 16})).Children(func() {
					ui.Button("−").Label("Count down").OnClick(func() { n.Update(dec) })
					ui.Textf("%d", n).Style(counter).ContentTransition(ui.ContentTransition{Numeric: true})
					ui.Button("+").Label("Count up").OnClick(func() { n.Update(inc) })
				})
				ui.Row().Style(row.With(ui.Style{Gap: 10})).Children(func() {
					for _, col := range motionColors {
						ui.Box().Style(tile.With(ui.Style{Background: col}))
					}
				})
			})
		},
		func() {
			card("Flings that land", func() {
				ui.Text("Throw the card (Draggable): a spring takes over at the pointer's velocity, to the side the throw carries it to.").Style(small)
				kind := ui.NewSignal(0)
				ui.Segmented(kind, "Smooth", "Snappy", "Bouncy").Label("Spring").Style(ui.Style{AlignSelf: s.Start})
				const travel = 200
				offset := ui.NewSignal(ui.Point{})
				ui.Box().Style(flingTrack).Children(func() {
					ui.Dynamic(func() {
						dragging := ui.NewSignal(false)
						ui.Row().Style(func() ui.Style {
							if dragging.Get() {
								return flingLifted
							}
							return flingCard
						}).Draggable(offset, ui.DraggableOptions{
							Axis:      s.Horizontal,
							Bounds:    &ui.Rect{W: travel},
							Snap:      ui.Nearest(ui.Point{}, ui.Point{X: travel}),
							Animation: flingSprings[kind.Get()],
							Dragging:  dragging,
						}).Children(func() { ui.Text("Throw me").Style(onAccent) })
					})
				})
			})
		},
		func() {
			card("Magic Move", func() {
				ui.Text("A tile flies into its detail view from where it was, its title morphing into the heading, as the rest fades.").Style(small)
				open := ui.NewSignal(-1)
				ui.Box().Style(tileStage).Children(func() {
					ui.Dynamic(func() {
						i := open.Get()
						if i < 0 {
							ui.Row().Style(tilesView).Children(func() {
								for i, col := range motionColors[:3] {
									ui.Column().Style(ui.Style{Width: 80, Height: 80, Padding: s.Pad(8), Justify: s.End, Radius: 12, Background: col,
										Cursor: s.CursorPointer, Transition: shared(tileMatch{i})}).
										Label(tileNames[i]).OnClick(func() { open.Set(i) }).Children(func() {
										ui.Text(tileNames[i]).Style(ui.Style{FontSize: 12, FontWeight: s.Bold, TextColor: s.RGB(255, 255, 255),
											Transition: shared(tileTitle{i})}).ContentTransition(tileMorph)
									})
								}
							})
							return
						}
						ui.Column().Style(detailView).Children(func() {
							ui.Box().Style(ui.Style{Height: 110, Radius: 16, Background: motionColors[i], Transition: shared(tileMatch{i})})
							ui.Row().Style(row.With(ui.Style{Gap: 10})).Children(func() {
								ui.Text(tileHeadings[i]).Style(ui.Style{FontSize: 18, FontWeight: s.Bold, Grow: 1, Transition: shared(tileTitle{i})}).
									ContentTransition(tileMorph)
								ui.Button("Close").OnClick(func() { open.Set(-1) })
							})
						})
					})
				})
			})
		},
		func() {
			card("Cards that turn over", func() {
				ui.Text("Turned in 3D and seen in perspective, each face hides while it is turned away.").Style(small)
				flipped := ui.NewSignal(false)
				turn := func(face ui.Style, back float32) func() ui.Style {
					return func() ui.Style {
						t := back
						if flipped.Get() {
							t += 180
						}
						return face.With(ui.Style{Pose: s.Pose{RotateY: t, Perspective: 800}})
					}
				}
				flip := func() { flipped.Set(!flipped.Peek()) }
				ui.Box().Style(flipStage).Children(func() {
					ui.Box().Style(flipCard).Children(func() {
						ui.Column().Style(turn(flipFront, 0)).OnClick(flip).Children(func() {
							ui.Text("Front").Style(ui.Style{FontWeight: s.Bold})
							ui.Text("Click to turn over").Style(small)
						})
						ui.Column().Style(turn(flipBack, 180)).OnClick(flip).Children(func() {
							ui.Text("Back").Style(ui.Style{FontWeight: s.Bold, TextColor: s.Palette.AccentText})
						})
					})
				})
			})
		},
		func() {
			card("Morphing text and icons", func() {
				ui.Text("Characters move to where the new text has them, and icons replace each other, in frames that only paint.").Style(small)
				playing := ui.NewSignal(false)
				ui.Row().Style(row.With(ui.Style{Gap: 12})).Children(func() {
					ui.Button("").Label("Play").OnClick(func() { playing.Set(!playing.Peek()) }).Children(func() {
						ui.Icon(func() *ui.SVG {
							if playing.Get() {
								return pauseIcon
							}
							return playIcon
						}).ContentTransition(ui.ContentTransition{Animation: ui.Snappy})
					})
					ui.Text(func() string {
						if playing.Get() {
							return "Now playing: Ocean at dusk"
						}
						return "Paused at dusk"
					}).Style(ui.Style{FontSize: 16, FontWeight: s.Bold}).ContentTransition(tileMorph)
				})
			})
		},
		func() {
			card("Keyframes", func() {
				ui.Text("A sequence of keyframes pulses the heart; a timeline places tweens one after another, and plays them forward and back.").Style(small)
				beats := []ui.Keyframe{
					{At: 0, Value: 1},
					{At: 150 * time.Millisecond, Value: 1.35, Ease: ui.EaseOut},
					{At: 300 * time.Millisecond, Value: 0.9, Ease: ui.EaseInOut},
					{At: 450 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
				}
				pulse := ui.Keyframes(beats)
				ui.Row().Style(row.With(ui.Style{Gap: 12})).Children(func() {
					ui.Box().Label("Heart").Style(func() ui.Style {
						return heart.With(ui.Style{Pose: s.Pose{Scale: pulse.Get()}})
					})
					ui.Button("Beat").OnClick(func() { pulse.Play(beats) })
				})
				tl := ui.NewTimeline(ui.TimelineOptions{Paused: true})
				x := tl.Tween(ui.Tween{From: 0, To: 160, Duration: 600 * time.Millisecond, Ease: ui.EaseInOut})
				spin := tl.Tween(ui.Tween{From: 0, To: 180, Duration: 400 * time.Millisecond}, ui.AfterPrevious(-200*time.Millisecond))
				fade := tl.Tween(ui.Tween{From: 1, To: 0.35, Duration: 300 * time.Millisecond})
				ui.Box().Style(timelineLane).Children(func() {
					ui.Box().Label("Block").Style(func() ui.Style {
						return block.With(ui.Style{Pose: s.Pose{X: x.Get(), Rotate: spin.Get()}, Opacity: s.Frac(fade.Get())})
					})
				})
				ui.Row().Style(row).Children(func() {
					ui.Button("Play").OnClick(tl.Restart)
					ui.Button("Reverse").OnClick(tl.Reverse)
				})
			})
		},
	)
}
