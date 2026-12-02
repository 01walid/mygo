package ui

import (
	"time"

	"github.com/egoist/mygo/internal/scene"
)

// What a drawing that moves needs of the painter: the frame's time, a
// frame after this one, the desktop's wish for less motion, and
// transforms of what it paints. Spinners drawn with Draw (plugins/loading)
// move this way, painting again frame after frame without running a
// binding or laying anything out.

// AnimationFrame paints the element whose Draw function paints again in
// the next frame, as a drawing that moves with Now: call it from Draw in
// every frame while the drawing moves. An element out of view is not
// painted, so it asks for none until it comes back into view.
func (p *Painter) AnimationFrame() {
	if p.at != 0 && !p.copying {
		p.e.again = append(p.e.again, p.at)
	}
}

// paintAgain marks the elements that asked for another frame.
func (e *engine) paintAgain() {
	for _, id := range e.again {
		if e.n(id).flags&flagRemoved == 0 {
			e.mark(id, dirtyPaint)
		}
	}
	e.again = e.again[:0]
}

// Now returns the time of the frame being painted.
func (p *Painter) Now() time.Time {
	if p.e.now.IsZero() {
		return p.e.clock()
	}
	return p.e.now
}

// ReduceMotion reports whether the desktop asks for less motion, where a
// drawing that moves rests.
func (p *Painter) ReduceMotion() bool { return p.e.reduceMotion }

// Matrix is a projective transform of the plane, in DIPs: (x, y) goes to
// ((A·x + C·y + X)/w, (B·x + D·y + Y)/w), where w = G·x + H·y + 1. The
// zero Matrix collapses the plane; Identity changes nothing. G and H, 0
// for affine transforms, show a plane turned in 3D in perspective.
type Matrix struct {
	A, B, C, D, X, Y, G, H float32
}

// Identity is the Matrix that changes nothing.
var Identity = Matrix{A: 1, D: 1}

// Then returns m, then n.
func (m Matrix) Then(n Matrix) Matrix {
	// n·m, as 3×3 matrices of rows (A C X), (B D Y), (G H 1), divided
	// back to a last element of 1.
	a := [9]float32{m.A, m.C, m.X, m.B, m.D, m.Y, m.G, m.H, 1}
	b := [9]float32{n.A, n.C, n.X, n.B, n.D, n.Y, n.G, n.H, 1}
	var r [9]float32
	for i := range 3 {
		for j := range 3 {
			r[3*i+j] = b[3*i]*a[j] + b[3*i+1]*a[3+j] + b[3*i+2]*a[6+j]
		}
	}
	k := r[8]
	if k == 0 {
		return Matrix{}
	}
	return Matrix{A: r[0] / k, C: r[1] / k, X: r[2] / k, B: r[3] / k, D: r[4] / k, Y: r[5] / k, G: r[6] / k, H: r[7] / k}
}

// scene returns m in device pixels, at scale pixels a DIP.
func (m Matrix) scene(scale float32) scene.Affine {
	return scene.Projective(m.A, m.B, m.C, m.D, m.X*scale, m.Y*scale, m.G/scale, m.H/scale)
}

// Transform paints what fn paints through m, as an element's Pose moves
// what it paints: fills, borders, texts, paths and images. Rectangles keep
// their edges on whole pixels before they are transformed.
func (p *Painter) Transform(m Matrix, fn func()) {
	xf, clip := p.xf, p.clip
	t := m.scene(p.scale)
	if !t.Set {
		t = scene.Affine{A: 1, D: 1, Set: true}
	}
	p.xf = p.xf.Mul(t)
	p.clip = unbounded
	defer func() { p.xf, p.clip = xf, clip }()
	fn()
}
