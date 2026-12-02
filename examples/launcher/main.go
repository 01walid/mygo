// Launcher is an app launcher in the manner of Spotlight and Raycast, in
// native UI: Alt+Shift+Space shows a panel over every app, full-screen ones
// included, without taking the active app away; type to find an installed
// app, Up and Down to choose, Enter to open it, Escape to clear or close.
// It lives in the menu bar (the notification area on Windows), without a
// Dock icon or a taskbar button.
//
//	go run ./examples/launcher
package main

import (
	"bytes"
	"cmp"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shortcuts are tried in turn: the first one free is the app's. Not
// Alt+Space, which Raycast, PowerToys Run and others take: macOS gives a
// shortcut to every app that registers it, so both would open.
var shortcuts = []string{"Alt+Shift+Space", "CmdOrCtrl+Alt+Shift+Space"}

const (
	width, height = 680, 420
	iconSize      = 28 // DIPs
)

var searchIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

// launcher holds what the panel shows, in signals. It is read and changed
// on the main thread, by the view and the callbacks of the app, the tray
// and the shortcut; the apps come from a goroutine through Window.Update.
type launcher struct {
	panel    *mygo.Window
	tray     *mygo.Tray
	shortcut string

	apps    *ui.Signal[[]mygo.InstalledApp]
	query   *ui.Signal[string]
	loading *ui.Signal[bool]
	// results are the apps matching the query, best first, and chosen
	// the path of the one Enter opens.
	results *ui.Memo[[]mygo.InstalledApp]
	chosen  *ui.Signal[string]
	list    *ui.ListElement[mygo.InstalledApp, string]
	input   ui.Element
	icons   map[string]*ui.Bitmap // by app path; nil where the app has none
	// quitting is set while the app quits, when the panel closes rather
	// than hides.
	quitting bool
	// launch opens an app, and hide hides the panel: the system's and the
	// window's, but in tests.
	launch func(mygo.InstalledApp) error
	hide   func()
	// icon draws an app's icon, nil for none.
	iconOf func(app mygo.InstalledApp) *ui.Bitmap
}

func newLauncher() *launcher {
	l := &launcher{
		apps:    ui.NewSignalFunc[[]mygo.InstalledApp](nil, nil),
		query:   ui.NewSignal(""),
		loading: ui.NewSignal(false),
		chosen:  ui.NewSignal(""),
		icons:   map[string]*ui.Bitmap{},
		launch:  mygo.Shell.LaunchApp,
	}
	l.hide = func() { l.panel.Hide() }
	l.iconOf = l.icon
	return l
}

var (
	page    = ui.Style{Width: s.Fill, Height: s.Fill}
	search  = ui.Style{Direction: s.Horizontal, Padding: s.Pad(16, 18), Gap: 12, Align: s.Center}
	glass   = ui.Style{FontSize: 20, TextColor: s.Palette.TextMuted}
	input   = ui.Style{Grow: 1, FontSize: 22, Background: s.Transparent, BorderColor: s.Transparent, Focused: &ui.Style{BorderColor: s.Transparent}}
	results = ui.Style{Grow: 1, Height: s.Px(0)}
	list    = ui.Style{Padding: s.Pad(6), Background: s.Transparent}
	empty   = ui.Style{Position: s.Absolute, Top: 6, Left: 6, Padding: s.Pad(16), TextColor: s.Palette.TextMuted}
	footer  = ui.Style{Direction: s.Horizontal, Padding: s.Pad(8, 16), Gap: 16}
	hint    = ui.Style{FontSize: 11, TextColor: s.Palette.TextMuted}
	row     = ui.Style{Direction: s.Horizontal, Padding: s.Pad(6, 10), Gap: 12, Align: s.Center, Radius: 8, Width: s.Fill}
	// The chosen row shows the accent whether the list or the search field
	// has the focus: the field takes the keys.
	rowChosen = row.With(ui.Style{Background: s.Palette.Accent.Alpha(0.85), TextColor: s.Palette.AccentText})
	icon      = ui.Style{Width: iconSize, Height: iconSize, NoShrink: true}
	names     = ui.Style{Grow: 1, Gap: 1}
	name      = ui.Style{NoWrap: true, MaxLines: 1}
	place     = ui.Style{FontSize: 11, NoWrap: true, MaxLines: 1, Opacity: s.Frac(0.75)}
	rowStyle  = ui.Style{Padding: s.Pad(0), Background: s.Transparent}
)

func (l *launcher) view(c *ui.Context) {
	l.results = ui.NewMemoFunc(func() []mygo.InstalledApp { return filter(l.apps.Get(), l.query.Get()) }, slices.Equal)
	// The first result is chosen as the results change.
	ui.Effect(func() {
		if r := l.results.Get(); len(r) > 0 {
			l.chosen.Set(r[0].Path)
		} else {
			l.chosen.Set("")
		}
	})
	vibrant := c.Vibrancy()
	c.Root().Style(func() ui.Style {
		if vibrant.Get() {
			return ui.Style{Background: s.Transparent} // the material shows through
		}
		return ui.Style{}
	})
	// An Escape left to the panel clears the query, or hides the panel.
	ui.Shortcut(c, 0, ui.KeyEscape, func() {
		if l.query.Peek() != "" {
			l.query.Set("")
		} else {
			l.hide()
		}
	})
	ui.Shortcut(c, 0, ui.KeyDown, func() { l.move(1) })
	ui.Shortcut(c, 0, ui.KeyUp, func() { l.move(-1) })
	ui.Shortcut(c, 0, ui.KeyEnter, l.open)
	ui.Shortcut(c, ui.Cmd, ui.KeyQ, mygo.App.Quit)

	ui.Column(c).Style(page).Children(func() {
		ui.Row(c).Style(search).Children(func() {
			ui.Icon(c, searchIcon).Style(glass)
			// The input takes Enter while it has the focus, before the
			// shortcut above.
			l.input = ui.TextInput(c, l.query).Placeholder("Search apps").OnSubmit(l.open).
				Label("Search apps").Style(input)
		})
		ui.Divider(c)
		ui.Box(c).Style(results).Children(func() {
			l.list = ui.List(c, l.results, func(a mygo.InstalledApp) string { return a.Path }, l.row).
				Select(l.chosen).RowLabel(func(a mygo.InstalledApp) string { return a.Name }).
				RowStyle(rowStyle).OnActivate(func(mygo.InstalledApp) { l.open() }).Style(list)
			ui.Show(c, func() bool { return len(l.results.Get()) == 0 }, func() {
				ui.Text(c, func() string {
					if l.loading.Get() {
						return "Finding apps…"
					}
					return "No apps found"
				}).Style(empty)
			})
		})
		ui.Divider(c)
		ui.Row(c).Style(footer).Children(func() {
			ui.Text(c, keys(l.shortcut)+" to show or hide").Style(hint.With(ui.Style{Grow: 1}))
			ui.Text(c, "↑↓ Choose   ↵ Open   esc Close").Style(hint)
		})
	})
}

// row shows an app with its icon, its name, and where it is.
func (l *launcher) row(c *ui.Context, app mygo.InstalledApp, r ui.ListRow) {
	ui.Row(c).Style(func() ui.Style {
		if r.Selected() {
			return rowChosen
		}
		return row
	}).Children(func() {
		if bitmap := l.iconOf(app); bitmap != nil {
			ui.Image(c, bitmap).Style(icon)
		} else {
			ui.Avatar(c, app.Name, nil).Style(icon) // its initial
		}
		ui.Column(c).Style(names).Children(func() {
			ui.Text(c, app.Name).Style(name)
			ui.Text(c, where(app)).Style(place)
		})
	})
}

// where says where an app is, shortly: its folder or its ID.
func where(app mygo.InstalledApp) string {
	switch runtime.GOOS {
	case "darwin":
		dir := filepath.Dir(app.Path)
		if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(dir, home) {
			return "~" + dir[len(home):]
		}
		for _, system := range []string{"/System/Applications", "/System/Library/CoreServices/Applications", "/System/Library/CoreServices"} {
			if rest, ok := strings.CutPrefix(dir, system); ok {
				return "System" + rest
			}
		}
		return strings.TrimPrefix(dir, "/")
	case "windows":
		// A desktop app's program, or a packaged app's ID.
		if i := strings.LastIndex(app.ID, `\`); i >= 0 {
			return app.ID[i+1:]
		}
		return "App"
	}
	return strings.TrimSuffix(app.ID, ".desktop")
}

// keys spells a shortcut as the platform does: ⌥Space on macOS.
func keys(shortcut string) string {
	if runtime.GOOS != "darwin" {
		return shortcut
	}
	return strings.NewReplacer("CmdOrCtrl+", "⌘", "Cmd+", "⌘", "Ctrl+", "⌃", "Alt+", "⌥", "Shift+", "⇧").Replace(shortcut)
}

// icon returns an app's icon, drawn for the sharpest display the first time
// it shows (a few milliseconds), and kept.
func (l *launcher) icon(app mygo.InstalledApp) *ui.Bitmap {
	if b, ok := l.icons[app.Path]; ok {
		return b
	}
	scale := 1.0
	for _, d := range mygo.Screen.Displays() {
		scale = max(scale, d.ScaleFactor)
	}
	var bitmap *ui.Bitmap
	if data, err := mygo.Shell.FileIcon(app.Path, int(iconSize*scale)); err == nil {
		bitmap, _ = ui.DecodeBitmap(data)
	}
	l.icons[app.Path] = bitmap
	return bitmap
}

// filter ranks the apps matching the query: names starting with it first,
// then those with a word starting with it, those containing it, and those
// with its letters in order, as "vsc" finds Visual Studio Code.
func filter(apps []mygo.InstalledApp, query string) []mygo.InstalledApp {
	q := strings.ToLower(strings.TrimSpace(query))
	type ranked struct {
		app  mygo.InstalledApp
		rank int
	}
	var found []ranked
	for _, app := range apps {
		if r := rank(strings.ToLower(app.Name), q); r >= 0 {
			found = append(found, ranked{app, r})
		}
	}
	slices.SortStableFunc(found, func(a, b ranked) int { return cmp.Compare(a.rank, b.rank) })
	var results []mygo.InstalledApp
	for _, f := range found {
		results = append(results, f.app)
	}
	return results
}

func rank(name, q string) int {
	switch {
	case q == "" || strings.HasPrefix(name, q):
		return 0
	case strings.Contains(name, " "+q) || strings.Contains(name, "-"+q):
		return 1
	case strings.Contains(name, q):
		return 2
	}
	rest := name
	for _, r := range q {
		i := strings.IndexRune(rest, r)
		if i < 0 {
			return -1
		}
		rest = rest[i+len(string(r)):]
	}
	return 3
}

// move chooses the result by from the chosen one.
func (l *launcher) move(by int) {
	results := l.results.Peek()
	if len(results) == 0 {
		return
	}
	i := slices.IndexFunc(results, func(a mygo.InstalledApp) bool { return a.Path == l.chosen.Peek() })
	i = max(0, min(i+by, len(results)-1))
	l.chosen.Set(results[i].Path)
	l.list.ScrollTo(i, 0)
}

// open launches the chosen app and hides the panel, which gives the
// keyboard back to the app the user was in, before the launched app takes
// it.
func (l *launcher) open() {
	results := l.results.Peek()
	i := slices.IndexFunc(results, func(a mygo.InstalledApp) bool { return a.Path == l.chosen.Peek() })
	if i < 0 {
		return
	}
	app := results[i]
	l.hide()
	if err := l.launch(app); err != nil {
		log.Printf("launching %s: %v", app.Name, err)
	}
}

// load lists the installed apps on a goroutine, as at each show, where
// apps may have come or gone since.
func (l *launcher) load() {
	l.loading.Set(true)
	go func() {
		apps, err := mygo.Shell.InstalledApps()
		if err != nil {
			log.Print(err)
		}
		l.panel.Update(func() {
			l.apps.Set(apps)
			l.loading.Set(false)
		})
	}()
}

// show shows the panel on the display with the pointer, a third of the way
// down, with an empty query.
func (l *launcher) show() {
	d := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	w, h := l.panel.Size()
	l.panel.SetPosition(d.WorkArea.X+(d.WorkArea.Width-w)/2, d.WorkArea.Y+(d.WorkArea.Height-h)/3)
	l.query.Set("")
	l.load()
	l.input.Focus()
	l.panel.Show()
}

func (l *launcher) toggle() {
	if l.panel.IsVisible() {
		l.panel.Hide()
	} else {
		l.show()
	}
}

func (l *launcher) ready() {
	l.panel = mygo.NewWindow(mygo.WindowOptions{
		Title:         "Launcher",
		Panel:         true,
		Hidden:        true,
		Frameless:     true,
		Transparent:   true,
		Vibrancy:      mygo.VibrancyGlass,
		CornerRadius:  16,
		Width:         width,
		Height:        height,
		DisableResize: true,
		Content:       ui.View(l.view),
	})
	// Hide rather than close, on Escape, Cmd-W or Alt-F4, and when the user
	// goes elsewhere: the panel shows again at once, as it was. Quitting
	// destroys it: a panel kept open then would cancel the quit.
	l.panel.OnClose(func(e *mygo.CloseEvent) {
		if l.quitting {
			return
		}
		e.PreventDefault()
		l.panel.Hide()
	})
	l.panel.OnBlur(l.panel.Hide)

	for _, s := range shortcuts {
		if err := mygo.GlobalShortcut.Register(s, l.toggle); err == nil {
			l.shortcut = s
			break
		} else {
			log.Printf("shortcut %s: %v", s, err)
		}
	}
	l.setUpTray()
	if !mygo.App.WasOpenedAtLogin() {
		l.show() // started by the user: show what it does
	}
}

func (l *launcher) setUpTray() {
	var err error
	l.tray, err = mygo.NewTray(mygo.TrayOptions{Icon: trayIcon(), IconIsTemplate: true, ToolTip: "Launcher"})
	if err != nil {
		log.Print("no tray icon: ", err)
		return
	}
	var menu *mygo.Menu
	menu = mygo.NewMenu([]*mygo.MenuItem{
		{Label: "Open Launcher", Accelerator: l.shortcut, Click: func(*mygo.MenuItem, *mygo.Window) { l.show() }},
		mygo.Separator(),
		{Label: "Open at Login", Type: mygo.MenuItemCheckbox, ID: "login", Checked: mygo.App.OpenAtLogin(),
			Click: func(it *mygo.MenuItem, _ *mygo.Window) {
				if err := mygo.App.SetOpenAtLogin(it.Checked); err != nil {
					log.Print(err)
				}
			}},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
	l.tray.SetMenu(menu)
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { l.tray.Destroy() })
}

// trayIcon draws a magnifying glass, black on transparent for macOS to
// tint, blue elsewhere to show on light and dark taskbars alike.
func trayIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	ink := color.NRGBA{R: 79, G: 124, B: 255, A: 255}
	if runtime.GOOS == "darwin" {
		ink = color.NRGBA{A: 255}
	}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			dx, dy := float64(x)-13, float64(y)-13
			if r := dx*dx + dy*dy; r >= 7*7 && r <= 10*10 {
				img.Set(x, y, ink)
			}
		}
	}
	for i := 0; i < 8; i++ { // the handle
		draw.Draw(img, image.Rect(20+i, 20+i, 23+i, 23+i), image.NewUniform(ink), image.Point{}, draw.Src)
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return // the running launcher shows itself (OnSecondInstance)
	}
	l := newLauncher()
	mygo.App.SetName("Launcher")
	// No Dock icon or app switcher entry (macOS): a bundle says so with
	// LSUIElement in mygo.config.ts' macos.infoPlist, from the start.
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {}) // keep running without windows
	mygo.App.OnSecondInstance(func([]string, string) { l.show() })
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { l.quitting = true })
	mygo.App.OnQuitCanceled(func() { l.quitting = false })
	mygo.App.WhenReady(l.ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
