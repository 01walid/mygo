package ui

import (
	"testing"
	"time"
)

func TestWindowHostFrameTimeStepsByHostClock(t *testing.T) {
	var h windowHost
	base := time.Unix(1000, 0)
	step := 1.0 / 120.0

	// First frame anchors at now.
	t0 := h.frameTime(10.0, base)
	if !t0.Equal(base) {
		t.Fatalf("t0 = %v, want %v", t0, base)
	}

	// Second frame wakes up 2 ms late on the CPU, but the display link
	// timestamp advanced by exactly 1/120 s.
	t1 := h.frameTime(10.0+step, base.Add(10*time.Millisecond))
	want1 := base.Add(time.Duration(step * float64(time.Second)))
	if diff := t1.Sub(want1); diff < -time.Microsecond || diff > time.Microsecond {
		t.Fatalf("t1 = %v, want %v (diff %v)", t1, want1, diff)
	}

	// Third frame wakes up 2 ms early on the CPU; step stays uniform.
	t2 := h.frameTime(10.0+2*step, base.Add(14*time.Millisecond))
	want2 := base.Add(time.Duration(2 * step * float64(time.Second)))
	if diff := t2.Sub(want2); diff < -time.Microsecond || diff > time.Microsecond {
		t.Fatalf("t2 = %v, want %v (diff %v)", t2, want2, diff)
	}

	// After a 200 ms drift / pause, frameTime re-anchors to now.
	afterPause := base.Add(500 * time.Millisecond)
	t3 := h.frameTime(10.0+0.1, afterPause)
	if !t3.Equal(afterPause) {
		t.Fatalf("after pause t3 = %v, want %v", t3, afterPause)
	}
}
