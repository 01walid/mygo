package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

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
