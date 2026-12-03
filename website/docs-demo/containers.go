package main

import (
	"fmt"
	"strings"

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
	containersForm()
}

// containersScroll is a log whose new lines scroll into view.
func containersScroll() {
	demo("scroll", func() {
		c := ui.Current()
		var start []string
		for i := range 12 {
			start = append(start, fmt.Sprintf("Built package %d of 12", i+1))
		}
		lines := ui.NewSignalFunc(start, nil)
		var body ui.Element
		end := func() { body.Reveal(ui.Rect{Y: body.Bounds().H - 1, H: 1}) }
		ui.Row().Style(row).Children(func() {
			ui.Button("Add a line").OnClick(func() {
				ls := lines.Peek()
				lines.Set(append(ls[:len(ls):len(ls)], fmt.Sprintf("Line %d", len(ls)+1)))
				// Once laid out, the new line comes into view.
				c.After(0, end)
			})
			ui.Button("Top").OnClick(func() { body.Reveal(ui.Rect{H: 1}) })
			ui.Button("End").OnClick(end)
		})
		ui.ScrollView().Style(logBox).Label("Log").Children(func() {
			body = ui.Column().Style(logBody).Children(func() {
				ui.For(lines, func(s string) string { return s }, func(line string) {
					ui.Text(line).Style(mono)
				})
			})
		})
		status(func() string { return fmt.Sprintf("%d lines: new ones scroll into view", len(lines.Get())) })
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
	demo("split", func() {
		sidebar, editor := ui.NewSignal[float32](180), ui.NewSignal[float32](120)
		open := ui.NewSignal(0)
		ui.Split(sidebar, func() {
			ui.Column().Style(sideList).Children(func() {
				for i, name := range files {
					ui.Row().Style(func() ui.Style {
						if open.Get() == i {
							return sideOpen
						}
						return sideFile
					}).Label(name).OnClick(func() { open.Set(i) }).Children(func() {
						ui.Icon(iconFile)
						ui.Text(name).Style(noWrap)
					})
				}
			})
		}, func() {
			ui.SplitVertical(editor, func() {
				ui.Column().Style(editorBox).Children(func() {
					ui.Text(func() string { return files[open.Get()] }).Style(bold)
					ui.Text("package main\n\nfunc main() {}").Style(mono.With(muted))
				})
			}, func() {
				ui.Row().Style(console).Children(func() {
					ui.Icon(containersTerm).Style(muted)
					ui.Text("go run .").Style(mono)
				})
			}).Reset(120).Style(fillBoth)
		}).Reset(180).Style(splitBox)
		status(func() string {
			return fmt.Sprintf("Sidebar %.0f DIPs wide, editor %.0f DIPs high · double-click to reset", sidebar.Get(), editor.Get())
		})
	})
}

// containersCollapsible shows a disclosure.
func containersCollapsible() {
	demo("collapsible", func() {
		advanced, verbose, experimental := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)
		ui.Column().Style(ui.Style{Width: 320, Gap: 10}).Children(func() {
			ui.Collapsible("Advanced", advanced, func() {
				ui.Checkbox(verbose, "Verbose logging")
				ui.Checkbox(experimental, "Experimental features")
			})
		})
	})
}

// containersAccordion keeps one section open at a time.
func containersAccordion() {
	demo("accordion", func() {
		name := ui.NewSignal("Ada's Mac")
		sync, analytics, crashes, beta := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
		sections := []struct {
			title string
			open  *ui.Signal[bool]
			build func()
		}{
			{"General", ui.NewSignal(true), func() {
				ui.TextInput(name).Label("Device name")
				ui.Checkbox(sync, "Sync settings")
			}},
			{"Privacy", ui.NewSignal(false), func() {
				ui.Checkbox(analytics, "Share analytics")
				ui.Checkbox(crashes, "Send crash reports")
			}},
			{"Advanced", ui.NewSignal(false), func() {
				ui.Checkbox(beta, "Join the beta channel")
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
		ui.Accordion(func() {
			for _, s := range sections {
				ui.AccordionItem(s.title, s.open, s.build)
			}
		}).Style(ui.Style{Width: 380})
		status(func() string {
			for _, s := range sections {
				if s.open.Get() {
					return s.title + " open: opening another closes it"
				}
			}
			return "Every section closed"
		})
	})
}

// containersForm is a form whose labels line up, with a description, an
// error as the email is typed, and a fieldset.
func containersForm() {
	demo("form", func() {
		name, email, plan := ui.NewSignal("Ada Lovelace"), ui.NewSignal("ada"), ui.NewSignal("Pro")
		mail, sound := ui.NewSignal(true), ui.NewSignal(false)
		invalid := ui.NewMemo(func() string {
			if v := email.Get(); v != "" && !strings.Contains(v, "@") {
				return "Enter an email address."
			}
			return ""
		})
		ui.Form(func() {
			ui.Field("Name", func() { ui.TextInput(name) })
			ui.Field("Email", func() { ui.TextInput(email) }).Description("For receipts.").Error(invalid)
			ui.Field("Plan", func() { ui.Select(plan, []string{"Free", "Pro", "Team"}) })
			ui.Fieldset("Notifications", func() {
				ui.Field("Email", func() { ui.Checkbox(mail, "Weekly summary") })
				ui.Field("Sound", func() { ui.Switch(sound, "") })
			})
		}).Style(ui.Style{Width: 400})
	})
}
