package main

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	groupTitle = ui.Style{FontSize: 12, TextColor: s.Palette.TextMuted, Padding: s.Pad(4, 0, 0, 0)}
	group      = ui.Style{Gap: 6, Padding: s.Pad(0, 0, 0, 12)}
	switches   = ui.Style{Width: 240, Gap: 10}
	wide       = ui.Style{Width: 280}
)

func init() {
	demo("checkbox", func(c *ui.Context) {
		sync, hidden, reloads := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(0)
		mail, calendar, messages := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(true)
		// Showing hidden files reloads the list, as an app would.
		ui.Effect(func() {
			hidden.Get()
			reloads.Update(inc)
		})
		ui.Column(c).Style(column).Children(func() {
			ui.Checkbox(c, sync, "Sync across devices")
			ui.Checkbox(c, hidden, "Show hidden files")
			ui.Text(c, "Notifications").Style(groupTitle)
			ui.Column(c).Style(group).Label("Notifications").Role(ui.RoleGroup).Children(func() {
				ui.Checkbox(c, mail, "Mail")
				ui.Checkbox(c, calendar, "Calendar")
				ui.Checkbox(c, messages, "Messages")
			})
		})
		status(c, func() string { return fmt.Sprintf("Reloaded %d times", reloads.Get()-1) })
	})

	demo("switch", func(c *ui.Context) {
		wifi, bluetooth := ui.NewSignal(true), ui.NewSignal(false)
		ui.Column(c).Style(switches).Children(func() {
			for _, s := range []struct {
				label string
				on    *ui.Signal[bool]
			}{{"Wi-Fi", wifi}, {"Bluetooth", bluetooth}} {
				ui.Row(c).Style(row.With(ui.Style{Gap: 12})).Children(func() {
					ui.Text(c, s.label).Style(grow)
					ui.Switch(c, s.on, "").Label(s.label)
				})
			}
		})
		status(c, func() string {
			return fmt.Sprintf("Wi-Fi %s, Bluetooth %s", choicesOnOff(wifi.Get()), choicesOnOff(bluetooth.Get()))
		})
	})

	notYet("radio", "Radio and RadioGroup")

	prices := map[string]string{"Free": "$0", "Pro": "$12", "Team": "$30"}
	demo("select", func(c *ui.Context) {
		plan := ui.NewSignal("Pro")
		ui.Row(c).Style(row.With(ui.Style{Gap: 10})).Children(func() {
			ui.Text(c, "Plan")
			ui.Select(c, plan, []string{"Free", "Pro", "Team"}).Label("Plan")
		})
		status(c, func() string { return fmt.Sprintf("%s: %s a month", plan.Get(), prices[plan.Get()]) })
	})

	demo("slider", func(c *ui.Context) {
		volume, quality := ui.NewSignal(35.0), ui.NewSignal(75.0)
		// The quality steps by 25: what the slider sets snaps to a step.
		ui.Effect(func() {
			v := quality.Get()
			quality.Set(math.Round(v/25) * 25)
		})
		ui.Slider(c, volume, 0, 100).Label("Volume").Style(wide)
		status(c, func() string { return fmt.Sprintf("Volume: %.0f", volume.Get()) })
		ui.Slider(c, quality, 0, 100).Label("Quality").Style(wide)
		status(c, func() string { return fmt.Sprintf("Quality: %.0f%%", quality.Get()) })
	})

	notYet("range-slider", "RangeSlider")

	demo("stepper", func(c *ui.Context) {
		copies := ui.NewSignal(2.0)
		ui.Row(c).Style(row.With(ui.Style{Gap: 6})).Children(func() {
			ui.Text(c, func() string {
				if copies.Get() == 1 {
					return "1 copy"
				}
				return fmt.Sprintf("%.0f copies", copies.Get())
			})
			ui.Stepper(c, copies, 1, 99, 1).Label("Copies")
		})
	})

	demo("rating", func(c *ui.Context) {
		stars := ui.NewSignal(3)
		ui.Rating(c, stars, 5).Label("Rating")
		status(c, func() string {
			if stars.Get() == 0 {
				return "Not rated: click a star"
			}
			return fmt.Sprintf("Rated %d of 5", stars.Get())
		})
	})
}

// choicesOnOff names a switch's state.
func choicesOnOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}
