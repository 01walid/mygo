package main

import (
	"fmt"
	"slices"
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
	value    = ui.Style{Width: 48, TextAlign: s.End}
	rangeRow = ui.Style{Direction: s.Horizontal, Gap: 12, Align: s.Center}
	rowLabel = ui.Style{Width: 64}
	splitBox = ui.Style{Height: 140, BorderWidth: 1, BorderColor: s.Palette.Border, Radius: 6, Overflow: s.Clip}
	pane     = ui.Style{Width: s.Fill, Height: s.Fill, Padding: s.Pad(10), Gap: 6}
	toolbar  = ui.Style{BorderWidth: 1, BorderColor: s.Palette.Border, Radius: 8}

	// The widgets built on bases: a segmented control, a pill and a select.
	soft     = s.Shadow{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.15)}
	segments = ui.Style{Direction: s.Horizontal, Padding: s.Pad(3), Radius: 999, Background: s.Palette.Surface}
	segment  = ui.Style{Padding: s.Pad(5, 14), Radius: 999, Cursor: s.CursorPointer,
		Checked: &ui.Style{Background: s.Palette.Background, Shadow: soft}}
	pill = ui.Style{Direction: s.Horizontal, Align: s.Center, Gap: 6, Padding: s.Pad(5, 12), Radius: 999,
		BorderWidth: 1, BorderColor: s.Palette.Border, Cursor: s.CursorPointer,
		Checked: &ui.Style{Background: s.Palette.Accent, TextColor: s.Palette.AccentText, BorderColor: s.Palette.Accent}}
	trigger = ui.Style{Direction: s.Horizontal, Align: s.Center, Gap: 6, Padding: s.Pad(6, 10), Radius: 8,
		BorderWidth: 1, BorderColor: s.Palette.Border, Cursor: s.CursorPointer}
	panel = ui.Style{Padding: s.Pad(4), Radius: 10, Background: s.Palette.Background, BorderWidth: 1,
		BorderColor: s.Palette.Border, Shadow: s.Shadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.15)}}
	option = ui.Style{Direction: s.Horizontal, Align: s.Center, Gap: 8, Padding: s.Pad(6, 10), Radius: 6,
		Focused: &ui.Style{Background: s.Palette.Accent, TextColor: s.Palette.AccentText}}
)

func (g *gallery) controls() {
	c := ui.Current()
	card("Choices", func() {
		agree, notify, size := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("Medium")
		plan, tier := ui.NewSignal(1), ui.NewSignal("Pro")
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
		ui.RadioGroup(func() {
			for _, t := range []string{"Free", "Pro", "Team"} {
				ui.Radio(tier, t, t)
			}
		}).Label("Tier").Style(ui.Style{Direction: s.Horizontal, Gap: 18})
	})
	card("Search and choose", func() {
		search, font, city := ui.NewSignal(""), ui.NewSignal("Helvetica"), ui.NewSignal("")
		tags := ui.NewSignalFunc([]string{"go", "native"}, slices.Equal[[]string])
		ui.SearchField(search).Label("Search").Style(ui.Style{Width: 220})
		ui.Row().Style(row.With(ui.Style{Gap: 10})).Children(func() {
			ui.Combobox(font, []string{"Avenir", "Courier", "Futura", "Georgia", "Gill Sans", "Helvetica", "Menlo", "Optima", "Palatino", "Times"}).
				Label("Font").Style(ui.Style{Width: 200})
			ui.Autocomplete(city, []string{"Amsterdam", "Berlin", "Lisbon", "London", "Madrid", "Paris", "Prague", "Rome", "Vienna"}).
				Placeholder("City").Label("City").Style(ui.Style{Width: 200})
		})
		ui.TokenField(tags, []string{"design", "go", "native", "performance", "release", "typescript"}).Label("Tags").
			Style(ui.Style{AlignSelf: s.Stretch})
		ui.Text("Type to filter; Up and Down move, Enter chooses. In the tags, Enter or a comma adds a tag, and Backspace takes out the last.").Style(muted)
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
		ui.CheckboxGroup("Notifications", func() {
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
		low, high := ui.NewSignal(100.0), ui.NewSignal(350.0)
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
			ui.StepSlider(quality, 0, 100, 25).Label("Quality").Style(grow)
			ui.Text(func() string { return fmt.Sprintf("%3.0f%%", quality.Get()) }).Style(value)
		})
		ui.Row().Style(rangeRow).Children(func() {
			ui.Text("Price").Style(rowLabel)
			ui.RangeSlider(low, high, 0, 500, 10).Label("Price").Style(grow)
			ui.Text(func() string { return fmt.Sprintf("$%.0f–%.0f", low.Get(), high.Get()) }).Style(ui.Style{Width: 72, TextAlign: s.End})
		})
		ui.Row().Style(rangeRow).Children(func() {
			ui.Text("Syncing").Style(rowLabel)
			ui.ProgressBar(-1.0).Label("Syncing").Style(grow)
		})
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
			ui.Spinner().Label("Syncing")
			ui.Text("Syncing…").Style(muted.With(grow))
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
			share := ui.SplitButton("Share")
			share.Button.OnClick(func() { c.Toast("Shared") })
			share.Arrow.Menu(func(m *ui.Menu) {
				m.Item("Copy Link").OnClick(func() { c.Toast("Copied the link") })
				m.Item("Share by Email…").OnClick(func() { c.Toast("Shared by email") })
			})
			ui.Link("Open mygo.dev", "https://github.com/egoist/mygo")
		})
		ui.Text("Tab moves the focus; Enter or Space presses the focused button.").Style(muted)
	})
	card("Toolbar", func() {
		bold, italic, underline, inspector := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		layout := ui.NewSignal(0)
		ui.Toolbar(func() {
			create := ui.SplitButton("New")
			create.Button.OnClick(func() { c.Toast("New document") })
			create.Arrow.PopoverMenuButton(func(m *ui.Menu) {
				for _, from := range []string{"Letter", "Report", "Résumé"} {
					m.Item("New " + from).OnClick(func() { c.Toast("New " + from) })
				}
			})
			ui.Button("Open")
			ui.ToggleGroup(func() {
				ui.Toggle(bold, "Bold")
				ui.Toggle(italic, "Italic")
				ui.Toggle(underline, "Underline")
			}).Label("Style")
			ui.Segmented(layout, "List", "Grid", "Columns").Label("View")
			ui.Spacer()
			ui.Toggle(inspector, "Inspector")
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
		period, pinned, fruit := ui.NewSignal(0), ui.NewSignal(false), ui.NewSignal("Apple")
		ui.Row().Style(ui.Style{Direction: s.Horizontal, Gap: 16, Wrap: true, Align: s.Center}).Children(func() {
			// A segmented control on TabsBase.
			tabs := ui.TabsBase(period)
			tabs.List.Label("Period").Style(segments).Children(func() {
				for _, name := range []string{"Day", "Week", "Month"} {
					tabs.Tab().Label(name).Style(segment).Children(func() { ui.Text(name) })
				}
			})
			// A pill that toggles, on SwitchBase.
			ui.SwitchBase(pinned).Label("Starred").Style(pill).Children(func() {
				ui.Icon(starIcon)
				ui.Text("Starred")
			})
			// A select with check marks, on SelectBase.
			sel := ui.SelectBase(fruit)
			sel.Trigger.Label("Fruit").Style(trigger).Children(func() {
				ui.Text(fruit)
				ui.Icon(chevronIcon).Style(muted)
			})
			sel.Popup(func(p ui.Element) {
				p.Style(panel)
				for _, f := range []string{"Apple", "Banana", "Cherry", "Durian"} {
					sel.Item(f).Label(f).Style(option).Children(func() {
						ui.Icon(checkIcon).Style(func() ui.Style { return ui.Style{Invisible: fruit.Get() != f} })
						ui.Text(f)
					})
				}
			})
		})
	})
}
