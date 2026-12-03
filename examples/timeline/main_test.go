package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The intro is one timeline: the tweens the view arranges add up to a
// duration it shows, it plays with the window's clock, and the controls
// hold, reverse and restart all of it together.
func TestTimelineIntro(t *testing.T) {
	s := newApp()
	tt := ui.NewTester(s.view, windowW, windowH)
	// The first frame plays the intro by its own time already.
	if !tt.HasText("16 / 870 ms") {
		t.Fatalf("the intro does not show that it lasts 870ms: %q", tt.Texts())
	}
	tt.Advance(200 * time.Millisecond)
	if tt.HasText("16 / 870 ms") {
		t.Fatalf("the intro does not play: %q", tt.Texts())
	}
	if err := tt.Click("Pause"); err != nil {
		t.Fatal(err)
	}
	held := tt.Texts()
	tt.Advance(time.Second)
	if !s.paused.Peek() || tt.Animating() || tt.FrameRequested() {
		t.Fatal("Pause did not hold the intro")
	}
	if got := tt.Texts(); got[len(got)-1] != held[len(held)-1] {
		t.Errorf("paused at %q, then %q", held[len(held)-1], got[len(got)-1])
	}
	if err := tt.Click("Play"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if s.paused.Peek() || !tt.HasText("870 / 870 ms") {
		t.Fatalf("Play did not go on to the end: %q", tt.Texts())
	}
	if err := tt.Click("Reverse"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !s.reverse.Peek() || !tt.HasText("0 / 870 ms") {
		t.Fatalf("Reverse did not play the intro back: %q", tt.Texts())
	}
	if err := tt.Click("Restart"); err != nil {
		t.Fatal(err)
	}
	// Played back from the end, by the click's frame.
	if s.runs != 1 || !tt.HasText("854 / 870 ms") {
		t.Fatalf("Restart in reverse played from %q, runs %d", tt.Texts(), s.runs)
	}
	// A frame of the intro runs the bindings of what it moves alone.
	tt.Click("Reverse")
	tt.Click("Restart")
	before := tt.Stats()
	tt.Advance(time.Second / 60)
	after := tt.Stats()
	// The bindings: the card's, its title's, three rows', the playhead's
	// text and the scrubber's two effects and its own.
	if made, bindings := after.Made-before.Made, after.Bindings-before.Bindings; made != 0 || bindings > 10 {
		t.Errorf("a frame of the intro made %d nodes and ran %d bindings", made, bindings)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once, outside any binding, at %v", u)
	}
}
