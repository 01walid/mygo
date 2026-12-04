package ui

import (
	"fmt"
	"testing"
)

// A binding reading the window's theme, preferences, zoom, language or
// modifier keys runs again when they change; the view reads them once.
func TestContextGettersTrack(t *testing.T) {
	var made int
	var ctx *Context
	tt := NewTester(func() {
		c := Current()
		ctx = c
		made++
		Text(func() string {
			if c.Theme().Dark {
				return "dark"
			}
			return "light"
		}).Label("theme")
		Text(func() string { return fmt.Sprint(c.Preferences().HighContrast) }).Label("contrast")
		Text(func() string { return fmt.Sprint(c.Zoom()) }).Label("zoom")
		Text(func() string { return c.Locale() }).Label("locale")
		Text(func() string { return fmt.Sprint(c.Modifiers()&Shift != 0) }).Label("shift")
	}, 400, 300)
	defer tt.SetLocale("")
	text := func(label, want string) {
		t.Helper()
		if got := tt.e.texts[tt.find(label)]; got != want {
			t.Errorf("%s reads %q, want %q", label, got, want)
		}
	}
	text("theme", "light")
	ctx.SetTheme(DarkTheme())
	tt.Frame()
	text("theme", "dark")
	tt.SetPreferences(Preferences{HighContrast: true})
	tt.Frame()
	text("contrast", "true")
	tt.SetZoom(2)
	text("zoom", "2")
	tt.SetLocale("de-DE")
	text("locale", "de-DE")
	tt.KeyPress(Shift, KeyA)
	tt.Frame()
	text("shift", "true")
	if made != 1 {
		t.Errorf("the view ran %d times", made)
	}
}
