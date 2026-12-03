package ui

import (
	"slices"
	"strconv"
	"testing"
)

func wantTold(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s = %q, want %q", what, got, want)
	}
}

// TestStatusRead checks that a status whose text changes is read out
// once, and not again in the frames after it.
func TestStatusRead(t *testing.T) {
	saved := NewSignal(0)
	tt := NewTester(func() {
		Text(func() string { return "Saved " + strconv.Itoa(saved.Get()) + " files" }).Role(RoleStatus)
	}, 300, 100)
	tt.UseScreenReader()
	tt.Frame()
	wantTold(t, "Announcements at attach", tt.Announcements())
	saved.Set(2)
	tt.Frame()
	wantTold(t, "Announcements", tt.Announcements(), "Saved 2 files")
	tt.Frame()
	tt.Frame()
	wantTold(t, "Announcements later", tt.Announcements())
	wantTold(t, "Alerts", tt.Alerts())
}

// TestStatusBeforeScreenReader checks that what a status showed before
// the screen reader came is not read.
func TestStatusBeforeScreenReader(t *testing.T) {
	text := NewSignal("Ready")
	tt := NewTester(func() { Text(text).Role(RoleStatus) }, 300, 100)
	tt.Frame()
	tt.UseScreenReader()
	tt.Frame()
	wantTold(t, "Announcements at attach", tt.Announcements())
	text.Set("Done")
	tt.Frame()
	wantTold(t, "Announcements", tt.Announcements(), "Done")
}

// TestLogRead checks that what is added to a log is read once, its rows
// read whole, and that the rows already there are not.
func TestLogRead(t *testing.T) {
	lines := NewSignalFunc([]string{"hi"}, slices.Equal[[]string])
	tt := NewTester(func() {
		Column().Role(RoleLog).Label("Chat").Children(func() {
			For(lines, func(s string) string { return s }, func(s string) {
				Row().Children(func() {
					Text("Ann:")
					Text(s)
				})
			})
		})
	}, 300, 200)
	tt.Frame()
	tt.UseScreenReader()
	tt.Frame()
	lines.Set([]string{"hi", "hello again"})
	tt.Frame()
	wantTold(t, "Announcements", tt.Announcements(), "Ann: hello again")
	tt.Frame()
	wantTold(t, "Announcements later", tt.Announcements())
}

// TestAlertRead checks that an alert is read out at once as it shows, in
// Alerts, not in Announcements, and once.
func TestAlertRead(t *testing.T) {
	show := NewSignal(false)
	tt := NewTester(func() {
		Text("Page")
		Show(show.Get, func() { Text("Disk full").Role(RoleAlert) })
	}, 300, 100)
	tt.UseScreenReader()
	tt.Frame()
	show.Set(true)
	tt.Frame()
	wantTold(t, "Announcements", tt.Announcements())
	wantTold(t, "Alerts", tt.Alerts(), "Disk full")
	tt.Frame()
	wantTold(t, "Alerts later", tt.Alerts())
}

// TestAnnounceAndStatus checks that an announcement and a status of one
// frame are each read once, and that reading the tree between frames
// neither swallows nor repeats them.
func TestAnnounceAndStatus(t *testing.T) {
	var c *Context
	text := NewSignal("A")
	tt := NewTester(func() {
		c = Current()
		Text(text).Role(RoleStatus)
	}, 300, 100)
	tt.UseScreenReader()
	tt.Frame()
	handle(func() {
		text.Set("B")
		c.Announce("Hello")
	})
	tt.Access()
	tt.Frame()
	got := tt.Announcements()
	slices.Sort(got)
	wantTold(t, "Announcements", got, "B", "Hello")
	tt.Access()
	tt.Frame()
	wantTold(t, "Announcements later", tt.Announcements())
}

// TestStatusInsideLogReadOnce checks that a status inside a log is read
// as the log's, not on its own as well.
func TestStatusInsideLogReadOnce(t *testing.T) {
	n := NewSignal(1)
	tt := NewTester(func() {
		Column().Role(RoleLog).Children(func() {
			Text(func() string { return strconv.Itoa(n.Get()) + " new" }).Role(RoleStatus)
		})
	}, 300, 100)
	tt.UseScreenReader()
	tt.Frame()
	n.Set(2)
	tt.Frame()
	wantTold(t, "Announcements", tt.Announcements())
}
