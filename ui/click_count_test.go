package ui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

// recordClicks has an element note the count of clicks of its presses,
// and of its releases in ups.
func recordClicks(downs, ups *[]int) func(PointerEvent) {
	return func(ev PointerEvent) {
		switch ev.Kind {
		case PointerPress:
			*downs = append(*downs, ev.Clicks)
		case PointerRelease:
			if ups != nil {
				*ups = append(*ups, ev.Clicks)
			}
		}
	}
}

// An element hears the count of clicks with a press and its release, and
// each button counts its own.
func TestHandlerClickCount(t *testing.T) {
	var clicks []int
	tt := NewTester(func() {
		Box().Style(Style{Width: 100, Height: 100}).OnPointer(func(ev PointerEvent) {
			if ev.Kind == PointerPress || ev.Kind == PointerRelease {
				clicks = append(clicks, ev.Clicks)
			}
		})
	}, 100, 100)
	p := Point{50, 50}
	tt.ClickCount(p, 1)
	tt.ClickCount(p, 2)
	tt.RightClickAt(p)
	tt.ClickCount(p, 1)
	if want := []int{1, 1, 2, 2, 1, 1, 1, 1}; !slices.Equal(clicks, want) {
		t.Fatalf("presses and releases heard clicks %v, want %v", clicks, want)
	}
}

// A release carries its press's count, though another button went down
// meanwhile.
func TestReleaseCarriesPressCount(t *testing.T) {
	var downs, ups []int
	tt := NewTester(func() {
		Box().Style(Style{Width: 100, Height: 100}).OnPointer(recordClicks(&downs, &ups))
	}, 100, 100)
	p := Point{50, 50}
	tt.ClickCount(p, 1)
	tt.send(platform.SurfaceEvent{Kind: platform.PointerDown, X: 50, Y: 50, Clicks: 2})
	tt.send(platform.SurfaceEvent{Kind: platform.PointerDown, X: 50, Y: 50, Button: 1, Clicks: 1})
	tt.send(platform.SurfaceEvent{Kind: platform.PointerUp, X: 50, Y: 50})
	if want := []int{1, 2}; !slices.Equal(ups, want) {
		t.Fatalf("releases heard clicks %v, want %v", ups, want)
	}
}
