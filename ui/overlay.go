package ui

import (
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// Overlay makes the elements fn makes above the window's content, for as
// long as the component calling it lasts: inside a Show, while it shows.
// They are placed with Position Absolute in the window, and the pointer
// goes through the overlay where they are not:
//
//	ui.Show(c, offline, func() {
//		ui.Overlay(c, func() {
//			ui.Text(c, "Offline").Style(ui.Style{Position: s.Absolute, Top: 12, Right: 12})
//		})
//	})
func Overlay(c *Context, fn func()) {
	l := &layer{flags: layerFill}
	c.showLayer(func() bool { return true }, l, func(Element) { fn() })
}

// popoverStyle is the look of a popover's panel. The looks of overlays
// are functions, not variables, which apps without overlays would make as
// they start.
func popoverStyle() Style {
	return Style{
		Padding: style.Pad(8), Gap: 4, Radius: 8, MinWidth: 120,
		Background: style.Palette.Background, BorderWidth: 1, BorderColor: style.Palette.Border,
		Shadow: style.Shadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.16)},
	}
}

// Popover shows a panel beside anchor while open is true, below it unless
// place says otherwise: fn gets the panel, to style (Element.Style merges
// over its look), and makes its content. A press outside the panel or
// Escape sets open to false; the press goes on to what is under the
// pointer, as with the web's popovers, but one on the anchor does not
// close it, so that an anchor toggling open closes it. Where there is no
// room on its side, the panel goes to the other side, and it follows the
// anchor as the window lays out and scrolls.
//
//	more := ui.Button(c, "More ▾").OnClick(func() { open.Set(!open.Peek()) })
//	ui.Popover(c, more, open, func(panel ui.Element) {
//		ui.Button(c, "Rename").OnClick(func() { open.Set(false); renaming.Set(true) })
//	})
//
// Tab goes through the panel's elements after the anchor, and as it
// closes with the focus in it, the focus goes back to the element that
// had it as it opened. The panel's elements are made each time it opens
// and go as it closes.
func Popover(c *Context, anchor Element, open *Signal[bool], fn func(panel Element), place ...Placement) {
	l := &layer{flags: layerOutside | layerEscape, anchor: anchor.node(), dismiss: func() { open.Set(false) }}
	if len(place) > 0 {
		l.place = place[0]
	}
	if l.place.Offset == 0 {
		l.place.Offset = 4
	}
	expands(anchor, open.Get)
	c.showLayer(open.Get, l, func(panel Element) {
		panel.baseStyle(popoverStyle()).Role(RolePopup)
		fn(panel)
	})
}

// expands tells assistive technology that el opens a popup, expanded
// while open reports true.
func expands(el Element, open func() bool) {
	id := el.node()
	if id == 0 {
		return
	}
	e := el.c.e
	bindBool(open, func(on bool) {
		if e.n(id).flags&flagRemoved != 0 {
			return
		}
		x := e.x(id)
		x.states &^= platform.AccessExpanded
		if on {
			x.states |= platform.AccessExpanded
		}
		e.mark(id, dirtyAccess)
	})
}

// backdropStyle is the look of a dialog's backdrop, and dialogStyle of
// its panel.
func backdropStyle() Style {
	return Style{Align: style.Center, Justify: style.Center, Padding: style.Pad(24), Background: style.RGBA(0, 0, 0, 0.4)}
}

func dialogStyle() Style {
	return Style{
		MinWidth: 280, MaxWidth: 560, Padding: style.Pad(20), Gap: 12, Radius: 12,
		Background: style.Palette.Background, BorderWidth: 1, BorderColor: style.Palette.Border,
		Shadow: style.Shadow{Y: 12, Blur: 40, Color: style.RGBA(0, 0, 0, 0.25)},
	}
}

// Dialog shows a panel over the dimmed window while open is true: fn gets
// the panel, to style, and makes its content. A press outside the panel
// or Escape sets open to false.
//
// A dialog keeps the keyboard: as it opens the focus goes to its first
// element that takes it, unless one of its elements took it (Focus), Tab
// goes round its elements, and the window's shortcuts made outside it
// wait. What is behind it takes no input, and assistive technology sees
// only the dialog. As it closes, the focus goes back to the element that
// had it as it opened.
//
//	ui.Dialog(c, renaming, func(panel ui.Element) {
//		ui.Text(c, "Rename").Style(ui.Style{FontWeight: s.Bold})
//		ui.TextInput(c, name).OnSubmit(func() { renaming.Set(false) })
//	})
func Dialog(c *Context, open *Signal[bool], fn func(panel Element)) {
	dialog(c, open, layerModal|layerFill|layerOutside|layerEscape, func(back, panel Element) {
		panel.Role(RoleDialog)
		fn(panel)
	})
}

// dialog shows a modal layer: a backdrop over the window, centering a
// panel that fn fills.
func dialog(c *Context, open *Signal[bool], flags layerFlags, fn func(back, panel Element)) {
	l := &layer{flags: flags, dismiss: func() { open.Set(false) }}
	c.showLayer(open.Get, l, func(back Element) {
		back.baseStyle(backdropStyle())
		panel := c.add(kindBox).baseStyle(dialogStyle())
		l.panel = panel.id
		panel.Children(func() { fn(back, panel) })
		if m := c.e.motion; m != nil {
			// The backdrop fades in and out as the panel comes and goes.
			if fade, ok := m.fadeWith(c.e.style(panel.id)); ok {
				back.baseStyle(backdropStyle().With(fade))
			}
		}
	})
}

// AlertButton is a button of an AlertDialog: its label, whether it does
// what cannot be undone, and what it does.
type AlertButton struct {
	Label string
	// Destructive shows the label in the theme's Danger color, and keeps
	// the button from being the default.
	Destructive bool
	OnClick     func()
}

// AlertDialog asks about something important over the window while open
// is true: a title, a message and buttons, the last that is not
// Destructive being the default, in the accent color, with the focus,
// which Enter clicks. A click on a button runs its OnClick and closes the
// alert; Escape closes it choosing no button. A press outside it does
// nothing.
//
//	ui.AlertDialog(c, asking, "Move “Notes” to the Trash?", "You can put it back from the Trash.",
//		ui.AlertButton{Label: "Cancel"},
//		ui.AlertButton{Label: "Move to Trash", OnClick: app.trash})
func AlertDialog(c *Context, open *Signal[bool], title, message string, buttons ...AlertButton) {
	def := -1
	for i, b := range buttons {
		if !b.Destructive {
			def = i
		}
	}
	dialog(c, open, layerModal|layerFill|layerEscape|layerSwallow, func(back, panel Element) {
		panel.Role(RoleAlertDialog).Label(title).Style(Style{MaxWidth: 420})
		c.e.x(panel.id).desc = message
		Text(c, title).Style(Style{FontWeight: style.Bold, FontSize: c.e.theme.FontSize + 2})
		if message != "" {
			Text(c, message).Style(Style{TextColor: style.Palette.TextMuted})
		}
		Row(c).Style(Style{Gap: 8, Justify: style.End, Padding: style.Pad(8, 0, 0, 0)}).Children(func() {
			for i, b := range buttons {
				var el Element
				if i == def {
					el = PrimaryButton(c, b.Label)
				} else {
					el = Button(c, b.Label)
				}
				if b.Destructive {
					el.Style(Style{TextColor: style.Palette.Danger})
				}
				el.OnClick(func() {
					open.Set(false)
					if b.OnClick != nil {
						b.OnClick()
					}
				})
				if i == def {
					c.e.setFocus(el.id, c.e.focusVisible)
				}
			}
		})
	})
}
