package mobile

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwipeAction is a button a SwipeRow reveals.
type SwipeAction struct {
	Label string
	// Color is its background, the theme's Danger for one that is
	// Destructive, or else its Accent, when not set.
	Color       style.Color
	Destructive bool
	OnTap       func()
}

// SwipeOptions are the actions a SwipeRow reveals.
type SwipeOptions struct {
	Leading, Trailing []SwipeAction
}

// SwipeState is how a SwipeRow rests, for the app to close it: its zero
// value is a closed row.
type SwipeState struct {
	rest *ui.Signal[float32]
}

func (s *SwipeState) offset() *ui.Signal[float32] {
	if s.rest == nil {
		s.rest = ui.NewSignal[float32](0)
	}
	return s.rest
}

// Close puts the row back, hiding its actions.
func (s *SwipeState) Close() { s.offset().Set(0) }

// Open reports whether the row shows its actions.
func (s *SwipeState) Open() bool { return s.offset().Get() != 0 }

const swipeActionWidth = 80

// SwipeRow shows content that a finger swipes aside to reveal actions
// behind it, as UITableView's swipe actions: Trailing as it goes left,
// Leading as it goes right. A finger going down the list scrolls the list
// instead. s keeps how it rests, nil for the row's own.
//
//	mobile.SwipeRow(c, nil, mobile.SwipeOptions{
//		Trailing: []mobile.SwipeAction{{Label: "Delete", Destructive: true, OnTap: func() { app.remove(id) }}},
//	}, func() { ui.Text(c, title) })
func SwipeRow(c *ui.Context, s *SwipeState, o SwipeOptions, content func()) ui.Element {
	if s == nil {
		s = &SwipeState{}
	}
	rest := s.offset()
	trailing := float32(len(o.Trailing)) * swipeActionWidth
	leading := float32(len(o.Leading)) * swipeActionWidth
	box := ui.Box(c).BaseStyle(ui.Style{Width: style.Fill, Overflow: style.Clip})
	d := newDrag(c, style.Horizontal)
	box.Children(func() {
		actions := func(list []SwipeAction, end bool) {
			if len(list) == 0 {
				return
			}
			st := ui.Style{Direction: style.Horizontal, Position: style.Absolute, Top: style.Px(0), Bottom: style.Px(0), Align: style.Stretch}
			if end {
				st.Right = style.Px(0)
			} else {
				st.Left = style.Px(0)
			}
			ui.Row(c).Style(st).Children(func() {
				for _, a := range list {
					bg := a.Color
					if !bg.IsSet() {
						bg = style.Palette.Accent
						if a.Destructive {
							bg = style.Palette.Danger
						}
					}
					ui.Row(c).Style(ui.Style{Direction: style.Horizontal, Width: style.Px(swipeActionWidth), Align: style.Center, Justify: style.Center, Background: bg}).
						Role(ui.RoleButton).Label(a.Label).OnClick(func() {
						s.Close()
						if a.OnTap != nil {
							a.OnTap()
						}
					}).Children(func() {
						ui.Text(c, a.Label).Style(ui.Style{TextColor: style.RGB(255, 255, 255), FontSize: 14, TextAlign: style.Center})
					})
				}
			})
		}
		actions(o.Leading, false)
		actions(o.Trailing, true)
		// The content, over them.
		face := ui.Box(c).Style(func() ui.Style {
			return ui.Style{Width: style.Fill, Background: style.Palette.Background,
				Pose: style.Pose{X: rest.Get() + d.at.Get(), Scale: 1}, Transition: d.transition()}
		})
		d.on(face).OnClick(func() {
			// A tap on the content of an open row closes it.
			if !d.moved && rest.Peek() != 0 {
				s.Close()
			}
		})
		d.bounds = func() (float32, float32) {
			r := rest.Peek()
			return -trailing - r, leading - r
		}
		d.release = func(pos, velocity float32) {
			to := rest.Peek() + pos + throw(velocity)
			points := []float32{0}
			if trailing > 0 {
				points = append(points, -trailing)
			}
			if leading > 0 {
				points = append(points, leading)
			}
			rest.Set(points[nearest(to, points)])
		}
		face.Children(content)
	})
	return box
}
