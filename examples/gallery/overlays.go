package main

import (
	"fmt"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	overlaysRow = ui.Style{Direction: s.Horizontal, Gap: 10, Align: s.Center}
	menuEntry   = ui.Style{Padding: s.Pad(6, 12), Radius: 5, Width: 180, Cursor: s.CursorPointer,
		Hover: &ui.Style{Background: s.Palette.Accent, TextColor: s.Palette.AccentText}}
	cardBox = ui.Style{Direction: s.Horizontal, Gap: 4, Align: s.Center, Padding: s.Pad(2, 2, 2, 12), Radius: 6,
		BorderWidth: 1, BorderColor: s.Palette.Border}
	more = ui.Style{Padding: s.Pad(4), Radius: 6, Hover: &ui.Style{Background: s.Palette.SurfaceHover}}
)

func (g *gallery) overlays(c *ui.Context) {
	notes := ui.NewSignal(12)
	alert, menu := ui.NewSignal(false), ui.NewSignal(false)
	cardDid, cardPinned, cardZoom := ui.NewSignal(""), ui.NewSignal(false), ui.NewSignal("Medium")
	card(c, "Overlays", func() {
		ui.Row(c).Style(overlaysRow).Children(func() {
			ui.PrimaryButton(c, "Open dialog").OnClick(func() { g.dialog.Set(true) })
			var anchor ui.Element
			anchor = ui.Button(c, "Menu ▾").OnClick(func() { menu.Set(!menu.Peek()) })
			ui.Popover(c, anchor, menu, func(panel ui.Element) {
				for _, item := range []string{"New file", "Open…", "Save as…"} {
					ui.Row(c).Style(menuEntry).Role(ui.RoleMenuItem).Label(item).OnClick(func() { menu.Set(false) }).
						Children(func() { ui.Text(c, item) })
				}
			})
			// A menu drawn in the window, with the theme's look, rather than
			// the system's: on a right-click, and below the card's ⋯ button.
			cardMenu := func(m *ui.Menu) {
				m.Item("Duplicate").Shortcut(ui.Cmd, ui.KeyD).OnClick(func() { cardDid.Set("Duplicated") })
				m.Item("Pinned").Checked(cardPinned.Peek()).OnClick(func() { cardPinned.Set(!cardPinned.Peek()) })
				m.Submenu("Zoom", func(m *ui.Menu) {
					for _, z := range []string{"Small", "Medium", "Large"} {
						m.Item(z).Radio(cardZoom.Peek() == z).OnClick(func() { cardZoom.Set(z) })
					}
				})
				m.Separator()
				m.Item("Delete").Disabled(cardPinned.Peek()).OnClick(func() { cardDid.Set("Deleted") })
			}
			ui.Row(c).Style(cardBox).Focusable().Label("Card").PopoverMenu(cardMenu).Children(func() {
				ui.Text(c, func() string {
					if d := cardDid.Get(); d != "" {
						return d
					}
					return "Right-click me"
				})
				ui.Box(c).Style(more).Role(ui.RoleButton).Focusable().Label("More").PopoverMenuButton(cardMenu).
					Children(func() { ui.Icon(c, dotsIcon) })
			})
			ui.Button(c, "Hover me").Tooltip("Tooltips show after the pointer rests a moment.")
			ui.Button(c, "Alert").OnClick(func() { alert.Set(true) })
			ui.Button(c, "Delete a note").OnClick(func() {
				notes.Update(dec)
				c.ToastAction("Note deleted", "Undo", func() { notes.Update(inc) })
			})
			ui.Button(c, "Native dialog").OnClick(func() {
				go mygo.Dialog.Message(mygo.MessageOptions{Parent: g.win, Message: "Native dialogs work from MyGo UI windows too."})
			})
		})
	})
	ui.Text(c, func() string {
		return fmt.Sprintf("%d notes. Undo in the toast brings a deleted one back.", notes.Get())
	}).Style(small)
	ui.AlertDialog(c, alert, "Delete “Notes”?", "This deletes the note on all your devices. You can't undo this.",
		ui.AlertButton{Label: "Cancel"},
		ui.AlertButton{Label: "Delete", Destructive: true, OnClick: func() {
			notes.Update(dec)
			c.Toast("Note deleted")
		}})
}
