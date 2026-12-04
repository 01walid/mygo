package ui

import "time"

// wheelDuration is how long a notch of a mouse wheel scrolls: along a
// short ease out, as browsers scroll them, rather than the whole notch at
// once.
const wheelDuration = 150 * time.Millisecond

// wheelGlide is the notches of a wheel on their way through a scroll
// container: it scrolls dx, dy in all from start, along an ease out, and
// has scrolled doneX, doneY so far. It moves the content by what it went
// since the last frame, so that what moves the content meanwhile, as a
// list measuring its rows, does not throw it off.
type wheelGlide struct {
	id           nodeID
	gen          uint32
	start        time.Time
	dx, dy       float32
	doneX, doneY float32
}

// wheelScroll scrolls container id by a notch of dx, dy smoothly, on top
// of what notches on their way there have left to go.
func (e *engine) wheelScroll(id nodeID, dx, dy float32) {
	// It takes over from a scroll on its way (ScrollTo, ScrollIntoView),
	// as the content scrolled by the wheel at once does (scrollBy).
	e.stopScroll(id)
	now := e.clock()
	for i := range e.wheels {
		g := &e.wheels[i]
		if g.id != id || g.gen != e.n(id).gen {
			continue
		}
		// What is left of it, and the notch; reversed, it turns at once.
		lx, ly := g.dx-g.doneX, g.dy-g.doneY
		if lx*dx < 0 {
			lx = 0
		}
		if ly*dy < 0 {
			ly = 0
		}
		*g = wheelGlide{id: id, gen: g.gen, start: now, dx: lx + dx, dy: ly + dy}
		e.wake()
		return
	}
	e.wheels = append(e.wheels, wheelGlide{id: id, gen: e.n(id).gen, start: now, dx: dx, dy: dy})
	e.wake()
}

// glideWheels moves the containers that notches of a wheel scroll to the
// frame's time.
func (e *engine) glideWheels(now time.Time) {
	kept := e.wheels[:0]
	for _, g := range e.wheels {
		if !e.alive(g.id, g.gen) {
			continue
		}
		f := float32(1)
		if el := now.Sub(g.start); el < wheelDuration {
			f = float32(el) / float32(wheelDuration)
			f = 1 - (1-f)*(1-f)*(1-f)
		}
		x, y := g.dx*f, g.dy*f
		ddx, ddy := x-g.doneX, y-g.doneY
		x0, y0 := e.x(g.id).scrollX, e.x(g.id).scrollY
		e.scrollBy(g.id, ddx, ddy)
		g.doneX, g.doneY = x, y
		moved := e.x(g.id).scrollX != x0 || e.x(g.id).scrollY != y0
		// It stops there, or at the end of the content.
		if f < 1 && (moved || ddx == 0 && ddy == 0) {
			kept = append(kept, g)
		}
	}
	e.wheels = kept
	if len(kept) > 0 {
		e.rehover()
	}
}
