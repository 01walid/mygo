package ui

import (
	"testing"
	"time"
)

// TestOffFrameTransitionCapsFirstStep verifies that a transition started
// outside a frame (such as router.Push from a pointer-up handler while the
// display link is idle) caps its first-frame step to one refresh period
// rather than jumping ahead by the full wake/build delay.
func TestOffFrameTransitionCapsFirstStep(t *testing.T) {
	r := NewRouter("/notes")
	r.Transition = PageSlide
	r.Animation = &Animation{Duration: 300 * time.Millisecond, Ease: Linear}
	tt := transitionTester(r)

	// Push outside a frame, then simulate a 60 ms idle-wake + page-setup gap
	// before Frame 1 renders (3.6 frames at 60 Hz).
	r.Push("/notes/1")
	tt.frameAt(tt.now.Add(60 * time.Millisecond))

	// First frame should advance by at most one refresh period (~16.67 ms = 22.2 px),
	// NOT 60 ms (80 px), while still bringing the incoming page onto the stage.
	x0 := shownX(tt, "Note 1")
	want0 := float32(400) * (1 - float32((time.Second/60).Seconds()/0.300))
	if diff := x0 - want0; diff < -1 || diff > 1 {
		t.Fatalf("first frame after 60 ms delay jumped: x0 = %v, want %v (±1)", x0, want0)
	}

	// Subsequent frames step smoothly from the capped start.
	step := 16 * time.Millisecond
	tt.frameAt(tt.now.Add(step))
	x1 := shownX(tt, "Note 1")
	want1 := want0 - float32(400)*float32(step.Seconds()/0.300)
	if diff := x1 - want1; diff < -1 || diff > 1 {
		t.Fatalf("frame 2 position = %v, want %v (±1)", x1, want1)
	}

	// Transition settles cleanly after remaining duration from Frame 1.
	tt.Advance(300 * time.Millisecond)
	if tt.HasText("All notes") || shownX(tt, "Note 1") != 0 {
		t.Fatalf("did not settle: texts=%q x=%v", tt.Texts(), shownX(tt, "Note 1"))
	}
}
