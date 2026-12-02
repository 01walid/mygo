// Tabs shows the navigation of phones: the system's own bar of tabs at the
// bottom of the screen (UIKit's tab bar, Material's bottom navigation), a
// window of native UI or a web page in each, and a stack of windows pushed
// over a tab's, under the system's navigation bar with its back button.
// The settings tab shows its pages with a router, under a back button of
// its own. On desktops, the tabs' windows are windows.
//
//	go run ./cmd/mygo dev -platform ios examples/tabs
//	go run ./cmd/mygo dev -platform android examples/tabs
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// app is the state the windows show.
type app struct {
	tabs   *mygo.Tabs
	home   *mygo.Window
	liked  *ui.Set[int]
	notify *ui.Signal[bool]
	dark   *ui.Signal[bool]
	wifi   *ui.Signal[bool]
	// router shows the settings tab's pages.
	router *ui.Router
	// fullAbout has the about page take the whole height, when the router
	// can hide the bar of tabs (it cannot yet).
	fullAbout *ui.Signal[bool]
	// themed shows the app in the dark appearance or the system's:
	// mygo.Theme's, but in tests.
	themed func(dark bool)
}

func newApp() *app {
	return &app{liked: ui.NewSet[int](), notify: ui.NewSignal(false), dark: ui.NewSignal(false),
		wifi: ui.NewSignal(false), router: ui.NewRouter("/"), fullAbout: ui.NewSignal(true), themed: themed}
}

func themed(dark bool) {
	if dark {
		mygo.Theme.SetSource(mygo.ThemeDark)
	} else {
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

var fruits = []string{"Apple", "Banana", "Cherry", "Dragon fruit", "Elderberry", "Fig", "Grape", "Honeydew",
	"Kiwi", "Lemon", "Mango", "Nectarine", "Orange", "Papaya", "Quince", "Raspberry", "Strawberry", "Tangerine"}

var (
	fill      = ui.Style{Width: s.Fill, Height: s.Fill}
	list      = ui.Style{Padding: s.Pad(16), Gap: 8}
	muted     = ui.Style{TextColor: s.Palette.TextMuted}
	item      = ui.Style{Direction: s.Horizontal, Padding: s.Pad(14, 16), Gap: 12, Align: s.Center, Background: s.Palette.Surface, Radius: 12, Cursor: s.CursorPointer}
	grow      = ui.Style{Grow: 1}
	heart     = ui.Style{TextColor: s.Palette.Accent}
	chevron   = ui.Style{TextColor: s.Palette.TextMuted, FontSize: 20}
	pageStyle = ui.Style{Width: s.Fill, Height: s.Fill, Padding: s.Pad(24), Gap: 16}
	setting   = ui.Style{Direction: s.Horizontal, Padding: s.Pad(12, 16), Align: s.Center, Background: s.Palette.Surface, Radius: 12}
	back      = ui.Style{AlignSelf: s.Start}
	bar       = ui.Style{Padding: s.Pad(8)}
)

// homeView lists the fruits; choosing one pushes its window.
func (a *app) homeView(c *ui.Context) {
	ui.ScrollView(c).Style(fill).Children(func() {
		ui.Column(c).Style(list).Children(func() {
			ui.Text(c, "Choose a fruit: its page slides in over this one, with a back button.").Style(muted)
			for i, name := range fruits {
				ui.Row(c).Style(item).Label(name).Role(ui.RoleButton).Focusable().OnClick(func() { a.open(i) }).Children(func() {
					ui.Text(c, name).Style(grow)
					ui.Show(c, func() bool { return a.liked.Has(i) }, func() { ui.Text(c, "♥").Style(heart) })
					ui.Text(c, "›").Style(chevron)
				})
			}
		})
	})
}

// detailView is fruit i's page.
func (a *app) detailView(i int, full func()) func(c *ui.Context) {
	return func(c *ui.Context) {
		// The navigation bar shows the window's title.
		ui.Column(c).Style(pageStyle).Children(func() {
			ui.Textf(c, "Fruit number %d of %d.", i+1, len(fruits)).Style(muted)
			ui.PrimaryButton(c, func() string {
				if a.liked.Has(i) {
					return "Unlike"
				}
				return "Like"
			}).OnClick(func() {
				a.liked.Toggle(i)
				a.updateBadge()
			})
			ui.Button(c, "Full screen").OnClick(full)
		})
	}
}

// open pushes the window of fruit i over the home tab's.
func (a *app) open(i int) {
	var detail *mygo.Window
	detail = mygo.NewWindow(mygo.WindowOptions{
		Title:   fruits[i],
		Hidden:  true,
		Content: ui.View(a.detailView(i, func() { a.fullScreen(detail, fruits[i], 1) })),
	})
	a.home.Push(detail)
}

// fullScreen pushes a page of the whole screen over w: the bar of tabs
// hides until it is popped, through the pages pushed over it too.
func (a *app) fullScreen(w *mygo.Window, name string, depth int) {
	var page *mygo.Window
	page = mygo.NewWindow(mygo.WindowOptions{
		Title:              fmt.Sprintf("%s, level %d", name, depth),
		Hidden:             true,
		HideTabsWhenPushed: depth == 1,
		Content: ui.View(func(c *ui.Context) {
			ui.Column(c).Style(pageStyle).Children(func() {
				ui.Text(c, "No bar of tabs here: this page has the whole height.").Style(muted)
				ui.Button(c, "Deeper").OnClick(func() { a.fullScreen(page, name, depth+1) })
			})
		}),
	})
	w.Push(page)
}

// updateBadge counts the fruits liked on the home tab.
func (a *app) updateBadge() {
	if a.tabs == nil {
		return
	}
	badge := ""
	if n := a.liked.PeekLen(); n > 0 {
		badge = fmt.Sprint(n)
	}
	a.tabs.SetBadge(0, badge)
}

// settingsView shows the settings tab's pages with a router, under a back
// button while there is a page to go back to.
func (a *app) settingsView(c *ui.Context) {
	ui.Effect(func() { a.themed(a.dark.Get()) })
	ui.Column(c).Style(fill).Children(func() {
		ui.Show(c, a.router.CanGoBack, func() {
			ui.Row(c).Style(bar).Children(func() {
				ui.Button(c, "‹ Back").Style(back).OnClick(a.router.Back)
			})
		})
		a.router.View(c, func(r *ui.Route) {
			switch {
			case r.Match("/"):
				r.Title("Settings")
				a.settingsList(c)
			case r.Match("/about"):
				r.Title("About")
				a.aboutView(c)
			case r.Match("/about/licenses"):
				r.Title("Licenses")
				ui.Column(c).Style(pageStyle).Children(func() {
					ui.Text(c, "The pages pushed over the about page keep the bar of tabs as it left it.").Style(muted)
				})
			}
		})
	})
}

func (a *app) settingsList(c *ui.Context) {
	setting := func(label string, on *ui.Signal[bool]) {
		ui.Row(c).Style(setting).Children(func() {
			ui.Text(c, label).Style(grow)
			ui.Switch(c, on, "").Label(label)
		})
	}
	ui.ScrollView(c).Style(fill).Children(func() {
		ui.Column(c).Style(list).Children(func() {
			setting("Notifications", a.notify)
			setting("Wi-Fi", a.wifi)
			setting("Dark appearance", a.dark)
			setting("Full-screen about page", a.fullAbout)
			ui.Row(c).Style(item).Label("About").Role(ui.RoleButton).Focusable().
				OnClick(func() { a.router.Push("/about") }).Children(func() {
				ui.Text(c, "About").Style(grow)
				ui.Text(c, "›").Style(chevron)
			})
		})
	})
}

// aboutView would have the whole height when the settings ask for it.
func (a *app) aboutView(c *ui.Context) {
	ui.Column(c).Style(pageStyle).Children(func() {
		ui.Text(c, func() string {
			if a.fullAbout.Get() {
				return "This page asks for the whole height; the router of 1.0 cannot hide the bar of tabs yet."
			}
			return "The bar of tabs shows here: turn on \"Full-screen about page\" in the settings to hide it."
		}).Style(muted)
		ui.Button(c, "Licenses").OnClick(func() { a.router.Push("/about/licenses") })
	})
}

// Greeter is callable from the web tab's page.
type Greeter struct{}

func (Greeter) Greet(name string) string { return "Hello, " + name + ", from Go!" }

const page = `<!doctype html>
<html>
<head>
  <meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
  <style>
    :root { color-scheme: light dark; font-family: system-ui, sans-serif; }
    body { margin: 0; padding: 24px; padding-top: max(24px, env(safe-area-inset-top)); }
    button { font: inherit; padding: 10px 16px; border-radius: 10px; border: 0; background: #0a84ff; color: white; }
  </style>
</head>
<body>
  <h1>A web page</h1>
  <p>This tab shows a page in the system's web view; it calls Go:</p>
  <button onclick="mygo.call('Greeter.Greet', 'tabs').then(t => document.getElementById('out').textContent = t)">Greet</button>
  <p id="out"></p>
</body>
</html>`

func main() {
	a := newApp()
	mygo.Bind(Greeter{})
	mygo.App.WhenReady(func() {
		a.home = mygo.NewWindow(mygo.WindowOptions{Title: "Fruits", Hidden: true, Content: ui.View(a.homeView)})
		web := mygo.NewWindow(mygo.WindowOptions{Title: "Web", Hidden: true})
		web.Page().LoadHTML(page, "")
		settings := mygo.NewWindow(mygo.WindowOptions{Title: "Settings", Hidden: true, Content: ui.View(a.settingsView)})
		var err error
		a.tabs, err = mygo.NewTabs(
			mygo.TabItem{Title: "Fruits", Symbol: "leaf", Icon: homeIcon, Window: a.home},
			mygo.TabItem{Title: "Web", Symbol: "globe", Icon: globeIcon, Window: web},
			mygo.TabItem{Title: "Settings", Symbol: "gearshape", Icon: gearIcon, Window: settings},
		)
		if err != nil {
			log.Fatal(err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
