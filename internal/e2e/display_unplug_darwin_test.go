//go:build darwin && !ios

package e2e

import (
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/darwin"
	"github.com/egoist/mygo/internal/wait"
	"github.com/egoist/mygo/ui"
)

// plugDisplay plugs in a virtual display (darwin.TestAddVirtualDisplay),
// unplugged as the test ends unless the test does it (the returned
// function), and returns it as package mygo has it.
func plugDisplay(t *testing.T) (mygo.Display, func()) {
	t.Helper()
	var (
		id     uint32
		unplug func()
		err    error
	)
	mygo.RunOnMain(func() { id, unplug, err = darwin.TestAddVirtualDisplay(1280, 800) })
	if err != nil {
		t.Skipf("no virtual display: %v", err)
	}
	var once atomic.Bool
	done := func() {
		if once.CompareAndSwap(false, true) {
			mygo.RunOnMain(unplug)
		}
	}
	t.Cleanup(done)
	var display mygo.Display
	eventually(t, "the virtual display plugged in", func() bool {
		for _, d := range mygo.Screen.Displays() {
			if d.ID == int64(id) {
				display = d
				return true
			}
		}
		return false
	})
	return display, done
}

// TestFramesGoOnAfterDisplayUnplugged moves a window of native UI that
// draws a frame at each refresh, its display link running, to a display
// that is then unplugged, as an external display's cable is, and plugged
// in again, the window moved back onto it: the window still draws (#3393).
func TestFramesGoOnAfterDisplayUnplugged(t *testing.T) {
	var frames atomic.Int64
	w := newWindow(t, mygo.WindowOptions{Title: "Display unplugged", Width: 320, Height: 240, Content: ui.View(func() {
		ui.Box().Style(whiteFill).Draw(func(p *ui.Painter, _ ui.Rect) {
			frames.Add(1)
			p.AnimationFrame()
		})
	})})
	waitOnScreen(w)

	framesGoOn := func(what string) {
		t.Helper()
		n := frames.Load()
		if !wait.Poll(func() bool { return frames.Load() > n+30 }) {
			var running, ok bool
			mygo.RunOnMain(func() { running, ok = darwin.TestSurfaceLinkRunning(w.NativeHandle()) })
			t.Fatalf("frames stopped %s: %d drawn since (display link running %v, has one %v)", what, frames.Load()-n, running, ok)
		}
	}
	moveTo := func(d mygo.Display) {
		t.Helper()
		w.SetPosition(d.Bounds.X+100, d.Bounds.Y+100)
		eventually(t, "the window on "+d.Label, func() bool { return mygo.Screen.DisplayMatching(w.Bounds()).ID == d.ID })
	}

	for i := range 2 {
		display, unplug := plugDisplay(t)
		moveTo(display)
		framesGoOn("on the virtual display")
		unplug()
		eventually(t, "the window off the unplugged display", func() bool {
			return mygo.Screen.DisplayMatching(w.Bounds()).ID != display.ID
		})
		framesGoOn("after the display was unplugged, time " + string(rune('1'+i)))
	}
}
