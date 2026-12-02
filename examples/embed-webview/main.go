// Embed-webview shows web pages in a window of native UI: a sidebar of
// tabs, each a web view, under a toolbar whose menu, select, tooltip and
// dialog show over the page, as the badge over its corner does. The notes
// page calls Go and hears from it through the bridge.
//
//	go run ./examples/embed-webview
package main

import (
	"context"
	"embed"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// frontend is the notes page, which the app serves: a page loaded from a
// URL reloads, unlike one loaded with LoadHTML.
//
//go:embed notes.html
var frontend embed.FS

// Notes is bound for the pages: Like counts a like and tells every page.
type Notes struct{ app *app }

// Liked tells pages how many likes there are.
var Liked = mygo.NewEvent[int]("liked")

// Like runs on the main thread, as bound methods do.
func (n *Notes) Like(ctx context.Context) int {
	likes := n.app.likes.Peek() + 1
	n.app.likes.Set(likes) // the native badge shows them too
	Liked.Broadcast(likes)
	return likes
}

type tab struct {
	id, title string
	view      *mygo.WebView
}

type app struct {
	win *mygo.Window
	// tabs are made once the window is, tab is the one shown.
	tabs   *ui.Signal[[]*tab]
	tab    *ui.Signal[string]
	dialog *ui.Signal[bool]
	zoom   *ui.Signal[string]
	likes  *ui.Signal[int]
	// navigated changes as a page navigates, which changes what Back and
	// Forward can do.
	navigated *ui.Signal[int]
}

var (
	fill    = ui.Style{Width: s.Fill, Height: s.Fill, Align: s.Stretch}
	sidebar = ui.Style{Width: s.Px(180), Padding: s.Pad(12, 8), Gap: 4, Background: s.Palette.Surface}
	tabItem = ui.Style{Padding: s.Pad(6, 10), Radius: 6, Hover: &ui.Style{Background: s.Palette.Border}}
	tabOn   = tabItem.With(ui.Style{Background: s.Palette.Accent, TextColor: s.Palette.AccentText})
	toolbar = ui.Style{Padding: s.Pad(8, 12), Gap: 8}
	pane    = ui.Style{Grow: 1, Padding: s.Pad(0, 12, 12, 12)}
	page    = ui.Style{Grow: 1, Radius: 12, BorderWidth: 1, BorderColor: s.Palette.Border}
	badge   = ui.Style{Position: s.Absolute, Top: 12, Right: 24, Padding: s.Pad(4, 10), Radius: 12, Background: s.Palette.Accent,
		Shadow: s.Shadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 60)}}
	badgeText = ui.Style{TextColor: s.Palette.AccentText, FontSize: 12, FontWeight: s.Bold}
	muted     = ui.Style{TextColor: s.Palette.TextMuted}
)

// shown returns the tab shown.
func (a *app) shown() *tab {
	tabs := a.tabs.Get()
	if len(tabs) == 0 {
		return nil
	}
	id := a.tab.Get()
	for _, t := range tabs {
		if t.id == id {
			return t
		}
	}
	return tabs[0]
}

// can reports what the page of the tab shown can do now.
func (a *app) can(fn func(p *mygo.Page) bool) func() bool {
	return func() bool {
		a.navigated.Get()
		t := a.shown()
		return t != nil && fn(t.view.Page())
	}
}

// do does fn to the page of the tab shown.
func (a *app) do(fn func(p *mygo.Page)) func() {
	return func() {
		if t := ui.Untrack(a.shown); t != nil {
			fn(t.view.Page())
		}
	}
}

func (a *app) view(c *ui.Context) {
	ui.Effect(func() {
		zoom := map[string]float64{"75%": 0.75, "100%": 1, "125%": 1.25, "150%": 1.5}[a.zoom.Get()]
		for _, t := range a.tabs.Get() {
			t.view.Page().SetZoomFactor(zoom)
		}
	})
	ui.Row(c).Style(fill).Children(func() {
		ui.Column(c).Style(sidebar).Children(func() {
			ui.For(c, a.tabs, func(t *tab) string { return t.id }, func(c *ui.Context, t *tab) {
				ui.Box(c).Focusable().Role(ui.RoleButton).
					Style(func() ui.Style {
						if a.tab.Get() == t.id {
							return tabOn
						}
						return tabItem
					}).
					OnClick(func() { a.tab.Set(t.id) }).
					Children(func() { ui.Text(c, t.title) })
			})
		})
		ui.Column(c).Style(ui.Style{Grow: 1, MinWidth: s.Px(0)}).Children(func() {
			ui.Row(c).Style(toolbar).Children(func() {
				ui.Button(c, "‹").Label("Back").Disabled(func() bool { return !a.can((*mygo.Page).CanGoBack)() }).
					OnClick(a.do((*mygo.Page).GoBack))
				ui.Button(c, "›").Label("Forward").Disabled(func() bool { return !a.can((*mygo.Page).CanGoForward)() }).
					OnClick(a.do((*mygo.Page).GoForward))
				ui.Button(c, "Reload").OnClick(a.do((*mygo.Page).Reload))
				// The menu shows over the page.
				ui.PopoverMenuButton(c, "Menu", func(m *ui.Menu) {
					m.Item("Like the note").OnClick(func() { (&Notes{a}).Like(context.Background()) })
					m.Item("Open the dialog").OnClick(func() { a.dialog.Set(true) })
					m.Item("Show a toast").OnClick(func() { c.Toast("Toasts show over the page too") })
				})
				ui.Select(c, a.zoom, []string{"75%", "100%", "125%", "150%"}).Style(ui.Style{Width: s.Px(100)})
				ui.Button(c, "?").Label("Help").Tooltip("Web views show under what MyGo paints after them.")
				ui.Spacer(c)
				ui.Textf(c, "%d likes", a.likes).Style(muted)
			})
			// The pages of the tabs, rounded, the one shown with a badge over
			// its corner; the others hide and keep their pages.
			ui.Column(c).Style(pane).Children(func() {
				ui.For(c, a.tabs, func(t *tab) string { return t.id }, func(c *ui.Context, t *tab) {
					ui.WebView(c, t.view).Style(page).Hidden(func() bool { return a.shown() != t })
				})
				ui.Row(c).Style(badge).Children(func() {
					ui.Textf(c, "♥ %d", a.likes).Style(badgeText)
				})
			})
		})
	})
	ui.Dialog(c, a.dialog, func(ui.Element) {
		ui.Text(c, "A dialog over the page").Style(ui.Style{FontSize: 18, FontWeight: s.Bold})
		ui.Text(c, "Its backdrop takes the pointer: the page under it does not.").Style(muted)
		ui.Row(c).Style(ui.Style{Gap: 8, Justify: s.End}).Children(func() {
			ui.PrimaryButton(c, "Done").OnClick(func() { a.dialog.Set(false) })
		})
	})
}

func main() {
	a := &app{
		tabs:      ui.NewSignalFunc[[]*tab](nil, nil),
		tab:       ui.NewSignal("notes"),
		dialog:    ui.NewSignal(false),
		zoom:      ui.NewSignal("100%"),
		likes:     ui.NewSignal(0),
		navigated: ui.NewSignal(0),
	}
	mygo.SetFrontend(frontend)
	mygo.Bind(&Notes{a})
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:    "Web views",
			Width:    1000,
			Height:   680,
			MinWidth: 560,
			Content:  ui.View(a.view),
		})
		notes, err := a.win.NewWebView(mygo.WebViewOptions{URL: "/notes.html"})
		if err != nil {
			log.Fatal(err)
		}
		web, err := a.win.NewWebView(mygo.WebViewOptions{URL: "https://example.com"})
		if err != nil {
			log.Fatal(err)
		}
		tabs := []*tab{{"notes", "Notes", notes}, {"web", "example.com", web}}
		for _, t := range tabs {
			t.view.Page().OnDidNavigate(func(string) { a.navigated.Update(func(n int) int { return n + 1 }) })
		}
		a.tabs.Set(tabs)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
