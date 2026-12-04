package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// Double clicks and undo steps of text inputs go by the Tester's time
// (the count of clicks comes with the platform's press, PointerEvent.Clicks).
func TestAdvanceMovesInputTime(t *testing.T) {
	text := NewSignal("")
	doubles := 0
	tt := NewTester(func() {
		Column().Children(func() {
			TextInput(text).Label("Field")
			Box().Style(Style{Width: 50, Height: 20}).Label("Box").OnPointer(func(ev PointerEvent) {
				if ev.Kind == PointerPress && ev.Clicks == 2 {
					doubles++
				}
			})
		})
	}, 200, 100)
	tt.Click("Box")
	tt.Advance(time.Second)
	tt.Click("Box")
	if doubles != 0 {
		t.Fatalf("clicks a second apart made %d double clicks", doubles)
	}
	tt.Click("Field")
	tt.Type("a")
	tt.Advance(time.Second)
	tt.Type("b")
	tt.Key(Cmd, KeyZ)
	if text.Peek() != "a" {
		t.Errorf("undo left %q, want %q", text.Peek(), "a")
	}
}

// A click's handler closing the window, as a close button does where the
// window closes at once (GTK), closes it as the event ends, not under the
// nodes the event goes on to walk, and no frame follows.
func TestCloseWhileBuilding(t *testing.T) {
	var tt *Tester
	closed, draws := false, 0
	tt = NewTester(func() {
		Column().Style(Style{Align: style.Start}).Children(func() {
			Button("Close").OnClick(func() {
				tt.e.close()
				closed = true
			})
			Box().Style(Style{Width: 10, Height: 10}).Draw(func(p *Painter, r Rect) {
				if closed {
					draws++
				}
			})
		})
	}, 200, 100)
	tt.Click("Close")
	if !closed || !tt.e.closed {
		t.Fatalf("clicked %v, closed %v", closed, tt.e.closed)
	}
	tt.Frame()
	if draws != 0 {
		t.Errorf("painted %d times after the window closed", draws)
	}
}
