package ui

import (
	"math"

	"github.com/egoist/mygo/internal/scene"
)

// GradientStop is a color of a gradient and its place along it, from 0 to
// 1, as CSS's color stops are. A gradient takes 32 stops at most.
type GradientStop struct {
	Color Color
	At    float32
}

// ConicGradient blends colors around a point, as CSS's conic-gradient()
// does: its stops at their places around a turn, clockwise from its
// angle.
type ConicGradient struct {
	Stops []GradientStop
	// Center is the point the colors turn around, in fractions of the
	// bounds' width and height from their top left corner; the zero Point
	// is their middle.
	Center Point
	// Angle is where the turn starts, in degrees clockwise from upwards,
	// as CSS's "from".
	Angle float32
	// Oklab mixes the colors in the Oklab color space.
	Oklab bool
}

// FillPathConicGradient fills a path, by its FillRule, with a conic
// gradient around its bounds.
func (p *Painter) FillPathConicGradient(path *Path, g ConicGradient) {
	f := &p.e.pathState().flat
	path.flatten(f, p.scale)
	p.conicPaint = &g
	p.drawPath(f, 0, RGB(255, 255, 255))
	p.conicPaint = nil
}

// conic sets the paint of op to g, around a point of its rectangle.
func (p *Painter) conic(op *scene.Op, g ConicGradient) {
	c := g.Center
	if c == (Point{}) {
		c = Point{0.5, 0.5}
	}
	op.Paint = scene.PaintConic
	if g.Oklab {
		op.Paint = scene.PaintConicOklab
	}
	op.Gradient = [4]float32{op.Rect.X + op.Rect.W*c.X, op.Rect.Y + op.Rect.H*c.Y, g.Angle * math.Pi / 180, 0}
	op.Stops = p.stops(g.Stops)
}

// stops adds a gradient's stops to the scene, at most scene.MaxStops of
// them, in order, and returns where they are (scene.Op.Stops).
func (p *Painter) stops(stops []GradientStop) [2]int32 {
	a := int32(len(p.s.Stops))
	last := float32(math.Inf(-1))
	for i, st := range stops {
		if i == scene.MaxStops {
			break
		}
		at := max(st.At, last) // in order, as CSS puts them
		last = at
		p.s.Stops = append(p.s.Stops, scene.Stop{Color: st.Color.resolve(p.e.theme).scene(), At: at})
	}
	return [2]int32{a, int32(len(p.s.Stops))}
}
