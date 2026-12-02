package main

import (
	"fmt"
	"math"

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

func (g *gallery) controls(c *ui.Context) {
	card(c, "Choices", func() {
		agree, notify, size := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal("Medium")
		plan := ui.NewSignal(1)
		ui.Checkbox(c, agree, "I agree to the terms")
		ui.Row(c).Style(row.With(ui.Style{Gap: 10})).Children(func() {
			ui.Switch(c, notify, "").Label("Notifications")
			ui.Text(c, func() string {
				if notify.Get() {
					return "Notifications on"
				}
				return "Notifications off"
			})
		})
		ui.Segmented(c, plan, "Free", "Pro", "Team").Label("Plan")
		ui.Row(c).Style(row.With(ui.Style{Gap: 10})).Children(func() {
			ui.Text(c, "Size")
			ui.Select(c, size, []string{"Small", "Medium", "Large", "Extra large"}).Label("Size")
		})
		notYet(c, "radio buttons (Radio, RadioGroup)")
	})
	card(c, "Search and choose", func() {
		font := ui.NewSignal("Helvetica")
		ui.Combobox(c, font, []string{"Avenir", "Courier", "Futura", "Georgia", "Gill Sans", "Helvetica", "Menlo", "Optima", "Palatino", "Times"}).
			Label("Font").Style(ui.Style{Width: 200})
		ui.Text(c, "Type to filter; Up and Down move, Enter chooses.").Style(muted)
		notYet(c, "SearchField, Autocomplete and TokenField")
	})
	card(c, "Drag and drop", func() {
		tasks := []galleryTask{{"Write the docs", ui.NewSignal(false)}, {"Fix the layout", ui.NewSignal(false)},
			{"Ship it", ui.NewSignal(false)}, {"Plan the release", ui.NewSignal(true)}}
		ui.Row(c).Style(twoUp.With(ui.Style{Gap: 12})).Children(func() {
			for col, title := range []string{"To do", "Done"} {
				done := col == 1
				over := ui.NewSignal(false)
				ui.Column(c).Style(func() ui.Style {
					if over.Get() {
						return binOver
					}
					return bin
				}).Label(title).
					OnDrop(func(t *galleryTask, _ ui.Point) { t.done.Set(done) }).
					OnDragOver(func(t *galleryTask, on bool) { over.Set(on && t.done.Peek() != done) }).
					Children(func() {
						ui.Text(c, title).Style(ui.Style{FontWeight: s.Semibold})
						for i := range tasks {
							t := &tasks[i]
							ui.Show(c, func() bool { return t.done.Get() == done }, func() {
								ui.Row(c).Style(task).Label(t.name).Drag(t).Children(func() { ui.Text(c, t.name) })
							})
						}
					})
			}
		})
		ui.Text(c, "Drag a task to the other column; Escape gives up.").Style(small)
	})
	card(c, "Groups and paths", func() {
		mail, calendar, messages := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
		ui.Text(c, "Notifications").Style(small)
		ui.Column(c).Style(group).Role(ui.RoleGroup).Label("Notifications").Children(func() {
			ui.Checkbox(c, mail, "Mail")
			ui.Checkbox(c, calendar, "Calendar")
			ui.Checkbox(c, messages, "Messages")
		})
		path := []string{"Macintosh HD", "Users", "ada", "Documents", "Reports"}
		depth := ui.NewSignal(4)
		ui.Breadcrumbs(c, func() []string { return path[:depth.Get()+1] }, depth.Set).Label("Folder")
		ui.Show(c, func() bool { return depth.Get() < len(path)-1 }, func() {
			ui.Button(c, func() string { return "Open " + path[depth.Get()+1] }).OnClick(func() { depth.Update(inc) })
		})
	})
	card(c, "Disclosure", func() {
		advanced, verbose := ui.NewSignal(false), ui.NewSignal(false)
		general, privacy, keyboard, share := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		ui.Collapsible(c, "Advanced options", advanced, func() {
			ui.Checkbox(c, verbose, "Verbose logging")
			ui.Text(c, "The content is made as the section opens, and goes as it closes.").Style(muted)
		})
		ui.Accordion(c, func() {
			ui.AccordionItem(c, "General", general, func() { ui.Text(c, "Startup, appearance and updates.") })
			ui.AccordionItem(c, "Privacy", privacy, func() { ui.Checkbox(c, share, "Share usage data") })
			ui.AccordionItem(c, "Keyboard", keyboard, func() {
				ui.Text(c, "Up and Down move between the headers, as do Home and End; Enter and Space open and close them.").Style(muted)
			})
		})
	})
	card(c, "Ranges", func() {
		volume, copies, quality := ui.NewSignal(35.0), ui.NewSignal(1.0), ui.NewSignal(75.0)
		// The quality steps by 25: what the slider sets snaps to a step.
		ui.Effect(func() { quality.Set(math.Round(quality.Get()/25) * 25) })
		ui.Row(c).Style(rangeRow).Children(func() {
			ui.Slider(c, volume, 0, 100).Label("Volume").Style(grow)
			ui.Text(c, func() string { return fmt.Sprintf("%3.0f%%", volume.Get()) }).Style(value)
		})
		ui.ProgressBar(c, func() float64 { return volume.Get() / 100 }).Label("Volume")
		ui.Row(c).Style(rangeRow).Children(func() {
			ui.Text(c, "Copies")
			ui.NumberInput(c, copies, 1, 99, 1).Label("Copies")
		})
		ui.Row(c).Style(rangeRow).Children(func() {
			ui.Text(c, "Quality").Style(rowLabel)
			ui.Slider(c, quality, 0, 100).Label("Quality").Style(grow)
			ui.Text(c, func() string { return fmt.Sprintf("%3.0f%%", quality.Get()) }).Style(value)
		})
		notYet(c, "RangeSlider, and progress bars of unknown progress")
	})
	card(c, "Dates, times and colors", func() {
		notYet(c, "Calendar, DateInput, TimeInput, ColorWell and ColorPicker")
	})
	card(c, "Indicators", func() {
		stars, battery := ui.NewSignal(4), ui.NewSignal(35.0)
		ui.Row(c).Style(rangeRow).Children(func() {
			ui.Text(c, "Rate it").Style(muted.With(grow))
			ui.Rating(c, stars, 5).Label("Rating")
		})
		disk := 412.0
		ui.Textf(c, "Disk: %.0f of 500 GB", disk).Style(small)
		ui.Meter(c, disk, 0, 500, &ui.MeterLevels{Warning: 400, Critical: 475}).Label("Disk")
		ui.Text(c, func() string { return fmt.Sprintf("Battery: %.0f%%", battery.Get()) }).Style(small)
		ui.Row(c).Style(row.With(ui.Style{Gap: 10})).Children(func() {
			ui.Meter(c, battery, 0, 100, &ui.MeterLevels{Warning: 20, Critical: 10}).Label("Battery").Style(grow)
			ui.Stepper(c, battery, 0, 100, 5).Label("Battery level")
		})
		ui.Row(c).Style(row).Children(func() {
			for _, name := range []string{"Ada Lovelace", "Grace Hopper", "Alan Turing", "Margaret Hamilton"} {
				ui.Avatar(c, name, nil).Tooltip(name)
			}
		})
		notYet(c, "Spinner")
	})
	card(c, "Buttons", func() {
		ui.Row(c).Style(row).Children(func() {
			ui.PrimaryButton(c, "Save").OnClick(func() { c.Toast("Saved") })
			ui.Button(c, "Cancel")
			ui.Button(c, "Disabled").Disabled(true)
			ui.MenuButton(c, "Export", func(m *ui.Menu) {
				for _, as := range []string{"PDF", "PNG", "SVG"} {
					m.Item("As " + as).OnClick(func() { c.Toast("Exported as " + as) })
				}
			})
			ui.Link(c, "Open mygo.dev", "https://github.com/egoist/mygo")
		})
		ui.Text(c, "Tab moves the focus; Enter or Space presses the focused button.").Style(muted)
		notYet(c, "split buttons (SplitButton)")
	})
	card(c, "Toolbar", func() {
		bold, italic, underline, inspector := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		layout := ui.NewSignal(0)
		toggle := func(label string, on *ui.Signal[bool]) {
			ui.Button(c, label).Style(toggleOn).Checked(on).OnClick(func() { on.Set(!on.Peek()) })
		}
		ui.Toolbar(c, func() {
			ui.Button(c, "New").OnClick(func() { c.Toast("New document") })
			ui.Button(c, "Open")
			toggle("Bold", bold)
			toggle("Italic", italic)
			toggle("Underline", underline)
			ui.Segmented(c, layout, "List", "Grid", "Columns").Label("View")
			ui.Spacer(c)
			toggle("Inspector", inspector)
		}).Label("Document").Style(toolbar)
		ui.Text(c, "Tab stops once in the toolbar, and the arrows move between its controls.").Style(muted)
	})
	card(c, "Tabs and panes", func() {
		tab, split := ui.NewSignal(0), ui.NewSignal[float32](160)
		ui.Tabs(c, tab, "Files", "Search", "History")
		ui.Split(c, split, func() {
			ui.Column(c).Style(pane.With(ui.Style{Background: s.Palette.Surface})).Children(func() {
				ui.TabPanels(c, tab, func() {
					for _, name := range []string{"main.go", "go.mod", "README.md"} {
						ui.Text(c, name).Style(noWrap)
					}
				}, func() { ui.Text(c, "Results") }, func() {
					ui.Text(c, "Yesterday")
					ui.Text(c, "Last week")
				})
			})
		}, func() {
			ui.Column(c).Style(pane).Children(func() {
				ui.Text(c, "Drag the divider, double-click it to reset, or focus it and press the arrows.").Style(muted)
			})
		}).Reset(160).Style(splitBox)
	})
	card(c, "Built on bases", func() {
		ui.Text(c, "Bases are the widgets without their look: the pointer, the keys, the focus and accessibility, styled anew.").Style(muted)
		notYet(c, "the bases (TabsBase, SwitchBase, SelectBase)")
	})
}
