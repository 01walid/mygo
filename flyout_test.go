//go:build !js

package mygo

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/fake"
	"github.com/egoist/mygo/internal/platform"
)

func testFlyout(t *testing.T, opts FlyoutOptions) (*Window, *fake.Window) {
	t.Helper()
	fl := NewFlyout(opts)
	t.Cleanup(fl.Destroy)
	wins := fb.Windows()
	return fl, wins[len(wins)-1]
}

func TestFlyoutPlacement(t *testing.T) {
	parent, pw := testWindow(t, WindowOptions{X: 100, Y: 100, Width: 400, Height: 300})
	anchor := Rectangle{X: 10, Y: 20, Width: 80, Height: 24}
	fl, fw := testFlyout(t, FlyoutOptions{Parent: parent, Anchor: anchor, Gap: 4, Width: 200, Height: 100})
	if fl.IsFocused() || !fl.IsVisible() {
		t.Errorf("a flyout shows without the keyboard: visible %v, focused %v", fl.IsVisible(), fl.IsFocused())
	}
	if got := fl.Bounds(); got != (Rectangle{X: 110, Y: 148, Width: 200, Height: 100}) {
		t.Errorf("flyout at %+v, want below its anchor", got)
	}

	// It follows its parent.
	parent.SetPosition(300, 200)
	if got := fl.Bounds(); got != (Rectangle{X: 310, Y: 248, Width: 200, Height: 100}) {
		t.Errorf("flyout at %+v after its parent moved", got)
	}
	// The fake display's work area ends at 900: above the anchor there.
	onMain(func() { pw.SetBounds(platform.Rect{X: 300, Y: 800, Width: 400, Height: 300}) })
	if got := fl.Bounds(); got != (Rectangle{X: 310, Y: 800 + 20 - 4 - 100, Width: 200, Height: 100}) {
		t.Errorf("flyout at %+v, want above its anchor", got)
	}

	parent.SetPosition(100, 100)
	fl.SetAnchor(Rectangle{X: 50, Y: 60})
	fl.SetSize(120, 90)
	if got := fl.Bounds(); got != (Rectangle{X: 150, Y: 164, Width: 120, Height: 90}) {
		t.Errorf("flyout at %+v after SetAnchor and SetSize", got)
	}
	fl.SetContentSize(100, 80)
	if f := fw.Flyout; f.Anchor != (platform.Rect{X: 50, Y: 60}) || fl.Bounds().Width != 100 {
		t.Errorf("flyout placed at %+v, %+v after SetContentSize", f, fl.Bounds())
	}

	// SetAnchor does nothing to other windows.
	before := parent.Bounds()
	parent.SetAnchor(Rectangle{X: 1, Y: 1})
	if parent.Bounds() != before {
		t.Error("SetAnchor moved a window that is not a flyout")
	}

	parent.Destroy()
	if !fl.IsDestroyed() {
		t.Error("the flyout outlived its parent")
	}
}

func TestFlyoutValidation(t *testing.T) {
	expectPanic := func(name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s: no panic", name)
			}
		}()
		fn()
	}
	parent, _ := testWindow(t, WindowOptions{})
	expectPanic("no parent", func() { NewFlyout(FlyoutOptions{}) })
	expectPanic("unknown placement", func() { NewFlyout(FlyoutOptions{Parent: parent, Placement: "below"}) })
	expectPanic("invalid background", func() { NewFlyout(FlyoutOptions{Parent: parent, BackgroundColor: "nope"}) })
}

func TestFlyoutEscape(t *testing.T) {
	parent, pw := testWindow(t, WindowOptions{})
	fl, fw := testFlyout(t, FlyoutOptions{Parent: parent, Focusable: true})
	keep := true
	closes := 0
	fl.OnClose(func(e *CloseEvent) {
		closes++
		if keep {
			e.PreventDefault()
		}
	})
	escape := func(w *fake.Window) {
		page(w, `{"t":"escape"}`)
		onMain(func() {}) // the close posted after the message
	}
	escape(fw)
	if closes != 1 || fl.IsDestroyed() {
		t.Fatalf("OnClose heard %d closes, destroyed %v", closes, fl.IsDestroyed())
	}
	keep = false
	escape(fw)
	if !fl.IsDestroyed() {
		t.Error("Escape did not close the flyout")
	}
	escape(pw)
	if parent.IsDestroyed() {
		t.Error("Escape closed a window that is not a flyout")
	}
}

func TestTrayFlyout(t *testing.T) {
	tray, err := NewTray(TrayOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer tray.Destroy()
	fl, fw := testFlyout(t, FlyoutOptions{Tray: tray, Placement: PlacementBottom, Gap: 2, Width: 300, Height: 200, Focusable: true})
	if fw.Opts.Parent != nil || fw.Opts.Flyout.Tray == nil {
		t.Errorf("a tray's flyout has parent %v, tray %v", fw.Opts.Parent, fw.Opts.Flyout.Tray)
	}
	// Below the icon, centered on it, and slid back into the work area.
	if got := fl.Bounds(); got != (Rectangle{X: 1140, Y: 27, Width: 300, Height: 200}) {
		t.Errorf("tray flyout at %+v", got)
	}

	func() {
		defer func() {
			if recover() == nil {
				t.Error("a flyout with a parent and a tray did not panic")
			}
		}()
		parent, _ := testWindow(t, WindowOptions{})
		NewFlyout(FlyoutOptions{Parent: parent, Tray: tray})
	}()
}

func TestFlyoutModalWindow(t *testing.T) {
	parent, _ := testWindow(t, WindowOptions{X: 100, Y: 100, Width: 400, Height: 300})
	fl, fw := testFlyout(t, FlyoutOptions{Parent: parent, Anchor: Rectangle{X: 10, Y: 20, Width: 80, Height: 24}, Gap: 4, Width: 200, Height: 100, Focusable: true})
	dialog, dw := testWindow(t, WindowOptions{Parent: fl, Modal: true, Width: 300, Height: 200})
	if dw.Opts.Parent != platform.Window(fw) || !dw.Opts.Modal || dw.Opts.Center {
		t.Errorf("modal window's options %+v, want modal to the flyout, placed", dw.Opts)
	}
	if got := dialog.Bounds(); got != (Rectangle{X: 110 - 50, Y: 148 - 50, Width: 300, Height: 200}) {
		t.Errorf("modal window at %+v, want centered over the flyout at %+v", got, fl.Bounds())
	}
	if dialog.Parent() != fl {
		t.Errorf("modal window's parent %v", dialog.Parent())
	}
	// A position of its own stays.
	placed, _ := testWindow(t, WindowOptions{Parent: fl, Modal: true, X: 300, Y: 400, Width: 300, Height: 200})
	if got := placed.Bounds(); got.X != 300 || got.Y != 400 {
		t.Errorf("modal window with a position at %+v", got)
	}
	fl.Close()
	if !dialog.IsDestroyed() || !placed.IsDestroyed() {
		t.Errorf("closing the flyout left its modal windows: %v, %v", dialog.IsDestroyed(), placed.IsDestroyed())
	}

	tray, err := NewTray(TrayOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer tray.Destroy()
	panel, _ := testFlyout(t, FlyoutOptions{Tray: tray, Placement: PlacementBottom, Gap: 2, Width: 300, Height: 200, Focusable: true})
	// Centered over the flyout below the icon, it would cross the top
	// and the right edge of the work area.
	confirm, _ := testWindow(t, WindowOptions{Parent: panel, Modal: true, Width: 500, Height: 300})
	if got := confirm.Bounds(); got != (Rectangle{X: 1440 - 500, Y: 25, Width: 500, Height: 300}) {
		t.Errorf("modal window of a tray's flyout at %+v, want in the work area", got)
	}
	panel.Close()
	if !confirm.IsDestroyed() {
		t.Error("closing the tray's flyout left its modal window")
	}
}

func TestTrayID(t *testing.T) {
	before := len(fb.TrayIDs())
	for _, id := range []string{"cpu", "", "memory"} {
		tray, err := NewTray(TrayOptions{ID: id})
		if err != nil {
			t.Fatal(err)
		}
		defer tray.Destroy()
	}
	if got := fb.TrayIDs()[before:]; !slices.Equal(got, []string{"cpu", "memory"}) {
		t.Errorf("the icons were named %q", got)
	}
}

func TestTrayMonospacedTitle(t *testing.T) {
	before := fb.MonospacedTrayTitles()
	for _, mono := range []bool{false, true, false} {
		tray, err := NewTray(TrayOptions{Title: "1.3M", MonospacedTitle: mono})
		if err != nil {
			t.Fatal(err)
		}
		defer tray.Destroy()
	}
	if got := fb.MonospacedTrayTitles() - before; got != 1 {
		t.Errorf("%d titles of 3 were monospaced, want 1", got)
	}
}

func TestTrayDark(t *testing.T) {
	tray, err := NewTray(TrayOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer tray.Destroy()
	told := 0
	off := tray.OnAppearanceChange(func() { told++ })
	if tray.Dark() {
		t.Error("the menu bar starts dark")
	}
	fb.SetTrayDark(true)
	if !tray.Dark() || told != 1 {
		t.Errorf("turned dark: Dark %v, told %d times", tray.Dark(), told)
	}
	fb.SetTrayDark(true)
	if told != 1 {
		t.Errorf("told %d times of no change", told)
	}
	off()
	fb.SetTrayDark(false)
	if tray.Dark() || told != 1 {
		t.Errorf("turned light: Dark %v, told %d times after off", tray.Dark(), told)
	}
}
