package mobile

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TopBarOptions are what a TopBar shows.
type TopBarOptions struct {
	Title string
	// Leading and Trailing make what goes at its ends, as buttons.
	Leading, Trailing func()
	// Large shows the title large, under the bar, as UINavigationBar's
	// large titles.
	Large bool
	// Background is its color, the theme's Background when not set.
	Background style.Color
}

// TopBar shows a bar across the top of a screen, drawn by the app rather
// than the system: its title centered on Cupertino and from the start on
// Material, for screens of one window that route within it (ui.Router).
func TopBar(o TopBarOptions) ui.Element {
	cupertino := Current() == Cupertino
	bg := o.Background
	if !bg.IsSet() {
		bg = style.Palette.Background
	}
	height, size := float32(44), float32(17)
	if !cupertino {
		height, size = 56, 22
	}
	bar := ui.Column().BaseStyle(ui.Style{Width: style.Fill, Background: bg, NoShrink: true}).Role(ui.RoleGroup)
	bar.Children(func() {
		ui.Row().Style(ui.Style{Direction: style.Horizontal, Height: style.Px(height), Align: style.Center, Padding: style.Pad(0, 4), Gap: 4}).Children(func() {
			ui.Row().Style(ui.Style{Direction: style.Horizontal, Align: style.Center, MinWidth: style.Px(48)}).Children(func() {
				if o.Leading != nil {
					o.Leading()
				}
			})
			title := ui.Style{Direction: style.Horizontal, Grow: 1, Align: style.Center}
			if cupertino {
				title.Justify = style.Center
			}
			ui.Row().Style(title).Children(func() {
				if !o.Large {
					ui.Text(o.Title).Style(ui.Style{FontSize: size, FontWeight: style.Semibold, MaxLines: 1})
				}
			})
			ui.Row().Style(ui.Style{Direction: style.Horizontal, Align: style.Center, Justify: style.End, MinWidth: style.Px(48)}).Children(func() {
				if o.Trailing != nil {
					o.Trailing()
				}
			})
		})
		if o.Large {
			ui.Text(o.Title).Style(ui.Style{FontSize: 34, FontWeight: style.Bold, Padding: style.Pad(0, 16, 8, 16)})
		}
	})
	return bar
}

// BarButton is a destination of a BottomBar.
type BarButton struct {
	Label string
	// Icon draws it, in color, in r: lines and shapes (ui.Painter).
	Icon func(p *ui.Painter, r ui.Rect, color style.Color)
	// Badge shows a count or a word on it.
	Badge string
}

// BottomBar shows a bar of destinations across the bottom of a screen,
// choosing selected: UITabBar's on Cupertino, Material's navigation bar on
// Material, drawn by the app rather than the system, its background
// reaching down under the home indicator (Context.SafeArea). It hides
// while the keyboard shows.
func BottomBar(selected *ui.Signal[int], buttons ...BarButton) ui.Element {
	cupertino := Current() == Cupertino
	height, size := float32(49), float32(10)
	if !cupertino {
		height, size = 80, 12
	}
	safe := ui.Current().SafeArea()
	bar := ui.Row().BaseStyle(ui.Style{Direction: style.Horizontal, Width: style.Fill, Background: style.Palette.Surface, NoShrink: true}).Role(ui.RoleTabList)
	// The keyboard covers it, as it does the system's.
	bar.Hidden(func() bool { return safe.Get().Bottom > keyboardAtLeast })
	bar.Children(func() {
		// Down to the screen's edge, under the home indicator or the
		// system's bar: the window's root keeps the bar above it.
		ui.Box().Style(func() ui.Style {
			return ui.Style{Position: style.Absolute, Left: style.Px(0), Right: style.Px(0), Top: style.Percent(100),
				Height: style.Px(safe.Get().Bottom), Background: style.Palette.Surface}
		})
		for i, b := range buttons {
			on := func() bool { return selected.Get() == i }
			color := func() style.Color {
				if on() {
					return style.Palette.Accent
				}
				return style.Palette.TextMuted
			}
			item := ui.Column().Style(ui.Style{Grow: 1, Height: style.Px(height), Align: style.Center, Justify: style.Center, Gap: 2}).
				Role(ui.RoleTab).Label(b.Label).Checked(on).OnClick(func() { selected.Set(i) })
			item.Children(func() {
				icon := ui.Box().Style(func() ui.Style {
					if !cupertino && on() {
						return ui.Style{Width: style.Px(56), Height: style.Px(32), Radius: 16, Background: style.Palette.Accent.Alpha(0.18)}
					}
					return ui.Style{Width: style.Px(28), Height: style.Px(24)}
				})
				if b.Icon != nil {
					icon.Draw(func(p *ui.Painter, r ui.Rect) {
						s := float32(24)
						col := ui.Untrack(color)
						b.Icon(p, ui.Rect{X: r.X + (r.W-s)/2, Y: r.Y + (r.H-s)/2, W: s, H: s}, col)
					})
					ui.Effect(func() {
						on()
						icon.Repaint()
					})
				}
				if b.Badge != "" {
					icon.Children(func() {
						ui.Text(b.Badge).Style(ui.Style{Position: style.Absolute, Top: style.Px(-2), Right: style.Px(-6), FontSize: 10, Padding: style.Pad(0, 4),
							Radius: 8, Background: style.Palette.Danger, TextColor: style.RGB(255, 255, 255)})
					})
				}
				ui.Text(b.Label).Style(func() ui.Style { return ui.Style{FontSize: size, TextColor: color(), NoWrap: true} })
			})
		}
	})
	return bar
}

// keyboardAtLeast tells a keyboard from the system's bars in the window's
// inset at the bottom, in DIPs.
const keyboardAtLeast = 120

// DrawerOptions are how a Drawer shows.
type DrawerOptions struct {
	// Width is how wide it is, 300 by default.
	Width float32
	// End puts it at the end of the window, rather than the start: the
	// right, or the left right to left.
	End bool
}

// Drawer shows a panel sliding in from the side of the window while open
// is true, over what is under it, dimmed, as Material's navigation drawer:
// a finger drags it away, and a tap outside and back close it, which set
// open to false.
func Drawer(open *ui.Signal[bool], o DrawerOptions, content func()) {
	c := ui.Current()
	width := o.Width
	if width <= 0 {
		width = 300
	}
	// The side it slides in from, physical: the start is the right right
	// to left.
	right := o.End != (c.Direction() == ui.RightToLeft)
	sign := float32(-1)
	if right {
		sign = 1
	}
	in := ui.NewSignal(false)
	shown := ui.NewSignal(false)
	stop := func() {} // cancels the timer set, as the drawer goes
	ui.OnCleanup(func() { stop() })
	ui.Effect(func() {
		if open.Get() {
			ui.Untrack(func() struct{} {
				shown.Set(true)
				stop()
				stop = c.After(0, func() { in.Set(open.Peek()) })
				return struct{}{}
			})
		} else if ui.Untrack(shown.Peek) {
			in.Set(false)
			stop()
			stop = c.After(closing, func() {
				if !open.Peek() {
					shown.Set(false)
				}
			})
		}
	})
	d := newDrag(c, style.Horizontal)
	ui.Show(shown, func() {
		ui.Overlay(func() {
			back := ui.Box().Style(func() ui.Style {
				frac := float32(0)
				if in.Get() {
					frac = 1 - abs(d.at.Get())/width
				}
				return ui.Style{Position: style.Absolute, Left: style.Px(0), Top: style.Px(0), Right: style.Px(0), Bottom: style.Px(0),
					Background: scrim(frac), Transition: d.transition()}
			}).Modal().OverlayShortcut(0, ui.KeyEscape, func() { open.Set(false) }).OnClick(func() { open.Set(false) })
			back.Children(func() {
				st := ui.Style{Position: style.Absolute, Top: style.Px(0), Bottom: style.Px(0), Width: style.Px(width), Background: style.Palette.Background,
					Shadow: style.Shadow{Blur: 16, Color: style.RGBA(0, 0, 0, 0.2)}}
				if right {
					st.Right = style.Px(0)
				} else {
					st.Left = style.Px(0)
				}
				safe := c.SafeArea()
				panel := ui.Column().Style(func() ui.Style {
					s := st
					area := safe.Get()
					s.Padding = style.Pad(area.Top, 0, area.Bottom, 0)
					x := d.at.Get()
					if !in.Get() {
						x = sign * width
					}
					s.Pose, s.Transition = style.Pose{X: x, Scale: 1}, d.transition()
					return s
				}).Role(ui.RoleDialog).OnClick(func() {})
				d.on(panel)
				d.bounds = func() (float32, float32) {
					if right {
						return 0, width
					}
					return -width, 0
				}
				d.release = func(pos, velocity float32) {
					if abs(pos+throw(velocity)) > width/2 {
						open.Set(false)
					}
				}
				panel.Children(content)
			})
		})
	})
}

// FloatingButton shows Material's floating action button, or a round
// button on Cupertino: place it with Position Absolute.
func FloatingButton(label string, icon func(p *ui.Painter, r ui.Rect, color style.Color)) ui.Element {
	radius := float32(16)
	if Current() == Cupertino {
		radius = 28
	}
	el := ui.Box().BaseStyle(ui.Style{Width: style.Px(56), Height: style.Px(56), Radius: radius, Background: style.Palette.Accent,
		Shadow: style.Shadow{Y: 3, Blur: 8, Color: style.RGBA(0, 0, 0, 0.3)}, Pressed: &ui.Style{Background: style.Palette.AccentPressed}}).
		Role(ui.RoleButton).Label(label).Focusable()
	if icon != nil {
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			icon(p, ui.Rect{X: r.X + 16, Y: r.Y + 16, W: 24, H: 24}, p.Theme().AccentText)
		})
	}
	return press(el)
}
