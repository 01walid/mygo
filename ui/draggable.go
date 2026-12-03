package ui

import (
	"math"
	"time"

	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
)

// DraggableOptions are how an element that the pointer drags moves
// (Element.Draggable), and where it comes to rest once let go.
type DraggableOptions struct {
	// Axis is the direction the element moves in: s.Horizontal,
	// s.Vertical, or, when zero, both.
	Axis style.Direction
	// Bounds, if set, holds the element's offset within it at rest: from
	// X to X+W across, and from Y to Y+H down. The pointer drags the
	// element past them less and less far, as iOS holds content pulled
	// past its edges (Rubberband), and it goes back within them once let
	// go; Rigid stops it at them.
	Bounds *Rect
	Rigid  bool
	// Snap, if set, chooses where the element comes to rest once let go,
	// from where the throw would carry it (Project, held within Bounds):
	// as the nearest of a sheet's heights or of a pager's pages (Nearest).
	// Without Snap, the element rests where the pointer lets it go.
	Snap func(Point) Point
	// Animation is how the element goes to rest, and to an offset the app
	// sets: Smooth's spring when zero. A spring starts at the pointer's
	// velocity as it lets go.
	Animation Animation
	// Dragging, if set, follows whether the pointer drags the element,
	// as to lift it as it does.
	Dragging *Signal[bool]
	// OnDragEnd runs as the pointer lets the element go, with the
	// pointer's velocity then, in DIPs per second along the element's
	// axes: where the throw goes (Project).
	OnDragEnd func(velocity Point)
}

// Nearest returns a Snap (DraggableOptions) that chooses the nearest of
// points, as the heights a sheet rests at:
//
//	Snap: ui.Nearest(ui.Point{}, ui.Point{Y: 200}, ui.Point{Y: 400}),
func Nearest(points ...Point) func(Point) Point {
	if len(points) == 0 {
		panic("ui: Nearest needs points")
	}
	points = append([]Point(nil), points...)
	return func(p Point) Point {
		best, far := points[0], float32(math.Inf(1))
		for _, q := range points {
			dx, dy := q.X-p.X, q.Y-p.Y
			if d := dx*dx + dy*dy; d < far {
				best, far = q, d
			}
		}
		return best
	}
}

// Rubberband returns value held within lo and hi as iOS holds content
// pulled past its edges: past them, it goes less and less far, over
// dimension, the size of what is pulled.
func Rubberband(value, lo, hi, dimension float32) float32 {
	band := func(over float32) float32 {
		if dimension <= 0 {
			return 0
		}
		const c = 0.55
		return (1 - 1/(over*c/dimension+1)) * dimension
	}
	switch {
	case value < lo:
		return lo - band(lo-value)
	case value > hi:
		return hi + band(value-hi)
	}
	return value
}

// Project returns where a value going at velocity, in its units per
// second, comes to rest as iOS's scroll views slow down: where a fling
// would carry it, to choose where it lands, as a page of a pager.
func Project(value, velocity float32) float32 {
	const rate = 0.998 // kept of the velocity each millisecond
	return value + velocity/1000*rate/(1-rate)
}

// dragSlop is how far the pointer moves before it drags.
const dragSlop = 3

// maxFling is the fastest a throw goes, in DIPs per second.
const maxFling = 8000

// dragState is an element that the pointer drags (Draggable).
type dragState struct {
	o DraggableOptions
	// set sets the offset: a func, not the signal, so that apps without
	// Draggable keep no *Signal[Point] in the engine's types.
	set func(Point)
	// x, y is where it shows from its place; rest where it comes to rest.
	x, y float32
	rest Point
	// The press: where it started in the parent's axes, the offset then,
	// whether it drags, and the pointer's last moves, for its velocity.
	pressed, dragging bool
	from, start       Point
	samples           [4]dragSample
	n                 int
}

type dragSample struct {
	at time.Time
	p  Point
}

// Draggable lets the pointer move the element from its place in the
// layout by offset, and returns the element. As the pointer drags it,
// the element follows the pointer, along its parent's axes, and offset
// with it; once the pointer lets go, offset is where the element comes to
// rest, as o says, and it goes there. Setting offset moves the element
// there as well, as o.Animation says. A nil offset is kept in the element.
//
// A drag moves the element by a pose, laying nothing out: each move of the
// pointer runs the element's own binding of offset and those of the app
// that read it, and the element goes to rest in frames that only paint. A
// press that drags it is no click; a press catches it as it moves. While
// the desktop asks for less motion, it goes to rest at once. Draggable
// takes the element's OnPointer.
//
//	ui.Box().Style(sheet).Draggable(offset, ui.DraggableOptions{
//		Axis:   s.Vertical,
//		Bounds: &ui.Rect{H: 400},
//		Snap:   ui.Nearest(ui.Point{}, ui.Point{Y: 200}, ui.Point{Y: 400}),
//	})
func (el Element) Draggable(offset *Signal[Point], o DraggableOptions) Element {
	id := el.node()
	if id == 0 {
		return el
	}
	if b := o.Bounds; b != nil && (b.W < 0 || b.H < 0) {
		panic("ui: Draggable's Bounds must not have a negative size")
	}
	if o.Animation.Duration == 0 {
		o.Animation.Spring.physics() // panics now for invalid options
	}
	e := el.c.e
	if e.motion == nil {
		e.motion = motionCode{}
	}
	if offset == nil {
		offset = NewSignal(Point{})
	}
	d := &dragState{o: o, set: offset.Set}
	m := e.motionOf(id)
	m.drag = d
	n := e.n(id)
	n.flags |= flagClickable | flagPosed
	e.x(id).onPointer = func(ev PointerEvent) { e.dragPointer(id, d, ev) }
	reactive.Bind(offset.Get, func(p Point) {
		if d.dragging || p == d.rest {
			return
		}
		e.dragTo(id, d, p, Point{})
	})
	return el
}

// dragPointer follows the pointer's press of id, which d drags.
func (e *engine) dragPointer(id nodeID, d *dragState, ev PointerEvent) {
	if ev.Button != 0 {
		return
	}
	p := e.dragSpace(id, ev.Window)
	now := e.clock()
	switch ev.Kind {
	case PointerPress:
		// A press catches it where it shows.
		m := e.ext[id].motion
		m.tracks[propDrag] = nil
		d.pressed, d.dragging = true, false
		d.from, d.start = p, Point{d.x, d.y}
		d.n = 0
		d.sample(now, p)
	case PointerMove:
		if !d.pressed {
			return
		}
		dx, dy := p.X-d.from.X, p.Y-d.from.Y
		if !d.dragging {
			if dx*dx+dy*dy < dragSlop*dragSlop {
				return
			}
			d.dragging = true
			if d.o.Dragging != nil {
				d.o.Dragging.Set(true)
			}
		}
		e.pressTaken = true
		d.sample(now, p)
		at := d.band(e, id, Point{d.start.X + dx, d.start.Y + dy})
		d.show(e, id, at)
		d.rest = at
		d.set(at)
	case PointerRelease, PointerCancel:
		if !d.pressed {
			return
		}
		d.pressed = false
		if !d.dragging {
			return
		}
		d.dragging = false
		if d.o.Dragging != nil {
			d.o.Dragging.Set(false)
		}
		var v Point
		if ev.Kind == PointerRelease {
			d.sample(now, p)
			v = d.velocity()
		}
		shown := Point{d.x, d.y}
		to := d.clamp(shown)
		if ev.Kind == PointerCancel {
			to = d.start
		} else if d.o.Snap != nil {
			to = d.axes(d.o.Snap(d.clamp(Point{Project(shown.X, v.X), Project(shown.Y, v.Y)})), shown)
		}
		if d.o.OnDragEnd != nil {
			d.o.OnDragEnd(v)
		}
		e.dragTo(id, d, to, v)
		d.set(to)
	}
}

// dragSpace maps p, a point of the window, into the axes id's offset
// moves it along: its parent's.
func (e *engine) dragSpace(id nodeID, p Point) Point {
	if parent := e.n(id).parent; parent != 0 {
		return e.unpose(parent, p)
	}
	return p
}

// sample notes where the pointer is at.
func (d *dragState) sample(at time.Time, p Point) {
	if d.n == len(d.samples) {
		copy(d.samples[:], d.samples[1:])
		d.n--
	}
	d.samples[d.n] = dragSample{at, p}
	d.n++
}

// velocity returns how fast the pointer went over its last moves, in
// DIPs per second, along the axes the element moves, none if it rested
// a moment before it let go.
func (d *dragState) velocity() Point {
	if d.n < 2 {
		return Point{}
	}
	last := d.samples[d.n-1]
	first := d.samples[0]
	for i := d.n - 2; i >= 0; i-- {
		if last.at.Sub(d.samples[i].at) > 100*time.Millisecond {
			break
		}
		first = d.samples[i]
	}
	dt := last.at.Sub(first.at).Seconds()
	if dt <= 0 {
		return Point{}
	}
	v := Point{float32(float64(last.p.X-first.p.X) / dt), float32(float64(last.p.Y-first.p.Y) / dt)}
	if s := math.Hypot(float64(v.X), float64(v.Y)); s > maxFling {
		k := float32(maxFling / s)
		v = Point{v.X * k, v.Y * k}
	}
	return d.axes(v, Point{})
}

// axes keeps p along the axes the element moves, and what along the
// others.
func (d *dragState) axes(p, other Point) Point {
	switch d.o.Axis {
	case style.Horizontal:
		p.Y = other.Y
	case style.Vertical:
		p.X = other.X
	}
	return p
}

// band holds p within the bounds, as a rubber band does, or stops it at
// them.
func (d *dragState) band(e *engine, id nodeID, p Point) Point {
	p = d.axes(p, d.start)
	b := d.o.Bounds
	if b == nil {
		return p
	}
	if d.o.Rigid {
		return d.clamp(p)
	}
	w, h := e.n(id).w, e.n(id).h
	if parent := e.n(id).parent; parent != 0 {
		w, h = e.n(parent).w, e.n(parent).h
	}
	return Point{Rubberband(p.X, b.X, b.X+b.W, w), Rubberband(p.Y, b.Y, b.Y+b.H, h)}
}

// clamp holds p within the bounds.
func (d *dragState) clamp(p Point) Point {
	if b := d.o.Bounds; b != nil {
		p.X = min(max(p.X, b.X), b.X+b.W)
		p.Y = min(max(p.Y, b.Y), b.Y+b.H)
	}
	return p
}

// show shows id at p from its place.
func (d *dragState) show(e *engine, id nodeID, p Point) {
	if d.x == p.X && d.y == p.Y {
		return
	}
	d.x, d.y = p.X, p.Y
	e.moved++
	e.markTree(id, dirtyPaint)
}

// dragTo sends id to rest at p, going at v.
func (e *engine) dragTo(id nodeID, d *dragState, p, v Point) {
	d.rest = p
	m := e.motionOf(id)
	if e.reduceMotion || e.instant || e.n(id).flags&flagRemoved != 0 || !e.n(id).laid {
		m.tracks[propDrag] = nil
		d.show(e, id, p)
		return
	}
	now := e.clock()
	t := m.tracks[propDrag]
	if t == nil {
		t = &track{}
		t.jump([]float64{float64(d.x), float64(d.y)}, now)
		m.tracks[propDrag] = t
	}
	t.velocity[0], t.velocity[1] = float64(v.X), float64(v.Y)
	t.to([]float64{float64(p.X), float64(p.Y)}, d.o.Animation, now)
	e.startMoving(id, m)
}
