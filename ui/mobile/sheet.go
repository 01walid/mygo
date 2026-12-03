package mobile

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SheetOptions are how a Sheet rests.
type SheetOptions struct {
	// Detents are the heights it rests at, as fractions of the window's,
	// in any order: UISheetPresentationController's medium and large are
	// {0.5, 0.92}. It opens at the first, and at 0.5 when there is none.
	Detents []float32
	// NoGrabber hides the grabber at its top.
	NoGrabber bool
	// NoDismiss keeps it from going away by a drag, a tap outside or back.
	NoDismiss bool
	// Background is its color, the theme's Background when not set.
	Background style.Color
	// Label names it for assistive technology.
	Label string
}

// closing is how long a sheet or a drawer takes to go, before it leaves
// the window.
const closing = 400 * time.Millisecond

// Sheet shows a panel coming up from the bottom of the window while open
// is true, over what is under it, dimmed: a finger drags it among its
// detents, and down and away, which sets open to false, as do a tap
// outside it and back (Android's, and Escape). What it holds that scrolls
// scrolls first.
//
//	mobile.Sheet(app.filters, mobile.SheetOptions{Detents: []float32{0.5, 0.92}}, func() {
//		ui.Text("Filters")
//	})
func Sheet(open *ui.Signal[bool], o SheetOptions, content func()) {
	c := ui.Current()
	detents := o.Detents
	if len(detents) == 0 {
		detents = []float32{0.5}
	}
	tall := float32(0)
	for _, d := range detents {
		tall = max(tall, d)
	}
	bg := o.Background
	if !bg.IsSet() {
		bg = style.Palette.Background
	}
	// detent is the detent it rests at, len(detents) for closed; shown
	// says it is in the window, which it stays in as it goes down.
	detent := ui.NewSignal(len(detents))
	shown := ui.NewSignal(false)
	stop := func() {} // cancels the timer set, as the sheet goes
	ui.OnCleanup(func() { stop() })
	ui.Effect(func() {
		if open.Get() {
			ui.Untrack(func() struct{} {
				shown.Set(true)
				// From below the window, up to the first detent.
				stop()
				stop = c.After(time.Millisecond, func() {
					if open.Peek() {
						detent.Set(0)
					}
				})
				return struct{}{}
			})
		} else if ui.Untrack(shown.Peek) {
			detent.Set(len(detents))
			stop()
			stop = c.After(closing, func() {
				if !open.Peek() {
					shown.Set(false)
				}
			})
		}
	})
	// rest is how far down the panel rests at detent i, in percent of its
	// height (tall of the window's).
	rest := func(i int) float32 {
		if i >= len(detents) {
			return 100
		}
		return (tall - detents[i]) / tall * 100
	}
	dismiss := func() {
		if !o.NoDismiss {
			open.Set(false)
		}
	}
	d := newDrag(c, style.Vertical)
	safe := c.SafeArea()
	ui.Show(shown, func() {
		ui.Overlay(func() {
			var panel ui.Element
			back := ui.Box().Style(func() ui.Style {
				frac := 1 - rest(detent.Get())/100
				if h := ui.Untrack(panel.Bounds).H; h > 0 {
					frac -= d.at.Get() / h
				}
				return ui.Style{Position: style.Absolute, Left: style.Px(0), Top: style.Px(0), Right: style.Px(0), Bottom: style.Px(0),
					Background: scrim(frac), Transition: d.transition()}
			}).Modal().OverlayShortcut(0, ui.KeyEscape, dismiss).OnClick(dismiss)
			back.Children(func() {
				panel = ui.Column().Style(func() ui.Style {
					return ui.Style{Position: style.Absolute, Left: style.Px(0), Right: style.Px(0), Bottom: style.Px(0), Height: style.Percent(tall * 100),
						Background: bg, Radius: overlayRadius(), Shadow: style.Shadow{Y: -2, Blur: 16, Color: style.RGBA(0, 0, 0, 0.18)},
						Pose: style.Pose{Y: d.at.Get(), YPercent: rest(detent.Get()), Scale: 1}, Transition: d.transition()}
				}).Role(ui.RoleDialog).Label(o.Label).OnClick(func() {}) // clicks in it stay in it
				d.on(panel)
				d.bounds = func() (float32, float32) {
					h := panel.Bounds().H
					at := rest(detent.Peek()) / 100 * h
					lo, hi := -at, h-at
					if o.NoDismiss {
						hi = (rest(len(detents)-1)/100)*h - at
						for i := range detents {
							hi = max(hi, rest(i)/100*h-at)
						}
					}
					return lo, hi
				}
				d.release = func(pos, velocity float32) {
					h := panel.Bounds().H
					if h <= 0 {
						return
					}
					to := rest(detent.Peek())/100*h + pos + throw(velocity)
					var points []float32
					for i := range detents {
						points = append(points, rest(i)/100*h)
					}
					if !o.NoDismiss {
						points = append(points, h)
					}
					i := nearest(to, points)
					detent.Set(i)
					if i >= len(detents) {
						open.Set(false)
					}
				}
				panel.Children(func() {
					if !o.NoGrabber {
						ui.Box().Style(ui.Style{Width: style.Px(36), Height: style.Px(5), Radius: 2.5, Background: style.Palette.TextMuted.Alpha(0.35),
							AlignSelf: style.Center, NoShrink: true, Top: style.Px(8)})
						ui.Box().Style(ui.Style{Height: style.Px(12), NoShrink: true})
					}
					// Clear of the home indicator, which it reaches down under.
					ui.Column().Style(func() ui.Style {
						return ui.Style{Grow: 1, Padding: style.Pad(0, 0, safe.Get().Bottom, 0)}
					}).Children(content)
				})
			})
		})
	})
}

// Action is a choice of an ActionSheet.
type Action struct {
	Label string
	// Destructive shows that it destroys something, in the theme's Danger.
	Destructive bool
	// Disabled grays it, and it does nothing.
	Disabled bool
	// OnTap runs as it is chosen; the sheet then closes.
	OnTap func()
}

// ActionSheetOptions are what an ActionSheet says.
type ActionSheetOptions struct {
	Title, Message string
	// Cancel is what its button of going back says, "Cancel" by default.
	Cancel string
}

// ActionSheet shows a list of choices coming up from the bottom of the
// window while open is true: iOS's action sheet on Cupertino, a bottom
// sheet's list on Material. Choosing one, or going back, sets open to
// false.
func ActionSheet(open *ui.Signal[bool], o ActionSheetOptions, actions ...Action) {
	if o.Cancel == "" {
		o.Cancel = "Cancel"
	}
	if Current() == Cupertino {
		Sheet(open, SheetOptions{Detents: []float32{0.6}, NoGrabber: true, Background: style.Transparent, Label: o.Title}, func() {
			ui.Column().Style(ui.Style{Padding: style.Pad(0, 8, 8, 8), Gap: 8, Grow: 1, Justify: style.End}).Children(func() {
				ui.Column().Style(ui.Style{Background: style.Palette.Surface, Radius: 14, Overflow: style.Clip}).Children(func() {
					if o.Title != "" || o.Message != "" {
						ui.Column().Style(ui.Style{Padding: style.Pad(14, 16), Align: style.Center, Gap: 2}).Children(func() {
							if o.Title != "" {
								ui.Text(o.Title).Style(ui.Style{FontSize: 13, FontWeight: style.Bold, TextColor: style.Palette.TextMuted})
							}
							if o.Message != "" {
								ui.Text(o.Message).Style(ui.Style{FontSize: 13, TextColor: style.Palette.TextMuted, TextAlign: style.Center})
							}
						})
						ui.Divider()
					}
					for i, a := range actions {
						if i > 0 {
							ui.Divider()
						}
						actionRow(a, open, 57, true)
					}
				})
				cancel := ui.Row().BaseStyle(ui.Style{Direction: style.Horizontal, Height: style.Px(57), Align: style.Center, Justify: style.Center,
					Background: style.Palette.Surface, Radius: 14, Pressed: pressStyle()}).Role(ui.RoleButton).Label(o.Cancel).
					OnClick(func() { open.Set(false) })
				cancel.Children(func() {
					ui.Text(o.Cancel).Style(ui.Style{FontWeight: style.Bold, TextColor: style.Palette.Accent, FontSize: 20})
				})
			})
		})
		return
	}
	Sheet(open, SheetOptions{Detents: []float32{0.5}, Label: o.Title}, func() {
		ui.Column().Style(ui.Style{Grow: 1}).Children(func() {
			if o.Title != "" {
				ui.Text(o.Title).Style(ui.Style{TextColor: style.Palette.TextMuted, Padding: style.Pad(12, 24)})
			}
			for _, a := range actions {
				actionRow(a, open, 52, false)
			}
		})
	})
}

func actionRow(a Action, open *ui.Signal[bool], height float32, centered bool) {
	color := style.Palette.Accent
	size := float32(20)
	justify := style.Center
	if !centered {
		color, size, justify = style.Palette.Text, 16, style.Start
	}
	if a.Destructive {
		color = style.Palette.Danger
	}
	row := ui.Row().BaseStyle(ui.Style{Direction: style.Horizontal, Height: style.Px(height), Align: style.Center, Justify: justify,
		Padding: style.Pad(0, 24), Pressed: pressStyle(), Disabled: &ui.Style{Opacity: style.Frac(0.4)}}).
		Role(ui.RoleButton).Label(a.Label).Disabled(a.Disabled).OnClick(func() {
		open.Set(false)
		if a.OnTap != nil {
			a.OnTap()
		}
	})
	row.Children(func() { ui.Text(a.Label).Style(ui.Style{TextColor: color, FontSize: size}) })
	press(row)
}
