package main

import (
	"fmt"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func init() {
	demo("button", func(c *ui.Context) {
		saved, editing := ui.NewSignal(0), ui.NewSignal(true)
		ui.Row(c).Style(row).Children(func() {
			ui.Button(c, "Cancel").Disabled(func() bool { return !editing.Get() }).OnClick(func() { editing.Set(false) })
			ui.PrimaryButton(c, "").Label("Save").OnClick(func() {
				saved.Update(inc)
				editing.Set(true)
			}).Children(func() {
				ui.Icon(c, iconSave)
				ui.Text(c, "Save").Style(noWrap)
			})
			ui.Button(c, "").Label("Delete").Tooltip("Delete").OnClick(func() { saved.Set(0) }).
				Children(func() { ui.Icon(c, iconTrash) })
		})
		status(c, func() string {
			if !editing.Get() {
				return "Canceled: Save again to edit"
			}
			return fmt.Sprintf("Saved %d times", saved.Get())
		})
	})
}

// Icons of the demos of actions.
var (
	actionsIconDots = icon(`<circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/>`)
	actionsIconLock = icon(`<rect x="4" y="11" width="16" height="10" rx="2"/><path d="M8 11V7a4 4 0 0 1 8 0v4"/>`)
	actionsIconPin  = icon(`<path d="M12 17v5M9 10.8V4h6v6.8l2 3.2H7z"/>`)
)

func init() {
	demo("link", func(c *ui.Context) {
		details := ui.NewSignal(false)
		ui.Link(c, "Privacy policy", "https://example.com/privacy")
		ui.RichText(c, ui.Spans{
			{Text: "Read "},
			{Text: "the guide", Link: "https://github.com/egoist/mygo/tree/main/docs/ui"},
			{Text: " to get started."},
		})
		ui.Link(c, func() string {
			if details.Get() {
				return "Hide details"
			}
			return "Show details"
		}, "").OnClick(func() { details.Set(!details.Peek()) })
		status(c, func() string {
			if details.Get() {
				return "A link with no URL is a text that is clicked"
			}
			return "Links with URLs open a tab"
		})
	})
}

func init() {
	demo("menu-button", func(c *ui.Context) {
		sort, last := ui.NewSignal("Name"), ui.NewSignal("")
		ui.Row(c).Style(row).Children(func() {
			ui.MenuButton(c, "Sort by", func(m *ui.Menu) {
				for _, by := range []string{"Name", "Date", "Size"} {
					m.Item(by).Checked(sort.Peek() == by).OnClick(func() { sort.Set(by); last.Set("") })
				}
			})
			ui.Button(c, "").Label("More").Tooltip("More").Children(func() { ui.Icon(c, actionsIconDots) }).Menu(func(m *ui.Menu) {
				m.Item("Duplicate").OnClick(func() { last.Set("Duplicate") })
				m.Item("Delete").OnClick(func() { last.Set("Delete") })
			})
		})
		status(c, func() string {
			if l := last.Get(); l != "" {
				return "Chose " + l
			}
			return "Sorted by " + sort.Get()
		})
	})
}

func init() {
	notYet("split-button", "SplitButton and PrimarySplitButton")
}

// actionsNote is a note of the context menu's demo.
type actionsNote struct {
	name, folder   string
	pinned, locked bool
}

func actionsNotes() []actionsNote {
	return []actionsNote{
		{name: "Groceries", folder: "Personal", pinned: true},
		{name: "Meeting notes", folder: "Work"},
		{name: "Passwords", folder: "Personal", locked: true},
	}
}

var (
	notesBox = ui.Style{Width: 320, BorderWidth: 1, BorderColor: s.Palette.Border, Radius: 8, Padding: s.Pad(4)}
	noteRow  = ui.Style{Direction: s.Horizontal, Height: 32, Padding: s.Pad(0, 10), Gap: 8, Radius: 6, Align: s.Center,
		Hover: &ui.Style{Background: s.Palette.SurfaceHover}}
	noteName   = ui.Style{Grow: 1, NoWrap: true}
	noteFolder = ui.Style{NoWrap: true, FontSize: 12, TextColor: s.Palette.TextMuted}
)

func init() {
	folders := []string{"Personal", "Work", "Archive"}
	demo("context-menu", func(c *ui.Context) {
		// A note changed is another item under its name: its row shows it
		// anew.
		notes := ui.NewSignalFunc(actionsNotes(), nil)
		last := ui.NewSignal("Right-click a note for its menu")
		change := func(name string, fn func(n *actionsNote)) {
			ns := slices.Clone(notes.Peek())
			if i := slices.IndexFunc(ns, func(n actionsNote) bool { return n.name == name }); i >= 0 {
				fn(&ns[i])
			}
			notes.Set(ns)
		}
		ui.Show(c, func() bool { return len(notes.Get()) == 0 }, func() {
			ui.Button(c, "Restore the notes").OnClick(func() {
				notes.Set(actionsNotes())
				last.Set("Restored the notes")
			})
		}, func() {
			ui.Column(c).Style(notesBox).Children(func() {
				ui.For(c, notes, func(n actionsNote) string { return n.name }, func(c *ui.Context, note actionsNote) {
					ui.Row(c).Style(noteRow).Label(note.name).ContextMenu(func(m *ui.Menu) {
						m.Item("Rename").Shortcut(0, ui.KeyF2).OnClick(func() { last.Set("Chose Rename for " + note.name) })
						m.Item("Pinned").Checked(note.pinned).OnClick(func() {
							change(note.name, func(n *actionsNote) { n.pinned = !n.pinned })
							if note.pinned {
								last.Set("Unpinned " + note.name)
							} else {
								last.Set("Pinned " + note.name)
							}
						})
						m.Submenu("Move to", func(m *ui.Menu) {
							for _, f := range folders {
								m.Item(f).Checked(f == note.folder).OnClick(func() {
									change(note.name, func(n *actionsNote) { n.folder = f })
									last.Set("Moved " + note.name + " to " + f)
								})
							}
						})
						m.Separator()
						m.Item("Delete").Disabled(note.locked).OnClick(func() {
							notes.Set(slices.DeleteFunc(slices.Clone(notes.Peek()), func(n actionsNote) bool { return n.name == note.name }))
							last.Set("Deleted " + note.name)
						})
					}).Children(func() {
						ui.Icon(c, iconFile)
						ui.Text(c, note.name).Style(noteName)
						if note.locked {
							ui.Icon(c, actionsIconLock).Style(muted)
						}
						if note.pinned {
							ui.Icon(c, actionsIconPin).Style(ui.Style{TextColor: s.Palette.Accent})
						}
						ui.Text(c, note.folder).Style(noteFolder)
					})
				})
			})
		})
		status(c, last)
	})
}

func init() {
	notYet("toggle", "Toggle and ToggleGroup")
}

var (
	files     = []string{"Notes", "Photos", "Music", "Drafts"}
	listBox   = ui.Style{Width: 260, Height: 116, Gap: 2}
	listItem  = ui.Style{Direction: s.Horizontal, Height: 26, Padding: s.Pad(0, 8), Gap: 8, Radius: 6, Align: s.Center, Background: s.Palette.Surface}
	gridBox   = ui.Style{Direction: s.Horizontal, Width: 260, Height: 116, Gap: 8, Align: s.Start}
	gridItem  = ui.Style{Width: 59, Height: 72, Align: s.Center, Justify: s.Center, Gap: 6, Radius: 8, Background: s.Palette.Surface}
	gridLabel = ui.Style{NoWrap: true, FontSize: 12}
)

func init() {
	demo("segmented", func(c *ui.Context) {
		view := ui.NewSignal(0)
		ui.Segmented(c, view, "List", "Grid").Label("View")
		ui.TabPanels(c, view, func() {
			ui.Column(c).Style(listBox).Children(func() {
				for _, name := range files {
					ui.Row(c).Style(listItem).Children(func() {
						ui.Icon(c, iconFolder)
						ui.Text(c, name).Style(noWrap)
					})
				}
			})
		}, func() {
			ui.Row(c).Style(gridBox).Children(func() {
				for _, name := range files {
					ui.Column(c).Style(gridItem).Children(func() {
						ui.Icon(c, iconFolder)
						ui.Text(c, name).Style(gridLabel)
					})
				}
			})
		})
	})
}

var (
	toolbarBox = ui.Style{Width: 460, BorderWidth: 1, BorderColor: s.Palette.Border, Radius: 8, Overflow: s.Clip}
	chapter    = ui.Style{Padding: s.Pad(12, 16), Gap: 8}
	toggled    = ui.Style{Checked: &ui.Style{Background: s.Palette.Accent.Alpha(0.18)}}
)

func init() {
	demo("toolbar", func(c *ui.Context) {
		router := ui.NewRouter("/1")
		bold, italic, shared := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(0)
		ui.Column(c).Style(toolbarBox).Children(func() {
			ui.Toolbar(c, func() {
				ui.BackButton(c, router)
				ui.ForwardButton(c, router)
				ui.Button(c, "Bold").Style(toggled).Checked(bold).OnClick(func() { bold.Set(!bold.Peek()) })
				ui.Button(c, "Italic").Style(toggled).Checked(italic).OnClick(func() { italic.Set(!italic.Peek()) })
				ui.Spacer(c)
				ui.Button(c, "Share").OnClick(func() { shared.Update(inc) })
			}).Label("Format")
			ui.Divider(c)
			router.View(c, func(r *ui.Route) {
				if !r.Match("/{n}") {
					return
				}
				n, _ := strconv.Atoi(r.Param("n"))
				ui.Column(c).Style(chapter).Children(func() {
					ui.Textf(c, "Chapter %d: the fox jumps over the lazy dog.", n).Style(func() ui.Style {
						st := ui.Style{}
						if bold.Get() {
							st.FontWeight = s.Bold
						}
						st.Italic = italic.Get()
						return st
					})
					ui.Link(c, "Next chapter", strconv.Itoa(n+1))
				})
			}).Style(ui.Style{Height: 72})
		})
		status(c, func() string {
			if n := shared.Get(); n > 0 {
				return fmt.Sprintf("Shared %d times", n)
			}
			return "Next chapter, then Back"
		})
	})
}
