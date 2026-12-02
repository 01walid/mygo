package ui

import (
	"math"

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/style"
)

// GradientStop is a color of a gradient and its place along it, from 0 to
// 1, as CSS's color stops are. A gradient takes 32 stops at most.
type GradientStop struct {
	Color style.Color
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

// LinearGradient blends colors along a line across a path's bounds, as
// CSS's linear-gradient does: two, From and To, or as many as its Stops.
//
//	p.FillPathGradient(&path, ui.LinearGradient{From: blue, To: yellow, Angle: 90, Oklab: true})
type LinearGradient struct {
	From, To style.Color
	// Angle is the direction of the line, in degrees clockwise from
	// upwards: 180 goes from top to bottom, 90 from left to right.
	Angle float32
	// Start and End place From and To along the line, from 0 to 1: the
	// colors are solid before Start and after End. Both 0 mean 0 and 1.
	Start, End float32
	// Oklab mixes the colors in the Oklab color space, whose midpoints
	// keep the colors' lightness and saturation, instead of in sRGB, as
	// CSS's "in oklab" does.
	Oklab bool
	// Stops, unless empty, are the gradient's colors in place of From and
	// To (and Start and End), at their places along the line from 0 to 1,
	// in order.
	Stops []GradientStop
}

// FillPathGradient fills a path, by its FillRule, with a linear gradient
// across its bounds.
func (p *Painter) FillPathGradient(path *Path, g LinearGradient) {
	f := &p.e.pathState().flat
	path.flatten(f, p.scale)
	p.linearPaint = &g
	p.drawPath(f, 0, style.RGB(255, 255, 255))
	p.linearPaint = nil
}

// StrokePathGradient draws the outline of a path, as StrokePath does, in a
// linear gradient across its bounds.
func (p *Painter) StrokePathGradient(path *Path, width float32, g LinearGradient) {
	f := &p.e.pathState().flat
	path.flatten(f, p.scale)
	p.linearPaint = &g
	p.drawPath(f, width*p.scale, style.RGB(255, 255, 255).Alpha(f.capFade(width*p.scale)))
	p.linearPaint = nil
}

// linear sets the paint of op to g, along a line across its rectangle.
func (p *Painter) linear(op *scene.Op, g LinearGradient) {
	// CSS angles: 0deg points up, 90deg right.
	a := float64(g.Angle) * math.Pi / 180
	dx, dy := float32(math.Sin(a)), float32(-math.Cos(a))
	half := (abs32(op.Rect.W*dx) + abs32(op.Rect.H*dy)) / 2
	cx, cy := op.Rect.X+op.Rect.W/2, op.Rect.Y+op.Rect.H/2
	x0, y0, x1, y1 := cx-dx*half, cy-dy*half, cx+dx*half, cy+dy*half
	if len(g.Stops) > 0 {
		op.Paint = scene.PaintLinearStops
		if g.Oklab {
			op.Paint = scene.PaintLinearStopsOklab
		}
		if half < 0.25 {
			x1, y1 = x0+dx*0.5, y0+dy*0.5
		}
		op.Gradient, op.Stops = [4]float32{x0, y0, x1, y1}, p.stops(g.Stops)
		return
	}
	start, end := g.Start, g.End
	if start == 0 && end == 0 {
		end = 1
	}
	op.Paint = scene.PaintLinear
	if g.Oklab {
		op.Paint = scene.PaintOklab
	}
	op.Color, op.Color2 = sceneColor(p.e.theme.Resolve(g.From)), sceneColor(p.e.theme.Resolve(g.To))
	sx, sy := x0+(x1-x0)*start, y0+(y1-y0)*start
	ex, ey := x0+(x1-x0)*end, y0+(y1-y0)*end
	if end-start < 0.5/max(2*half, 1) {
		// Stops at one place: a hard edge, half a pixel wide.
		ex, ey = sx+dx*0.5, sy+dy*0.5
	}
	op.Gradient = [4]float32{sx, sy, ex, ey}
}

// FillPathConicGradient fills a path, by its FillRule, with a conic
// gradient around its bounds.
func (p *Painter) FillPathConicGradient(path *Path, g ConicGradient) {
	f := &p.e.pathState().flat
	path.flatten(f, p.scale)
	p.conicPaint = &g
	p.drawPath(f, 0, style.RGB(255, 255, 255))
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
		p.s.Stops = append(p.s.Stops, scene.Stop{Color: sceneColor(p.e.theme.Resolve(st.Color)), At: at})
	}
	return [2]int32{a, int32(len(p.s.Stops))}
}
