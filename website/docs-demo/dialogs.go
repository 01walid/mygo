package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// Icons of the dialogs' demos.
var (
	dialogsShare    = icon(`<circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><path d="m8.6 13.5 6.8 4M15.4 6.5l-6.8 4"/>`)
	dialogsBookmark = icon(`<path d="m19 21-7-4-7 4V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z"/>`)
	dialogsRuler    = icon(`<path d="M21.3 15.3 8.7 2.7a1 1 0 0 0-1.4 0L2.7 7.3a1 1 0 0 0 0 1.4l12.6 12.6a1 1 0 0 0 1.4 0l4.6-4.6a1 1 0 0 0 0-1.4z"/><path d="m7.5 10.5 2-2M10.5 13.5l2-2M13.5 16.5l2-2"/>`)
)

var (
	dialogButtons = ui.Style{Direction: ui.Horizontal, Gap: 8, Justify: ui.JustifyEnd}
	dims          = ui.Style{Width: 240, Gap: 12, Padding: ui.Pad(4)}
	dimRow        = ui.Style{Direction: ui.Horizontal, Gap: 10, Align: ui.Center}
	dimLabel      = ui.Style{FontSize: 12, TextColor: ui.Palette.TextMuted, Width: 48}
	dimValue      = ui.Style{FontSize: 12, Width: 28}
	popoverStage  = ui.Style{Direction: ui.Horizontal, Grow: 1, AlignSelf: ui.Stretch, Align: ui.Start, Gap: 24}
	layerStage    = ui.Style{Grow: 1, AlignSelf: ui.Stretch, Align: ui.Center, Justify: ui.JustifyCenter}
	layer         = ui.Style{Align: ui.Center, Justify: ui.JustifyCenter, Background: ui.Palette.Accent, TextColor: ui.Palette.AccentText, FontSize: 12}
	top           = ui.Style{Grow: 1, Align: ui.Center, Gap: 12}
)

func init() {
	demo("dialog", func(c *ui.Context) {
		name, renaming, draft := ui.NewSignal("Notes"), ui.NewSignal(false), ui.NewSignal("")
		rename := func() {
			name.Set(draft.Peek())
			renaming.Set(false)
		}
		ui.Button(c, "Rename…").OnClick(func() {
			draft.Set(name.Peek())
			renaming.Set(true)
		})
		ui.Dialog(c, renaming, func(panel ui.Element) {
			ui.Text(c, "Rename").Style(bold)
			ui.TextInput(c, draft).OnSubmit(rename).Label("Name").Focus()
			ui.Row(c).Style(dialogButtons).Children(func() {
				ui.Button(c, "Cancel").OnClick(func() { renaming.Set(false) })
				ui.PrimaryButton(c, "Rename").OnClick(rename)
			})
		})
		status(c, func() string { return "The folder is “" + name.Get() + "”" })
	})

	// The page's first example; the gallery shows a destructive one.
	demo("alert-dialog", func(c *ui.Context) {
		asking, trashed, canceled := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		ui.Show(c, trashed, func() {
			ui.Button(c, "Put Back").OnClick(func() { trashed.Set(false) })
		}, func() {
			ui.Button(c, "Move to Trash").OnClick(func() {
				asking.Set(true)
				canceled.Set(true) // unless a button says otherwise
			})
		})
		ui.AlertDialog(c, asking, "Move “Notes” to the Trash?", "You can put it back from the Trash.",
			ui.AlertButton{Label: "Cancel"},
			ui.AlertButton{Label: "Move to Trash", OnClick: func() { trashed.Set(true); canceled.Set(false) }})
		status(c, func() string {
			switch {
			case trashed.Get():
				return "Moved “Notes” to the Trash"
			case canceled.Get() && !asking.Get():
				return "Canceled"
			}
			return ""
		})
	})

	// The popover starts open, so that the page shows its panel: the
	// dimensions of a layer, which the layer beside follows.
	demo("popover", func(c *ui.Context) {
		open := ui.NewSignal(true)
		width, height, radius := ui.NewSignal(160.0), ui.NewSignal(96.0), ui.NewSignal(12.0)
		ui.Row(c).Style(popoverStage).Children(func() {
			var b ui.Element
			b = ui.Button(c, "").Label("Dimensions").OnClick(func() { open.Set(!open.Peek()) }).Children(func() {
				ui.Icon(c, dialogsRuler)
				ui.Text(c, "Dimensions").Style(noWrap)
			})
			ui.Popover(c, b, open, func(panel ui.Element) {
				ui.Column(c).Style(dims).Children(func() {
					ui.Column(c).Style(ui.Style{Gap: 2}).Children(func() {
						ui.Text(c, "Dimensions").Style(bold)
						ui.Text(c, "Set the size of the layer.").Style(small)
					})
					field := func(label string, value *ui.Signal[float64], lo, hi float64) {
						ui.Row(c).Style(dimRow).Children(func() {
							ui.Text(c, label).Style(dimLabel)
							ui.Slider(c, value, lo, hi).Label(label).Style(grow)
							ui.Text(c, func() string { return fmt.Sprintf("%.0f", value.Get()) }).Style(dimValue)
						})
					}
					field("Width", width, 40, 260)
					field("Height", height, 30, 150)
					field("Radius", radius, 0, 48)
				})
			})
			ui.Column(c).Style(layerStage).Children(func() {
				ui.Column(c).Style(func() ui.Style {
					return layer.With(ui.Style{Width: ui.Length(width.Get()), Height: ui.Length(height.Get()), Radius: float32(radius.Get())})
				}).Children(func() {
					ui.Text(c, func() string { return fmt.Sprintf("%.0f × %.0f", width.Get(), height.Get()) })
				})
			})
		})
	})

	demo("tooltip", func(c *ui.Context) {
		tipped := ui.NewSignal("")
		ui.Row(c).Style(row).Children(func() {
			ui.Button(c, "").Label("Share").Tooltip("Share with others").OnClick(func() { tipped.Set("Shared") }).
				Children(func() { ui.Icon(c, dialogsShare) })
			ui.Button(c, "").Label("Bookmark").Tooltip("Add a bookmark").Children(func() { ui.Icon(c, dialogsBookmark) })
			ui.Button(c, "").Label("Settings").Tooltip("Settings").Children(func() { ui.Icon(c, iconGear) })
			ui.Button(c, "").Label("Save").Tooltip("Save the note  " + ui.ShortcutText(ui.Cmd, ui.KeyS)).
				OnClick(func() { tipped.Set("Saved") }).Children(func() { ui.Icon(c, iconSave) })
		})
		status(c, func() string {
			if t := tipped.Get(); t != "" {
				return t
			}
			return "Rest the pointer on a button"
		})
	})

	demo("toast", func(c *ui.Context) {
		notes, uploading := ui.NewSignal(3), ui.NewSignal("")
		ui.Column(c).Style(top).Children(func() {
			ui.Row(c).Style(row).Children(func() {
				ui.Button(c, "Save").OnClick(func() { c.Toast("Saved") })
				ui.Button(c, "Delete a note").Disabled(func() bool { return notes.Get() == 0 }).OnClick(func() {
					notes.Update(func(n int) int { return n - 1 })
					c.ToastAction("Note deleted", "Undo", func() { notes.Update(inc) })
				})
				ui.Show(c, func() bool { return uploading.Get() == "" }, func() {
					ui.Button(c, "Upload").OnClick(func() {
						uploading.Set(c.AddToast(ui.Toast{Title: "Uploading", Description: "report.pdf", Timeout: -1}))
					})
				}, func() {
					ui.PrimaryButton(c, "Finish upload").OnClick(func() {
						c.CloseToast(uploading.Peek())
						uploading.Set("")
						c.Toast("Uploaded report.pdf")
					})
				})
			})
			status(c, func() string { return fmt.Sprintf("%d notes", notes.Get()) })
		})
	})
}
