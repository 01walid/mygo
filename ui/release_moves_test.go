package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// TestReleaseAwayMovesThePress checks that a release away from where the
// pointer last moved, with no moves between, as macOS sends a press and
// release of synthesized input or one whose moves it coalesced, ends the
// press there: text is selected from the press to the release.
func TestReleaseAwayMovesThePress(t *testing.T) {
	tt := NewTester(func() {
		Column().Selectable().Style(Style{Width: style.Fill, Height: style.Fill, Padding: style.Pad(20), Gap: 20}).Children(func() {
			Text("First paragraph.").Style(Style{Height: 30})
			Text("Second paragraph.").Style(Style{Height: 30})
		})
	}, 400, 200)
	tt.Press(Point{20, 28}, 0)
	tt.Release(Point{380, 78}) // no move before it
	tt.Command("copy")
	if got, want := tt.Clipboard(), "First paragraph.\nSecond paragraph."; got != want {
		t.Fatalf("copied %q, want %q", got, want)
	}
}
