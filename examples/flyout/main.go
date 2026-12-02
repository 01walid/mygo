// Flyout opens flyouts from a small window of native UI: a list of colors,
// a note to edit and an About box with the look of the system's popovers
// on macOS. They take the keyboard, and close as the user clicks elsewhere
// or presses Escape. They extend beyond the window, and flip or slide to
// stay on the screen.
//
//	go run ./examples/flyout
package main

import (
	"log"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var colors = []struct {
	name  string
	color ui.Color
}{
	{"Red", ui.RGB(0xff, 0x3b, 0x30)},
	{"Orange", ui.RGB(0xff, 0x95, 0x00)},
	{"Yellow", ui.RGB(0xff, 0xcc, 0x00)},
	{"Green", ui.RGB(0x34, 0xc7, 0x59)},
	{"Blue", ui.RGB(0x00, 0x7a, 0xff)},
	{"Purple", ui.RGB(0xaf, 0x52, 0xde)},
}

type app struct {
	win    *mygo.Window
	list   *mygo.Window    // the open list of colors, or nil
	editor *mygo.Window    // the open note editor, or nil
	about  *mygo.Window    // the open About box, or nil
	color  *ui.Signal[int] // the chosen color
	hover  *ui.Signal[int] // the color the keys move to in the list
	note   *ui.Signal[string]
	// flyout opens a flyout, mygo.NewFlyout but in tests.
	flyout func(mygo.FlyoutOptions) *mygo.Window
}

func newApp() *app {
	return &app{color: ui.NewSignal(0), hover: ui.NewSignal(0), note: ui.NewSignal(""), flyout: mygo.NewFlyout}
}

var (
	page   = ui.Style{Width: ui.Fill, Height: ui.Fill, Align: ui.Center, Justify: ui.JustifyCenter, Gap: 12, Padding: ui.Pad(16)}
	row    = ui.Style{Direction: ui.Horizontal, Gap: 8, Align: ui.Center}
	swatch = ui.Style{Width: 14, Height: 14, Radius: 7}
	muted  = ui.Style{FontSize: 12, TextColor: ui.Palette.TextMuted}
	clear  = ui.Style{Background: ui.Transparent}
)

func (a *app) view(c *ui.Context) {
	ui.Column(c).Style(page).Children(func() {
		ui.Row(c).Style(row).Children(func() {
			ui.Box(c).Style(func() ui.Style { return swatch.With(ui.Style{Background: colors[a.color.Get()].color}) })
			var b ui.Element
			b = ui.Button(c, func() string { return colors[a.color.Get()].name + " ▾" }).
				OnClick(func() { a.toggleList(b.Bounds()) })
		})
		var note, about ui.Element
		note = ui.Button(c, "Edit note…").OnClick(func() { a.openEditor(note.Bounds()) })
		about = ui.Button(c, "About").OnClick(func() { a.openAbout(about.Bounds()) })
		ui.Text(c, func() string {
			if n := a.note.Get(); n != "" {
				return n
			}
			return "No note"
		}).Style(muted)
	})
}

// toggleList opens the list of colors below the button, or closes it.
func (a *app) toggleList(button ui.Rect) {
	if a.list != nil {
		a.list.Close()
		return
	}
	a.hover.Set(a.color.Peek())
	a.list = a.flyout(mygo.FlyoutOptions{
		Parent:    a.win,
		Anchor:    anchor(button),
		Gap:       4,
		Width:     180,
		Height:    len(colors)*28 + 12,
		Focusable: true,
		Shadow:    true,
		Content:   ui.View(a.listView),
	})
	a.list.OnClosed(func() { a.list = nil })
}

var (
	colorRow    = ui.Style{Direction: ui.Horizontal, Height: 28, Gap: 8, Padding: ui.Pad(0, 8), Align: ui.Center, Radius: 6}
	colorChosen = colorRow.With(ui.Style{Background: ui.Palette.Accent, TextColor: ui.Palette.AccentText})
	dot         = ui.Style{Width: 12, Height: 12, Radius: 6}
)

func (a *app) listView(c *ui.Context) {
	n := len(colors)
	ui.Shortcut(c, 0, ui.KeyDown, func() { a.hover.Set((a.hover.Peek() + 1) % n) })
	ui.Shortcut(c, 0, ui.KeyUp, func() { a.hover.Set((a.hover.Peek() + n - 1) % n) })
	ui.Shortcut(c, 0, ui.KeyEnter, func() { a.choose(a.hover.Peek()) })
	c.Root().Style(clear)
	hovered := ui.NewSelector[int](a.hover)
	panel(c).Style(ui.Style{Padding: ui.Pad(6)}).Children(func() {
		for i, col := range colors {
			ui.Row(c).Style(func() ui.Style {
				if hovered.Is(i) {
					return colorChosen
				}
				return colorRow
			}).Label(col.name).Role(ui.RoleMenuItem).
				OnHover(func(in bool) {
					if in {
						a.hover.Set(i)
					}
				}).
				OnClick(func() { a.choose(i) }).
				Children(func() {
					ui.Box(c).Style(dot.With(ui.Style{Background: col.color}))
					ui.Text(c, col.name)
				})
		}
	})
}

func (a *app) choose(i int) {
	a.color.Set(i)
	if a.list != nil {
		a.list.Close()
	}
}

// openEditor opens the note editor to the right of the button, which
// takes the keyboard.
func (a *app) openEditor(button ui.Rect) {
	if a.editor != nil {
		return
	}
	a.editor = a.flyout(mygo.FlyoutOptions{
		Parent:    a.win,
		Anchor:    anchor(button),
		Placement: mygo.PlacementRightStart,
		Gap:       8,
		Width:     260,
		Height:    96,
		Focusable: true,
		Shadow:    true,
		Content:   ui.View(a.editorView),
	})
	a.editor.OnClosed(func() { a.editor = nil })
}

func (a *app) editorView(c *ui.Context) {
	c.Root().Style(clear)
	panel(c).Style(ui.Style{Padding: ui.Pad(12), Gap: 8}).Children(func() {
		ui.Text(c, "Note").Style(ui.Style{FontWeight: ui.Bold})
		// The input has the focus and takes Enter itself.
		ui.TextInput(c, a.note).Placeholder("Write something").OnSubmit(func() { a.editor.Close() }).
			Label("Note text").Focus()
	})
}

// openAbout opens the About box above the button, as a popover on macOS.
func (a *app) openAbout(button ui.Rect) {
	if a.about != nil {
		return
	}
	a.about = a.flyout(mygo.FlyoutOptions{
		Parent:    a.win,
		Anchor:    anchor(button),
		Placement: mygo.PlacementTop,
		Gap:       6,
		Width:     240,
		Height:    84,
		Focusable: true,
		Shadow:    true,
		Popover:   true,
		Content:   ui.View(a.aboutView),
	})
	a.about.OnClosed(func() { a.about = nil })
}

func (a *app) aboutView(c *ui.Context) {
	c.Root().Style(clear)
	vibrant := c.Vibrancy()
	box := ui.Style{Width: ui.Fill, Height: ui.Fill, Padding: ui.Pad(12), Gap: 4}
	// Over the popover's material, or in a panel where there is none.
	ui.Column(c).Style(func() ui.Style {
		if vibrant.Get() {
			return box
		}
		return panelStyle().With(box)
	}).Children(func() {
		ui.Text(c, "Flyout").Style(ui.Style{FontWeight: ui.Bold})
		ui.Text(c, "Windows owned by their parent, placed next to an anchor.").Style(muted)
	})
}

// panelStyle is the box a flyout draws: the window itself draws nothing.
// The shadow of a window outlines it on macOS, and Windows rounds and
// outlines the window too: elsewhere, a border does.
func panelStyle() ui.Style {
	box := ui.Style{Width: ui.Fill, Height: ui.Fill, Background: ui.Palette.Surface}
	switch runtime.GOOS {
	case "darwin":
		box.Radius = 10
	case "windows":
	default:
		box = box.With(ui.Style{Radius: 10, BorderWidth: 1, BorderColor: ui.Palette.Border})
	}
	return box
}

func panel(c *ui.Context) ui.Element { return ui.Column(c).BaseStyle(panelStyle()) }

func anchor(r ui.Rect) mygo.Rectangle {
	return mygo.Rectangle{X: int(r.X), Y: int(r.Y), Width: int(r.W), Height: int(r.H)}
}

func main() {
	a := newApp()
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:   "Flyout",
			Width:   300,
			Height:  240,
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
