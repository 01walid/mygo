package ui

import "github.com/egoist/mygo/internal/platform"

// FingerDown puts a finger on a touch screen at p; FingerMove moves it and
// FingerUp lifts it: a press that moves pans what scrolls under it, and
// lifted as it moves it flings it on, which advancing the clock (Advance)
// shows. The window follows fingers from the first, as a phone's does.
func (t *Tester) FingerDown(p Point) {
	t.e.enableTouch()
	t.send(platform.SurfaceEvent{Kind: platform.PointerMove, X: float64(p.X), Y: float64(p.Y), Touch: true})
	t.send(platform.SurfaceEvent{Kind: platform.PointerDown, X: float64(p.X), Y: float64(p.Y), Clicks: 1, Touch: true})
}

// FingerMove moves the finger on the screen to p.
func (t *Tester) FingerMove(p Point) {
	t.send(platform.SurfaceEvent{Kind: platform.PointerMove, X: float64(p.X), Y: float64(p.Y), Touch: true})
}

// FingerUp lifts the finger at p.
func (t *Tester) FingerUp(p Point) {
	t.send(platform.SurfaceEvent{Kind: platform.PointerUp, X: float64(p.X), Y: float64(p.Y), Clicks: 1, Touch: true})
	t.send(platform.SurfaceEvent{Kind: platform.PointerLeave, Touch: true})
}

// FingerCancel ends the finger as the system does when it takes it away:
// as a system gesture starts, or a call comes.
func (t *Tester) FingerCancel() {
	t.send(platform.SurfaceEvent{Kind: platform.PointerCancel, Touch: true, Canceled: true})
	t.send(platform.SurfaceEvent{Kind: platform.PointerLeave, Touch: true})
}

// SetInsets sets how far in from each edge the window is covered, in
// DIPs, as a phone's bars, cutout and keyboard cover its screen: the view
// lays out inside them.
func (t *Tester) SetInsets(top, right, bottom, left float32) {
	t.e.enableTouch()
	t.e.setInsets(platform.Insets{Top: float64(top), Right: float64(right), Bottom: float64(bottom), Left: float64(left)})
	t.Frame()
}

// Animating reports whether fingers left something moving, or anything
// else animates: the window asks for frames until it stops.
func (t *Tester) FingersMoving() bool { return t.e.fingersMove }
