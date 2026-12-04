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
	cardBox = ui.Style{Direction: s.Horizontal, Gap: 4, Align: s.Center, Padding: s.Pad(2, 2, 2, 12).Logical(), Radius: 6,
		BorderWidth: 1, BorderColor: s.Palette.Border}
	more = ui.Style{Padding: s.Pad(4), Radius: 6, Hover: &ui.Style{Background: s.Palette.SurfaceHover}}
)

func (g *gallery) overlays() {
	c := ui.Current()
	notes := ui.NewSignal(12)
	alert, menu := ui.NewSignal(false), ui.NewSignal(false)
	cardDid, cardPinned, cardZoom := ui.NewSignal(""), ui.NewSignal(false), ui.NewSignal("Medium")
	card("Overlays", func() {
		ui.Row().Style(overlaysRow).Children(func() {
			ui.PrimaryButton("Open dialog").OnClick(func() { g.dialog.Set(true) })
			var anchor ui.Element
			anchor = ui.Button("Menu ▾").OnClick(func() { menu.Set(!menu.Peek()) })
			ui.Popover(anchor, menu, func(panel ui.Element) {
				for _, item := range []string{"New file", "Open…", "Save as…"} {
					ui.Row().Style(menuEntry).Role(ui.RoleMenuItem).Label(item).OnClick(func() { menu.Set(false) }).
						Children(func() { ui.Text(item) })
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
			ui.Row().Style(cardBox).Focusable().Label("Card").PopoverMenu(cardMenu).Children(func() {
				ui.Text(func() string {
					if d := cardDid.Get(); d != "" {
						return d
					}
					return "Right-click me"
				})
				ui.Box().Style(more).Role(ui.RoleButton).Focusable().Label("More").PopoverMenuButton(cardMenu).
					Children(func() { ui.Icon(dotsIcon) })
			})
			ui.Button("Hover me").Tooltip("Tooltips show after the pointer rests a moment.")
			ui.Button("Alert").OnClick(func() { alert.Set(true) })
			ui.Button("Delete a note").OnClick(func() {
				notes.Update(dec)
				c.ToastAction("Note deleted", "Undo", func() { notes.Update(inc) })
			})
			ui.Button("Native dialog").OnClick(func() {
				go mygo.Dialog.Message(mygo.MessageOptions{Parent: g.win, Message: "Native dialogs work from MyGo UI windows too."})
			})
		})
	})
	ui.Text(func() string {
		return fmt.Sprintf("%d notes. Undo in the toast brings a deleted one back.", notes.Get())
	}).Style(small)
	ui.AlertDialog(alert, "Delete “Notes”?", "This deletes the note on all your devices. You can't undo this.",
		ui.AlertButton{Label: "Cancel"},
		ui.AlertButton{Label: "Delete", Destructive: true, OnClick: func() {
			notes.Update(dec)
			c.Toast("Note deleted")
		}})
}
