package main

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// galleryTask is a task of the Drag and drop card.
type galleryTask struct {
	name string
	done *ui.Signal[bool]
}

var (
	bin = ui.Style{Grow: 1, Width: s.Px(0), Gap: 6, Padding: s.Pad(10), Radius: 8, MinHeight: 150,
		Background: s.Palette.Surface, BorderWidth: 1, BorderColor: s.Palette.Border}
	binOver = bin.With(ui.Style{BorderWidth: 2, BorderColor: s.Palette.Accent})
	task    = ui.Style{Padding: s.Pad(7, 10), Radius: 6, Background: s.Palette.Background, BorderWidth: 1,
		BorderColor: s.Palette.Border, Cursor: s.CursorPointer}
	group    = ui.Style{Gap: 6, Padding: s.Pad(0, 0, 0, 12)}
	value    = ui.Style{Width: 48, TextAlign: s.End}
	rangeRow = ui.Style{Direction: s.Horizontal, Gap: 12, Align: s.Center}
	rowLabel = ui.Style{Width: 64}
	splitBox = ui.Style{Height: 140, BorderWidth: 1, BorderColor: s.Palette.Border, Radius: 6, Overflow: s.Clip}
	pane     = ui.Style{Width: s.Fill, Height: s.Fill, Padding: s.Pad(10), Gap: 6}
	toolbar  = ui.Style{BorderWidth: 1, BorderColor: s.Palette.Border, Radius: 8}
)

func (g *gallery) controls() {
	c := ui.Current()
	card("Choices", func() {
		agree, notify, size := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("Medium")
		plan := ui.NewSignal(1)
		ui.Checkbox(agree, "I agree to the terms")
		ui.Row().Style(row.With(ui.Style{Gap: 10})).Children(func() {
			ui.Switch(notify, "").Label("Notifications")
			ui.Text(func() string {
				if notify.Get() {
					return "Notifications on"
				}
				return "Notifications off"
			})
		})
		ui.Segmented(plan, "Free", "Pro", "Team").Label("Plan")
		ui.Row().Style(row.With(ui.Style{Gap: 10})).Children(func() {
			ui.Text("Size")
			ui.Select(size, []string{"Small", "Medium", "Large", "Extra large"}).Label("Size")
		})
		notYet("radio buttons (Radio, RadioGroup)")
	})
	card("Search and choose", func() {
		font := ui.NewSignal("Helvetica")
		ui.Combobox(font, []string{"Avenir", "Courier", "Futura", "Georgia", "Gill Sans", "Helvetica", "Menlo", "Optima", "Palatino", "Times"}).
			Label("Font").Style(ui.Style{Width: 200})
		ui.Text("Type to filter; Up and Down move, Enter chooses.").Style(muted)
		notYet("SearchField, Autocomplete and TokenField")
	})
	card("Drag and drop", func() {
		tasks := []galleryTask{{"Write the docs", ui.NewSignal(false)}, {"Fix the layout", ui.NewSignal(false)},
			{"Ship it", ui.NewSignal(false)}, {"Plan the release", ui.NewSignal(true)}}
		ui.Row().Style(twoUp.With(ui.Style{Gap: 12})).Children(func() {
			for col, title := range []string{"To do", "Done"} {
				done := col == 1
				over := ui.NewSignal(false)
				ui.Column().Style(func() ui.Style {
					if over.Get() {
						return binOver
					}
					return bin
				}).Label(title).
					OnDrop(func(t *galleryTask, _ ui.Point) { t.done.Set(done) }).
					OnDragOver(func(t *galleryTask, on bool) { over.Set(on && t.done.Peek() != done) }).
					Children(func() {
						ui.Text(title).Style(ui.Style{FontWeight: s.Semibold})
						for i := range tasks {
							t := &tasks[i]
							ui.Show(func() bool { return t.done.Get() == done }, func() {
								ui.Row().Style(task).Label(t.name).Drag(t).Children(func() { ui.Text(t.name) })
							})
						}
					})
			}
		})
		ui.Text("Drag a task to the other column; Escape gives up.").Style(small)
	})
	card("Groups and paths", func() {
		mail, calendar, messages := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
		ui.Text("Notifications").Style(small)
		ui.Column().Style(group).Role(ui.RoleGroup).Label("Notifications").Children(func() {
			ui.Checkbox(mail, "Mail")
			ui.Checkbox(calendar, "Calendar")
			ui.Checkbox(messages, "Messages")
		})
		path := []string{"Macintosh HD", "Users", "ada", "Documents", "Reports"}
		depth := ui.NewSignal(4)
		ui.Breadcrumbs(func() []string { return path[:depth.Get()+1] }, depth.Set).Label("Folder")
		ui.Show(func() bool { return depth.Get() < len(path)-1 }, func() {
			ui.Button(func() string { return "Open " + path[depth.Get()+1] }).OnClick(func() { depth.Update(inc) })
		})
	})
	card("Disclosure", func() {
		advanced, verbose := ui.NewSignal(false), ui.NewSignal(false)
		general, privacy, keyboard, share := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		ui.Collapsible("Advanced options", advanced, func() {
			ui.Checkbox(verbose, "Verbose logging")
			ui.Text("The content is made as the section opens, and goes as it closes.").Style(muted)
		})
		ui.Accordion(func() {
			ui.AccordionItem("General", general, func() { ui.Text("Startup, appearance and updates.") })
			ui.AccordionItem("Privacy", privacy, func() { ui.Checkbox(share, "Share usage data") })
			ui.AccordionItem("Keyboard", keyboard, func() {
				ui.Text("Up and Down move between the headers, as do Home and End; Enter and Space open and close them.").Style(muted)
			})
		})
	})
	card("Ranges", func() {
		volume, copies, quality := ui.NewSignal(35.0), ui.NewSignal(1.0), ui.NewSignal(75.0)
		// The quality steps by 25: what the slider sets snaps to a step.
		ui.Effect(func() { quality.Set(math.Round(quality.Get()/25) * 25) })
		ui.Row().Style(rangeRow).Children(func() {
			ui.Slider(volume, 0, 100).Label("Volume").Style(grow)
			ui.Text(func() string { return fmt.Sprintf("%3.0f%%", volume.Get()) }).Style(value)
		})
		ui.ProgressBar(func() float64 { return volume.Get() / 100 }).Label("Volume")
		ui.Row().Style(rangeRow).Children(func() {
			ui.Text("Copies")
			ui.NumberInput(copies, 1, 99, 1).Label("Copies")
		})
		ui.Row().Style(rangeRow).Children(func() {
			ui.Text("Quality").Style(rowLabel)
			ui.Slider(quality, 0, 100).Label("Quality").Style(grow)
			ui.Text(func() string { return fmt.Sprintf("%3.0f%%", quality.Get()) }).Style(value)
		})
		notYet("RangeSlider, and progress bars of unknown progress")
	})
	card("Dates, times and colors", func() {
		meeting := ui.NewSignal(time.Date(2026, 10, 15, 14, 30, 0, 0, time.Local))
		due := ui.NewSignal(time.Date(2026, 10, 29, 0, 0, 0, 0, time.Local))
		tint := ui.NewSignal(s.Hex("#2563eb"))
		dueOpen := ui.NewSignal(false)
		ui.Row().Style(ui.Style{Direction: s.Horizontal, Gap: 20, Align: s.Start}).Children(func() {
			ui.Calendar(meeting).Label("Meeting")
			ui.Column().Style(ui.Style{Gap: 12}).Children(func() {
				ui.Form(func() {
					ui.Field("Time", func() { ui.TimeInput(meeting) })
					ui.Field("Tint", func() { ui.ColorWell(tint) })
					ui.Field("Due", func() {
						chip := ui.Button(func() string { return due.Get().Format("Jan 2") }).
							OnClick(func() { dueOpen.Set(!dueOpen.Peek()) }).Style(ui.Style{AlignSelf: s.Start})
						// Browse pages through the months without choosing,
						// so the popover closes only on a day picked.
						ui.Popover(chip, dueOpen, func(ui.Element) {
							ui.Calendar(due).Browse().OnChoose(func(time.Time) { dueOpen.Set(false) })
						})
					})
				})
				ui.Text(func() string { return meeting.Get().Format("Monday, January 2 at 15:04") }).
					Style(func() ui.Style { return ui.Style{TextColor: tint.Get()} })
			})
		})
	})
	card("Indicators", func() {
		stars, battery := ui.NewSignal(4), ui.NewSignal(35.0)
		ui.Row().Style(rangeRow).Children(func() {
			ui.Text("Rate it").Style(muted.With(grow))
			ui.Rating(stars, 5).Label("Rating")
		})
		disk := 412.0
		ui.Textf("Disk: %.0f of 500 GB", disk).Style(small)
		ui.Meter(disk, 0, 500, &ui.MeterLevels{Warning: 400, Critical: 475}).Label("Disk")
		ui.Text(func() string { return fmt.Sprintf("Battery: %.0f%%", battery.Get()) }).Style(small)
		ui.Row().Style(row.With(ui.Style{Gap: 10})).Children(func() {
			ui.Meter(battery, 0, 100, &ui.MeterLevels{Warning: 20, Critical: 10}).Label("Battery").Style(grow)
			ui.Stepper(battery, 0, 100, 5).Label("Battery level")
		})
		ui.Row().Style(row).Children(func() {
			for _, name := range []string{"Ada Lovelace", "Grace Hopper", "Alan Turing", "Margaret Hamilton"} {
				ui.Avatar(name, nil).Tooltip(name)
			}
		})
		notYet("Spinner")
	})
	card("Buttons", func() {
		ui.Row().Style(row).Children(func() {
			ui.PrimaryButton("Save").OnClick(func() { c.Toast("Saved") })
			ui.Button("Cancel")
			ui.Button("Disabled").Disabled(true)
			ui.MenuButton("Export", func(m *ui.Menu) {
				for _, as := range []string{"PDF", "PNG", "SVG"} {
					m.Item("As " + as).OnClick(func() { c.Toast("Exported as " + as) })
				}
			})
			ui.Link("Open mygo.dev", "https://github.com/egoist/mygo")
		})
		ui.Text("Tab moves the focus; Enter or Space presses the focused button.").Style(muted)
		notYet("split buttons (SplitButton)")
	})
	card("Toolbar", func() {
		bold, italic, underline, inspector := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		layout := ui.NewSignal(0)
		toggle := func(label string, on *ui.Signal[bool]) {
			ui.Button(label).Style(toggleOn).Checked(on).OnClick(func() { on.Set(!on.Peek()) })
		}
		ui.Toolbar(func() {
			ui.Button("New").OnClick(func() { c.Toast("New document") })
			ui.Button("Open")
			toggle("Bold", bold)
			toggle("Italic", italic)
			toggle("Underline", underline)
			ui.Segmented(layout, "List", "Grid", "Columns").Label("View")
			ui.Spacer()
			toggle("Inspector", inspector)
		}).Label("Document").Style(toolbar)
		ui.Text("Tab stops once in the toolbar, and the arrows move between its controls.").Style(muted)
	})
	card("Tabs and panes", func() {
		tab, split := ui.NewSignal(0), ui.NewSignal[float32](160)
		ui.Tabs(tab, "Files", "Search", "History")
		ui.Split(split, func() {
			ui.Column().Style(pane.With(ui.Style{Background: s.Palette.Surface})).Children(func() {
				ui.TabPanels(tab, func() {
					for _, name := range []string{"main.go", "go.mod", "README.md"} {
						ui.Text(name).Style(noWrap)
					}
				}, func() { ui.Text("Results") }, func() {
					ui.Text("Yesterday")
					ui.Text("Last week")
				})
			})
		}, func() {
			ui.Column().Style(pane).Children(func() {
				ui.Text("Drag the divider, double-click it to reset, or focus it and press the arrows.").Style(muted)
			})
		}).Reset(160).Style(splitBox)
	})
	card("Built on bases", func() {
		ui.Text("Bases are the widgets without their look: the pointer, the keys, the focus and accessibility, styled anew.").Style(muted)
		notYet("the bases (TabsBase, SwitchBase, SelectBase)")
	})
}
