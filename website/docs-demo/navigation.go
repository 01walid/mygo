package main

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Icons of the navigation demos.
var (
	navInbox = icon(`<path d="M22 12h-6l-2 3h-4l-2-3H2"/><path d="M5.5 5.1 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.5-6.9A2 2 0 0 0 16.8 4H7.2a2 2 0 0 0-1.7 1.1z"/>`)
	navSent  = icon(`<path d="m22 2-7 20-4-9-9-4z"/><path d="M22 2 11 13"/>`)
	navDraft = icon(`<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"/>`)
	navTag   = icon(`<path d="M12.6 2.6A2 2 0 0 0 11.2 2H4a2 2 0 0 0-2 2v7.2a2 2 0 0 0 .6 1.4l8.7 8.7a2.4 2.4 0 0 0 3.4 0l6.6-6.6a2.4 2.4 0 0 0 0-3.4z"/><circle cx="7.5" cy="7.5" r=".5"/>`)
)

var (
	// navFrame is a bordered box taking the preview's width, which holds
	// a demo's window-like part: a sidebar and its page, a router's pages.
	navFrame   = ui.Style{AlignSelf: s.Stretch, BorderWidth: 1, BorderColor: s.Palette.Border, Radius: 10, Overflow: s.Clip}
	tabsBox    = ui.Style{AlignSelf: s.Stretch, Gap: 12}
	tabPanel   = ui.Style{Gap: 10, Padding: s.Pad(0, 4), Height: 64}
	mailPage   = ui.Style{Grow: 1, Padding: s.Pad(16), Gap: 8, Align: s.Start, Background: s.Palette.Background}
	pageTitle  = ui.Style{FontSize: 16, FontWeight: s.Bold}
	folderRow  = ui.Style{Direction: s.Horizontal, Gap: 8, Justify: s.Center}
	routerPage = ui.Style{Grow: 1, Padding: s.Pad(16), Gap: 10, Background: s.Palette.Background}
	navBar     = ui.Style{Padding: s.Pad(6, 8)}
)

func init() {
	demo("tabs", func(c *ui.Context) {
		tab := ui.NewSignal(0)
		notify, sounds := ui.NewSignal(true), ui.NewSignal(false)
		dark, compact := ui.NewSignal(false), ui.NewSignal(true)
		logging := ui.NewSignal(false)
		ui.Column(c).Style(tabsBox).Children(func() {
			ui.Tabs(c, tab, "General", "Appearance", "Advanced")
			ui.Column(c).Style(tabPanel).Children(func() {
				ui.TabPanels(c, tab, func() {
					ui.Checkbox(c, notify, "Show notifications")
					ui.Checkbox(c, sounds, "Play sounds")
				}, func() {
					ui.Checkbox(c, dark, "Dark sidebar")
					ui.Checkbox(c, compact, "Compact rows")
				}, func() {
					ui.Checkbox(c, logging, "Write a debug log")
					status(c, "Changes apply after a restart")
				})
			})
		})
	})

	names := map[string]string{"inbox": "Inbox", "drafts": "Drafts", "sent": "Sent", "work": "Work", "family": "Family"}
	demo("sidebar", func(c *ui.Context) {
		mailbox, mailboxesShown, unread := ui.NewSignal("inbox"), ui.NewSignal(true), ui.NewSignal(3)
		ui.Row(c).Style(navFrame.With(ui.Style{Direction: s.Horizontal, Height: 240, Align: s.Stretch})).Children(func() {
			ui.Sidebar(c, mailbox, func() {
				ui.SidebarSection(c, "Mailboxes", mailboxesShown, func() {
					ui.SidebarItem(c, "inbox", navInbox, "Inbox").Children(func() {
						ui.Show(c, func() bool { return unread.Get() > 0 }, func() {
							ui.Badge(c, func() string { return fmt.Sprint(unread.Get()) })
						})
					})
					ui.SidebarItem(c, "drafts", navDraft, "Drafts")
					ui.SidebarItem(c, "sent", navSent, "Sent")
				})
				ui.SidebarSection(c, "Tags", nil, func() {
					ui.SidebarItem(c, "work", navTag, "Work")
					ui.SidebarItem(c, "family", navTag, "Family")
				})
			}).Label("Mailboxes").Style(ui.Style{Width: 200})
			ui.Column(c).Style(mailPage).Children(func() {
				ui.Text(c, func() string { return names[mailbox.Get()] }).Style(pageTitle)
				ui.Dynamic(c, func() {
					switch {
					case mailbox.Get() != "inbox":
						status(c, "No messages")
					case unread.Get() > 0:
						status(c, fmt.Sprintf("%d unread messages", unread.Get()))
						ui.Button(c, "Mark all as read").OnClick(func() { unread.Set(0) })
					default:
						status(c, "No unread messages")
					}
				})
			})
		})
	})

	folders := map[string][]string{
		"Macintosh HD": {"Applications", "Library", "Users"},
		"Users":        {"ada", "Shared"},
		"ada":          {"Desktop", "Documents", "Downloads"},
		"Documents":    {"Notes", "Projects"},
		"Projects":     {"MyGo", "Website"},
	}
	demo("breadcrumbs", func(c *ui.Context) {
		path := ui.NewSignalFunc([]string{"Macintosh HD", "Users", "ada", "Documents"}, slices.Equal)
		ui.Breadcrumbs(c, path, func(i int) { path.Set(slices.Clone(path.Peek()[:i+1])) }).Label("Path")
		ui.Row(c).Style(folderRow).Children(func() {
			ui.Dynamic(c, func() {
				p := path.Get()
				subfolders := folders[p[len(p)-1]]
				for _, name := range subfolders {
					ui.Button(c, "").Label(name).OnClick(func() {
						path.Set(append(slices.Clone(path.Peek()), name))
					}).Children(func() {
						ui.Icon(c, iconFolder)
						ui.Text(c, name).Style(noWrap)
					})
				}
				if len(subfolders) == 0 {
					status(c, "No folders")
				}
			})
		})
		status(c, func() string { return "/" + strings.Join(path.Get()[1:], "/") })
	})

	demo("history-buttons", func(c *ui.Context) {
		router := ui.NewRouter("/")
		ui.Column(c).Style(navFrame.With(ui.Style{Height: 200})).Children(func() {
			ui.Toolbar(c, func() {
				ui.BackButton(c, router)
				ui.ForwardButton(c, router)
				ui.Text(c, router.Title).Style(bold)
			}).Style(navBar)
			ui.Divider(c)
			router.View(c, func(r *ui.Route) {
				ui.Column(c).Style(routerPage).Children(func() {
					switch {
					case r.Match("/"):
						r.Title("Home")
						status(c, "Open a page, then go back and forward")
						ui.Link(c, "Notes", "/notes")
						ui.Link(c, "Files", "/files")
					case r.Match("/notes"):
						r.Title("Notes")
						ui.Link(c, "Groceries", "/notes/groceries")
						ui.Link(c, "Ideas", "/notes/ideas")
					case r.Match("/notes/{id}"):
						r.Title("Note")
						ui.Text(c, "The note “"+r.Param("id")+"”")
					case r.Match("/files"):
						r.Title("Files")
						ui.Link(c, "Report.pdf", "/files/report")
					default:
						r.Title("File")
						ui.Text(c, "A file")
					}
				})
			})
		})
	})
}
