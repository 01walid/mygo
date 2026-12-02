package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Icons of the containers' demos.
var containersTerm = icon(`<path d="m4 17 6-6-6-6M12 19h8"/>`)

var (
	logBox  = ui.Style{AlignSelf: s.Stretch, Height: 150, Background: s.Palette.Surface, BorderWidth: 1, BorderColor: s.Palette.Border, Radius: 8}
	logBody = ui.Style{Padding: s.Pad(10, 12), Gap: 4}
	mono    = ui.Style{Font: "monospace", FontSize: 12}
)

func init() {
	containersScroll()
	notYet("grid", "Grid layouts (Grid, ColumnTracks, Fr)")
	containersSplit()
	containersCollapsible()
	containersAccordion()
	notYet("form", "Form, Field and Fieldset")
}

// containersScroll is a log whose new lines scroll into view.
func containersScroll() {
	demo("scroll", func(c *ui.Context) {
		var start []string
		for i := range 12 {
			start = append(start, fmt.Sprintf("Built package %d of 12", i+1))
		}
		lines := ui.NewSignalFunc(start, nil)
		var body ui.Element
		end := func() { body.Reveal(ui.Rect{Y: body.Bounds().H - 1, H: 1}) }
		ui.Row(c).Style(row).Children(func() {
			ui.Button(c, "Add a line").OnClick(func() {
				ls := lines.Peek()
				lines.Set(append(ls[:len(ls):len(ls)], fmt.Sprintf("Line %d", len(ls)+1)))
				// Once laid out, the new line comes into view.
				c.After(0, end)
			})
			ui.Button(c, "Top").OnClick(func() { body.Reveal(ui.Rect{H: 1}) })
			ui.Button(c, "End").OnClick(end)
		})
		ui.ScrollView(c).Style(logBox).Label("Log").Children(func() {
			body = ui.Column(c).Style(logBody).Children(func() {
				ui.For(c, lines, func(s string) string { return s }, func(c *ui.Context, line string) {
					ui.Text(c, line).Style(mono)
				})
			})
		})
		status(c, func() string { return fmt.Sprintf("%d lines: new ones scroll into view", len(lines.Get())) })
	})
}

var (
	splitBox  = framed.With(ui.Style{Height: 200})
	sideList  = ui.Style{Width: s.Fill, Height: s.Fill, Padding: s.Pad(8), Gap: 2, Background: s.Palette.Surface}
	sideFile  = ui.Style{Direction: s.Horizontal, Gap: 6, Padding: s.Pad(5, 8), Radius: 6, Align: s.Center, Cursor: s.CursorPointer}
	sideOpen  = sideFile.With(ui.Style{Background: s.Palette.Selection})
	editorBox = ui.Style{Width: s.Fill, Height: s.Fill, Padding: s.Pad(12), Gap: 6}
	console   = ui.Style{Direction: s.Horizontal, Width: s.Fill, Height: s.Fill, Align: s.Start, Padding: s.Pad(10, 12), Gap: 6, Background: s.Palette.Surface}
	fillBoth  = ui.Style{Width: s.Fill, Height: s.Fill}
)

// containersSplit is a sidebar beside an editor above a console.
func containersSplit() {
	files := []string{"main.go", "app.go", "view.go", "go.mod"}
	demo("split", func(c *ui.Context) {
		sidebar, editor := ui.NewSignal[float32](180), ui.NewSignal[float32](120)
		open := ui.NewSignal(0)
		ui.Split(c, sidebar, func() {
			ui.Column(c).Style(sideList).Children(func() {
				for i, name := range files {
					ui.Row(c).Style(func() ui.Style {
						if open.Get() == i {
							return sideOpen
						}
						return sideFile
					}).Label(name).OnClick(func() { open.Set(i) }).Children(func() {
						ui.Icon(c, iconFile)
						ui.Text(c, name).Style(noWrap)
					})
				}
			})
		}, func() {
			ui.SplitVertical(c, editor, func() {
				ui.Column(c).Style(editorBox).Children(func() {
					ui.Text(c, func() string { return files[open.Get()] }).Style(bold)
					ui.Text(c, "package main\n\nfunc main() {}").Style(mono.With(muted))
				})
			}, func() {
				ui.Row(c).Style(console).Children(func() {
					ui.Icon(c, containersTerm).Style(muted)
					ui.Text(c, "go run .").Style(mono)
				})
			}).Reset(120).Style(fillBoth)
		}).Reset(180).Style(splitBox)
		status(c, func() string {
			return fmt.Sprintf("Sidebar %.0f DIPs wide, editor %.0f DIPs high · double-click to reset", sidebar.Get(), editor.Get())
		})
	})
}

// containersCollapsible shows a disclosure.
func containersCollapsible() {
	demo("collapsible", func(c *ui.Context) {
		advanced, verbose, experimental := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)
		ui.Column(c).Style(ui.Style{Width: 320, Gap: 10}).Children(func() {
			ui.Collapsible(c, "Advanced", advanced, func() {
				ui.Checkbox(c, verbose, "Verbose logging")
				ui.Checkbox(c, experimental, "Experimental features")
			})
		})
	})
}

// containersAccordion keeps one section open at a time.
func containersAccordion() {
	demo("accordion", func(c *ui.Context) {
		name := ui.NewSignal("Ada's Mac")
		sync, analytics, crashes, beta := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
		sections := []struct {
			title string
			open  *ui.Signal[bool]
			build func()
		}{
			{"General", ui.NewSignal(true), func() {
				ui.TextInput(c, name).Label("Device name")
				ui.Checkbox(c, sync, "Sync settings")
			}},
			{"Privacy", ui.NewSignal(false), func() {
				ui.Checkbox(c, analytics, "Share analytics")
				ui.Checkbox(c, crashes, "Send crash reports")
			}},
			{"Advanced", ui.NewSignal(false), func() {
				ui.Checkbox(c, beta, "Join the beta channel")
			}},
		}
		// Opening a section closes the others.
		for i, s := range sections {
			ui.Effect(func() {
				if s.open.Get() {
					for j, o := range sections {
						if j != i {
							o.open.Set(false)
						}
					}
				}
			})
		}
		ui.Accordion(c, func() {
			for _, s := range sections {
				ui.AccordionItem(c, s.title, s.open, s.build)
			}
		}).Style(ui.Style{Width: 380})
		status(c, func() string {
			for _, s := range sections {
				if s.open.Get() {
					return s.title + " open: opening another closes it"
				}
			}
			return "Every section closed"
		})
	})
}
