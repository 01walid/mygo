package ui

import (
	"math"
	"slices"

	"github.com/egoist/mygo/internal/gpu"
	"github.com/egoist/mygo/internal/raster"
	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/style"
)

// What package ui/shader paints with: shaders' effects (scene.Effect)
// that the renderers draw, with the uniforms and images they read. Apps
// that draw no shader link none of it.

// ShaderInput is what the effect of a shader of package ui/shader reads:
// the words of its uniforms' lanes, the words a wide gamut reads in their
// place (nil when the same), from EffectWords, and up to four bitmaps
// (nil for none).
type ShaderInput struct {
	Uniforms, WideUniforms []uint32
	Images                 [4]*Bitmap
	// Blur, for a shader reading its backdrop, is the standard deviation
	// of the backdrop's blur, in pixels.
	Blur float32
}

// EffectBackdrop is where the backdrop of an effect lies (Painter.
// EffectBackdrop), as the renderers capture it: ToFrame maps a point in
// DIPs from a corner to the frame's pixels (x' = ToFrame[0]·(x, y, 1), y'
// = ToFrame[1]·(x, y, 1)); the texels start at Origin, in the frame's
// pixels, each Down pixels across, W×H of them.
type EffectBackdrop struct {
	ToFrame [2][3]float32
	Origin  [2]float32
	Down    float32
	W, H    int
}

// EffectColor returns c as a parameter of an effect: straight RGBA from 0
// to 1, its sRGB value, and wide, its color in a wide gamut (the same: the
// window draws sRGB).
func (p *Painter) EffectColor(c style.Color) (srgb, wide [4]float32) {
	c = p.e.theme.Resolve(c)
	srgb = [4]float32{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255, float32(c.A) / 255}
	return srgb, srgb
}

// EffectBackdrop returns where the backdrop of an effect over r, in DIPs,
// blurred by blur pixels, lies, its points from inset, in pixels from the
// corner of r on the pixel grid: what the renderers read for it.
func (p *Painter) EffectBackdrop(r Rect, blur float32, inset Point) EffectBackdrop {
	rect := p.snap(r)
	m := p.xf
	bk := scene.BackdropOf(m.Bounds(rect), blur, p.s.Width, p.s.Height)
	w, h := bk.Size()
	cx, cy := rect.X+inset.X, rect.Y+inset.Y
	a, b, c, d, x, y := float32(1), float32(0), float32(0), float32(1), float32(0), float32(0)
	if m.Set {
		a, b, c, d, x, y = m.A, m.B, m.C, m.D, m.X, m.Y
	}
	s := p.scale
	return EffectBackdrop{
		ToFrame: [2][3]float32{{a * s, c * s, a*cx + c*cy + x}, {b * s, d * s, b*cx + d*cy + y}},
		Origin:  [2]float32{float32(bk.Area.Min.X), float32(bk.Area.Min.Y)},
		Down:    float32(bk.Down),
		W:       w, H: h,
	}
}

// op returns the effect op of fx reading in.
func (in *ShaderInput) op(fx *scene.Effect) scene.EffectOp {
	op := scene.EffectOp{Effect: fx, Uniforms: in.Uniforms, WideUniforms: in.WideUniforms, Blur: in.Blur}
	for i, b := range in.Images {
		if b != nil {
			op.Images[i] = b.img
		}
	}
	return op
}

// EffectWords returns n words, zero, for the uniforms of an effect this
// frame paints (ShaderInput), which last until the frame is drawn.
func (p *Painter) EffectWords(n int) []uint32 {
	at := len(p.s.Words)
	p.s.Words = slices.Grow(p.s.Words, n)[:at+n]
	w := p.s.Words[at : at+n : at+n]
	clear(w)
	return w
}

// keepWords copies words of the last scene into this one's.
func (p *Painter) keepWords(w []uint32) []uint32 {
	if w == nil {
		return nil
	}
	n := p.EffectWords(len(w))
	copy(n, w)
	return n
}

// copyEffects and paintEffect are (*Painter).copyEffects and
// paintEffect once a view paints an effect, nil before: apps that paint
// none link none of it.
var (
	copyEffects func(p *Painter, from int, dGl int32)
	paintEffect func(p *Painter, id nodeID, st any, x, y float32) bool
)

// enableEffects links what paints effects.
func enableEffects() { copyEffects = (*Painter).copyEffects }

// copyEffects points the effect ops copied from the last scene, from
// p.s.Ops[from:], at copies of their effects in this one, their glyphs
// moved by dGl.
func (p *Painter) copyEffects(from int, dGl int32) {
	for i := from; i < len(p.s.Ops); i++ {
		op := &p.s.Ops[i]
		if op.Kind != scene.OpEffect || int(op.Start) >= len(p.prev.Effects) {
			continue
		}
		fx := p.prev.Effects[op.Start]
		fx.Uniforms, fx.WideUniforms, fx.Instances = p.keepWords(fx.Uniforms), p.keepWords(fx.WideUniforms), p.keepWords(fx.Instances)
		if fx.Glyphs != ([2]int32{}) {
			fx.Glyphs[0] += dGl
			fx.Glyphs[1] += dGl
		}
		op.Start = int32(len(p.s.Effects))
		p.s.Effects = append(p.s.Effects, fx)
	}
}

// ShaderEffect paints the rectangle r rounded by radius, in DIPs, with fx,
// the effect of a shader of package ui/shader, reading in. Only this
// module's packages make such effects.
func (p *Painter) ShaderEffect(fx *scene.Effect, r Rect, radius float32, in ShaderInput) {
	if fx == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	enableEffects()
	p.add(scene.Op{Kind: scene.OpEffect, Rect: p.snap(r), Radii: p.radii(radius), Continuous: continuousCorners,
		Start: int32(len(p.s.Effects))})
	p.s.Effects = append(p.s.Effects, in.op(fx))
}

// ShaderInstances paints quads, rectangles in DIPs each rounded by
// radius, with fx, reading in, in one op, which the GPU's renderers draw
// with one instanced draw: quad i reads stride floats of data from
// data[i*stride:], at most scene.MaxInstanceData of them. Only this
// module's packages make such effects.
func (p *Painter) ShaderInstances(fx *scene.Effect, quads []Rect, data []float32, stride int, radius float32, in ShaderInput) {
	if fx == nil || len(quads) == 0 || stride < 0 || stride > scene.MaxInstanceData || len(data) < len(quads)*stride {
		return
	}
	enableEffects()
	// The renderers' code for them, which apps drawing none leave out.
	gpu.EnableInstances()
	raster.EnableInstances()
	at := len(p.s.Words)
	n := scene.InstanceHead + stride
	words := p.EffectWords(len(quads) * n)
	var bounds scene.Rect
	for i, r := range quads {
		w := words[i*n : (i+1)*n]
		var q scene.Rect
		if r.W > 0 && r.H > 0 {
			q = p.snap(r)
		}
		for k, v := range [scene.InstanceHead]float32{q.X, q.Y, q.W, q.H, r.W, r.H} {
			w[k] = math.Float32bits(v)
		}
		for k, v := range data[i*stride : (i+1)*stride] {
			w[scene.InstanceHead+k] = math.Float32bits(v)
		}
		if q.Empty() {
			continue
		}
		if bounds.Empty() {
			bounds = q
		} else {
			x0, y0 := min(bounds.X, q.X), min(bounds.Y, q.Y)
			x1, y1 := max(bounds.X+bounds.W, q.X+q.W), max(bounds.Y+bounds.H, q.Y+q.H)
			bounds = scene.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
		}
	}
	if bounds.Empty() {
		p.s.Words = p.s.Words[:at]
		return
	}
	p.add(scene.Op{Kind: scene.OpEffect, Rect: bounds, Radii: p.radii(radius), Continuous: continuousCorners,
		Start: int32(len(p.s.Effects))})
	op := in.op(fx)
	op.Instances, op.InstanceWords = words, int32(n)
	p.s.Effects = append(p.s.Effects, op)
}

// ShaderFill paints the text and paths that fn paints with fx, the effect
// of a shader of package ui/shader, in place of their colors: each pixel
// the shader's color times the shape's coverage. box, in DIPs, is the box
// the shader fills, whose top left corner its positions start from.
// Glyphs of color, as emoji, keep their colors, and what fn paints
// besides paints as it would. Only this module's packages make such
// effects.
func (p *Painter) ShaderFill(fx *scene.Effect, box Rect, in ShaderInput, fn func()) {
	if fx == nil || fn == nil {
		return
	}
	enableEffects()
	start := len(p.s.Ops)
	fn()
	origin := p.snap(box)
	at := p.xf
	tail := append([]scene.Op(nil), p.s.Ops[start:]...)
	p.s.Ops = p.s.Ops[:start]
	for _, op := range tail {
		if op.Kind != scene.OpGlyphs || op.End <= op.Start {
			p.s.Ops = append(p.s.Ops, op)
			continue
		}
		masks := int32(len(p.s.Glyphs))
		var bounds scene.Rect
		for _, g := range p.s.Glyphs[op.Start:op.End] {
			if g.Colored {
				continue
			}
			g.Subpixel = false
			p.s.Glyphs = append(p.s.Glyphs, g)
			gb := scene.Rect{X: float32(math.Floor(float64(g.X))), Y: float32(math.Floor(float64(g.Y))), W: g.W + 1, H: g.H + 1}
			if masks == int32(len(p.s.Glyphs))-1 {
				bounds = gb
			} else {
				x0, y0 := min(bounds.X, gb.X), min(bounds.Y, gb.Y)
				x1, y1 := max(bounds.X+bounds.W, gb.X+gb.W), max(bounds.Y+bounds.H, gb.Y+gb.H)
				bounds = scene.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
			}
		}
		end := int32(len(p.s.Glyphs))
		if end == masks {
			p.s.Ops = append(p.s.Ops, op) // color only
			continue
		}
		ox, oy := origin.X, origin.Y
		if op.Transform != at {
			if inv, ok := op.Transform.Inverse(); ok {
				ox, oy = inv.Point(at.Point(ox, oy))
			}
		}
		p.s.Ops = append(p.s.Ops, scene.Op{Kind: scene.OpEffect, Rect: bounds, Transform: op.Transform,
			Start: int32(len(p.s.Effects)), Opacity: op.Opacity})
		fop := in.op(fx)
		fop.Glyphs, fop.Origin = [2]int32{masks, end}, [2]float32{ox, oy}
		p.s.Effects = append(p.s.Effects, fop)
		if end-masks < op.End-op.Start {
			c := op
			c.Start = int32(len(p.s.Glyphs))
			for _, g := range p.s.Glyphs[op.Start:op.End] {
				if g.Colored {
					p.s.Glyphs = append(p.s.Glyphs, g)
				}
			}
			c.End = int32(len(p.s.Glyphs))
			p.s.Ops = append(p.s.Ops, c)
		}
	}
}

// ShapeText lays out s in style st, wrapped at width (0 for none), for
// Painter.Text, as Context.ShapeText does.
func (p *Painter) ShapeText(s string, st Style, width float32) *text.Layout {
	return p.e.ctx.ShapeText(s, st, width)
}

// ElementEffect draws an element in place of the element as it is, from
// its content, rendered with its children into a layer of its own
// (Element.Effect): a shader of package ui/shader (shader.Effect).
type ElementEffect interface {
	// EffectMargin is how far beyond the element's box, in DIPs, the
	// effect reads its content and draws.
	EffectMargin() Point
	// PaintEffect paints the element from content, its pixels, whose
	// corner is at inset in them from the box's.
	PaintEffect(p *Painter, box Rect, content *Bitmap, inset Point)
}

// effectState is an element's effect and the layer of its content.
type effectState struct {
	fx  ElementEffect
	img *scene.Image
	bmp *Bitmap
	// What the content was last rendered for.
	x0, y0 float32
	scale  float32
	style  uint32
	theme  *Theme
	drawn  bool
}

// maxEffectLayer bounds the side of an effect's layer, in pixels.
const maxEffectLayer = 8192

// Effect draws the element through fx, from its content, as SwiftUI's
// effects do (shader.Effect): the element with its children renders into
// a layer, which fx paints, nil for none. The content renders again only
// as it changes, the element's style, its children or its size: a change
// of the effect's own, as its uniforms', with Repaint paints the effect
// alone. The element's Draw is part of its content; a drawing that
// changes belongs in a child, whose Repaint renders the content again.
func (el Element) Effect(fx ElementEffect) Element {
	if id := el.node(); id != 0 {
		e := el.c.e
		if fx == nil {
			e.x(id).fx = nil
		} else {
			enableEffects()
			paintEffect = func(p *Painter, id nodeID, st any, x, y float32) bool {
				return p.paintEffectLayer(id, st.(*effectState), x, y)
			}
			e.x(id).fx = &effectState{fx: fx}
		}
		e.mark(id, dirtyPaint)
	}
	return el
}

// paintEffect paints id at (x, y) through its effect, and reports whether
// it did: an element too large for a layer paints as it is.
func (p *Painter) paintEffectLayer(id nodeID, st *effectState, x, y float32) bool {
	e := p.e
	n := e.n(id)
	m := st.fx.EffectMargin()
	m.X, m.Y = max(m.X, 0), max(m.Y, 0)
	s := p.scale
	x0 := float32(math.Floor(float64((x - m.X) * s)))
	y0 := float32(math.Floor(float64((y - m.Y) * s)))
	x1 := float32(math.Ceil(float64((x + n.w + m.X) * s)))
	y1 := float32(math.Ceil(float64((y + n.h + m.Y) * s)))
	w, h := int(x1-x0), int(y1-y0)
	if w <= 0 || h <= 0 || w > maxEffectLayer || h > maxEffectLayer {
		return false
	}
	if !st.drawn || st.img.W != w || st.img.H != h || st.x0 != x0 || st.y0 != y0 || st.scale != s ||
		st.style != n.rstyle || st.theme != e.theme || n.dirty&(dirtyPaint<<16) != 0 {
		if st.img == nil || st.img.W != w || st.img.H != h {
			st.img = scene.NewCanvas(w, h)
			st.img.Transient = true
			st.bmp = &Bitmap{img: st.img, w: w, h: h}
		}
		ls := st.img.Scene
		ls.Reset(w, h, scene.Color{})
		ls.Scale = s
		ls.MaskAtlas, ls.ColorAtlas, ls.Text = p.s.MaskAtlas, p.s.ColorAtlas, p.s.Text
		sp := &Painter{e: e, s: ls, prev: ls, scale: s, opacity: 1, clip: unbounded, xf: scene.Translation(-x0, -y0), layerOf: id}
		sp.self(id, x, y, [3]int32{}, [3]int32{}, false)
		st.img.Changed()
		p.s.Canvases = append(p.s.Canvases, st.img)
		st.x0, st.y0, st.scale, st.style, st.theme, st.drawn = x0, y0, s, n.rstyle, e.theme, true
	}
	box := Rect{x, y, n.w, n.h}
	saved, savedClip := p.xf, p.clip
	if m, ok := e.matrixOf(id, box); ok {
		// The effect over the element as posed.
		p.xf = p.xf.Mul(m.Pixels(s))
		p.clip = unbounded
	}
	st.fx.PaintEffect(p, box, st.bmp, Point{x*s - x0, y*s - y0})
	p.xf, p.clip = saved, savedClip
	return true
}
