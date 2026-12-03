package main

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func init() {
	demo("calendar", func() {
		due := ui.NewSignal(time.Date(2026, 10, 15, 9, 0, 0, 0, time.UTC))
		ui.Calendar(due).Label("Due date")
		status(func() string { return "Due " + due.Get().Format("Monday, January 2, 2006") })
	})

	demo("date-input", func() {
		birthday := ui.NewSignal(time.Date(1990, 4, 12, 0, 0, 0, 0, time.UTC))
		meeting := ui.NewSignal(time.Date(2026, 10, 15, 14, 30, 0, 0, time.UTC))
		// The fields go at the top, leaving room for the calendar below them.
		ui.Column().Style(ui.Style{Grow: 1, Gap: 12}).Children(func() {
			ui.Row().Style(ui.Style{Direction: s.Horizontal, Gap: 24}).Children(func() {
				ui.Field("Birthday", func() { ui.DateInput(birthday) })
				ui.Field("Meeting", func() {
					ui.Row().Style(row).Children(func() {
						ui.DateInput(meeting).Label("Date")
						ui.TimeInput(meeting).Label("Time")
					})
				})
			})
			status(func() string {
				return "Born on " + birthday.Get().Format("January 2, 2006") + ", meeting on " + meeting.Get().Format("Mon, Jan 2 at 15:04")
			})
		})
	})

	demo("time-input", func() {
		alarm := ui.NewSignal(time.Date(2026, 10, 15, 7, 30, 0, 0, time.UTC))
		ui.Row().Style(row).Children(func() {
			ui.Icon(iconBell).Style(muted)
			ui.TimeInput(alarm).Label("Alarm")
		})
		status(func() string { return "The alarm rings at " + alarm.Get().Format("3:04 PM") })
	})

	notYet("color-picker", "ColorPicker and ColorWell")
}
