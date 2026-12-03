package ui

import (
	"math"
	"runtime"

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/style"
)

// continuousCorners curves rounded corners as Apple does, on macOS.
const continuousCorners = runtime.GOOS == "darwin"

// paint builds the frame's scene. A node whose subtree did not change,
// painted where it was, copies what it painted in the last scene; the
// others paint anew. The renderers then draw only where the scenes differ.
func (e *engine) paint() {
	cur, prev := e.cur, e.prev
	s := e.scale
	pw, ph := int(math.Ceil(float64(e.width*s))), int(math.Ceil(float64(e.height*s)))
	gens := [2]uint64{e.text.MaskAtlas.Generation(), e.text.ColorAtlas.Generation()}
	reuse := prev.Width == pw && prev.Height == ph && prev.Scale == s && gens == e.textGen && e.theme0 == e.theme
	// A window whose system does not round its corners (Windows 10,
	// Linux) cuts its frames to the radius here (surface.Conn.ContentCorners),
	// through a clip that both the raster and the GPU renderers antialias:
	// what the frame draws outside the corners shows neither way, and the
	// frames clear to nothing beyond them. A change of the radius, as the
	// window maximizes, paints everything anew.
	var corner float32
	if e.corners != nil {
		corner = float32(e.corners())
		if 2*corner*s > float32(min(pw, ph)) {
			corner = 0
		}
	}
	if corner != e.cornerR {
		e.cornerR = corner
		reuse = false
	}
	e.text.BeginFrame()
	for try := 0; ; try++ {
		cur.Reset(pw, ph, scene.Color{})
		cur.Scale = s
		cur.MaskAtlas, cur.ColorAtlas = e.text.MaskAtlas, e.text.ColorAtlas
		cur.Text = e.text.TextParams()
		bg := e.theme.Resolve(e.paintStyle(e.root).Background)
		if bg.A == 255 && corner == 0 {
			cur.Background = sceneColor(bg)
		}
		if corner > 0 {
			cur.Ops = append(cur.Ops, scene.Op{Kind: scene.OpPushClip, Rect: scene.Rect{W: float32(pw), H: float32(ph)}, Radii: scene.Uniform(corner * s)})
		}
		e.painter = Painter{e: e, s: cur, prev: prev, scale: s, opacity: 1, reuse: reuse,
			clip: Rect{0, 0, e.width, e.height}}
		e.painter.node(e.root, 0, 0, [3]int32{}, [3]int32{}, true)
		// The layers above, each from where it starts in the scenes.
		for _, l := range e.layers {
			var saved Stats
			if inspectorBuilt {
				saved = e.stats
			}
			e.painter.node(l.root, 0, 0, [3]int32{}, [3]int32{}, true)
			if inspectorBuilt && l.flags&layerUncounted != 0 {
				e.stats = saved
			}
		}
		if e.gesture != nil {
			// The copy of what a drag carries, under the pointer.
			e.gesture.paint(&e.painter)
		}
		if e.touch != nil {
			// A text's handles, over all of it.
			e.touch.paintTop(&e.painter)
		}
		if corner > 0 {
			cur.Ops = append(cur.Ops, scene.Op{Kind: scene.OpPopClip})
		}
		if try == 2 || !e.text.Full() {
			break
		}
		// The glyph atlas filled up: make room, and paint everything again.
		e.text.MakeRoom()
		reuse = false
	}
	e.text.EndFrame()
	e.textGen = [2]uint64{e.text.MaskAtlas.Generation(), e.text.ColorAtlas.Generation()}
	e.theme0 = e.theme
	e.cur, e.prev = prev, cur
}

// Painter paints an element: what the engine paints of its style and
// text, and what an element's Draw function paints, in window DIPs.
type Painter struct {
	e       *engine
	s, prev *scene.Scene
	scale   float32
	opacity float32
	// clip is what shows of the window, in DIPs, where elements outside
	// it are left out.
	clip  Rect
	reuse bool
	// culls counts what was left out of the scene for being out of view,
	// which tells whether a node painted whole.
	culls int
	// xf is the pose of the element being painted and those around it,
	// in device pixels, which every op it paints takes.
	xf scene.Affine
	// copying says the painter paints a copy of an element elsewhere, as
	// one a drag shows under the pointer.
	copying bool
	// at is the element whose Draw function paints.
	at nodeID
	// conicPaint is the gradient a path fills with
	// (FillPathConicGradient), nil for its color.
	conicPaint  *ConicGradient
	linearPaint *LinearGradient
	// layerOf is the element with an Effect whose content the painter
	// paints, into the effect's layer (effect.go).
	layerOf nodeID
	// id is the element being painted, whose drawing or material reads
	// its states (Hovered) and asks to paint again (RepaintNext).
	id nodeID
}

// unbounded is a clip that leaves nothing out, under a pose, which moves
// what it paints elsewhere than its box.
var unbounded = Rect{-inf, -inf, 2 * inf, 2 * inf}

// node paints id, whose flow parent's box is at (ox, oy). prevBase and
// curBase are where the parent's ops, glyphs and stops start in the last
// scene and this one; prevOK tells that the parent painted in the last
// scene, so that id's ranges in it are known.
func (p *Painter) node(id nodeID, ox, oy float32, prevBase, curBase [3]int32, prevOK bool) {
	e := p.e
	n := e.n(id)
	if n.flags&flagHidden != 0 {
		n.painted = false
		n.dirty &^= dirtyPaint | dirtyPaint<<16
		return
	}
	x, y := ox+n.x, oy+n.y
	start := [3]int32{int32(len(p.s.Ops)), int32(len(p.s.Glyphs)), int32(len(p.s.Stops))}
	clean := n.dirty&(dirtyPaint|dirtyPaint<<16) == 0
	if p.reuse && prevOK && n.painted && clean && n.px == x && n.py == y {
		p.copy(n, prevBase)
		n.opA, n.glA, n.stA = start[0]-curBase[0], start[1]-curBase[1], start[2]-curBase[2]
		if !n.whole {
			p.culls++
		}
		e.stats.Reused++
		return
	}
	if p.reuse && prevOK && n.painted && clean && n.whole && p.copyMoved(n, prevBase, x-n.px, y-n.py) {
		// Moved by whole device pixels, as the rows of a list or the
		// lines of an editor scrolling: what it painted, translated.
		n.opA, n.glA, n.stA = start[0]-curBase[0], start[1]-curBase[1], start[2]-curBase[2]
		n.px, n.py = x, y
		e.stats.Moved++
		return
	}
	culls := p.culls
	// Where id's children painted in the last scene start.
	childPrev := [3]int32{prevBase[0] + n.opA, prevBase[1] + n.glA, prevBase[2] + n.stA}
	childPrevOK := prevOK && n.painted
	e.stats.Painted++
	if n.kind == kindGroup {
		for c := n.first; c != 0; c = e.n(c).next {
			p.node(c, ox, oy, childPrev, start, childPrevOK)
		}
	} else {
		p.self(id, x, y, childPrev, start, childPrevOK)
	}
	n = e.n(id)
	n.opA, n.glA, n.stA = start[0]-curBase[0], start[1]-curBase[1], start[2]-curBase[2]
	n.opN, n.glN, n.stN = int32(len(p.s.Ops))-start[0], int32(len(p.s.Glyphs))-start[1], int32(len(p.s.Stops))-start[2]
	n.px, n.py, n.painted = x, y, true
	// Whole: nothing of it was left out for being out of view, so that
	// what it painted can be replayed elsewhere.
	n.whole = p.culls == culls
	n.dirty &^= dirtyPaint | dirtyPaint<<16
}

// copyMoved appends what n painted in the last scene translated by (dx,
// dy) DIPs, and reports whether it could: only by whole device pixels,
// where painting anew would paint the same pixels, and for what moves by
// translating its rectangles and glyphs alone.
func (p *Painter) copyMoved(n *node, prevBase [3]int32, dx, dy float32) bool {
	if p.xf.Set {
		return false
	}
	px, py := dx*p.scale, dy*p.scale
	if px != round(px) || py != round(py) || px == 0 && py == 0 {
		return false
	}
	op0, gl0 := prevBase[0]+n.opA, prevBase[1]+n.glA
	ops := p.prev.Ops[op0 : op0+n.opN]
	for i := range ops {
		op := &ops[i]
		if op.Transform.Set || op.Paint != scene.PaintSolid || op.Kind == scene.OpEffect || op.Kind == scene.OpHole {
			return false
		}
	}
	for _, g := range p.prev.Glyphs[gl0 : gl0+n.glN] {
		if g.Transform.Set {
			return false
		}
	}
	base, gbase := len(p.s.Ops), len(p.s.Glyphs)
	p.copy(n, prevBase)
	for i := base; i < len(p.s.Ops); i++ {
		op := &p.s.Ops[i]
		op.Rect.X += px
		op.Rect.Y += py
		if op.Kind == scene.OpShadow {
			op.Cast.X += px
			op.Cast.Y += py
		}
	}
	for i := gbase; i < len(p.s.Glyphs); i++ {
		g := &p.s.Glyphs[i]
		g.X += px
		g.Y += py
	}
	return true
}

// copy appends what n painted in the last scene, its ops pointing at its
// glyphs and stops where they land in this one.
func (p *Painter) copy(n *node, prevBase [3]int32) {
	op0, gl0, st0 := prevBase[0]+n.opA, prevBase[1]+n.glA, prevBase[2]+n.stA
	dGl := int32(len(p.s.Glyphs)) - gl0
	dSt := int32(len(p.s.Stops)) - st0
	p.s.Glyphs = append(p.s.Glyphs, p.prev.Glyphs[gl0:gl0+n.glN]...)
	p.s.Stops = append(p.s.Stops, p.prev.Stops[st0:st0+n.stN]...)
	base := len(p.s.Ops)
	p.s.Ops = append(p.s.Ops, p.prev.Ops[op0:op0+n.opN]...)
	if len(p.prev.Effects) > 0 && copyEffects != nil {
		// Shaders' effects, with their words, which the last scene's
		// lists hold (effect.go).
		copyEffects(p, base, dGl)
	}
	if dGl == 0 && dSt == 0 {
		return
	}
	for i := base; i < len(p.s.Ops); i++ {
		op := &p.s.Ops[i]
		if op.Kind == scene.OpGlyphs {
			op.Start += dGl
			op.End += dGl
		}
		if op.Stops != [2]int32{} {
			op.Stops[0] += dSt
			op.Stops[1] += dSt
		}
	}
}

// self paints a box or a text at (x, y), then its children.
func (p *Painter) self(id nodeID, x, y float32, childPrev, start [3]int32, prevOK bool) {
	e := p.e
	if xe := e.ext[id]; xe != nil && xe.fx != nil && p.layerOf != id && paintEffect(p, id, xe.fx, x, y) {
		return
	}
	n := e.n(id)
	st := e.paintStyle(id)
	box := Rect{x, y, n.w, n.h}
	saved, savedXF, savedClip, savedID := p.opacity, p.xf, p.clip, p.id
	defer func() { p.opacity, p.xf, p.clip, p.id = saved, savedXF, savedClip, savedID }()
	p.id = id
	if o, ok := st.Opacity.Value(); ok {
		p.opacity *= o
	}
	if p.opacity <= 0 {
		return
	}
	if m, ok := e.matrixOf(id, box); ok && p.layerOf != id {
		// (An effect's content renders unposed: the effect is posed.)
		p.xf = p.xf.Mul(m.Pixels(p.scale))
		p.clip = unbounded
	}
	if sh := st.Shadow; sh.Color.IsSet() && (sh.Blur > 0 || sh.Spread > 0 || sh.X != 0 || sh.Y != 0) {
		p.Shadow(box, st.Radius, sh.X, sh.Y, sh.Blur, sh.Spread, sh.Color)
	}
	xe := e.ext[id]
	if xe != nil && xe.material != nil {
		// The material in place of the background, under the border.
		xe.material.PaintMaterial(p, box, scene.Uniform(st.Radius))
		if st.BorderWidth > 0 && st.BorderColor.IsSet() {
			p.fill(box, st.Radius, style.Transparent, st.BorderWidth, e.theme.Resolve(st.BorderColor))
		}
	} else if bg := e.theme.Resolve(st.Background); bg.A > 0 || st.BorderWidth > 0 && st.BorderColor.IsSet() {
		p.fill(box, st.Radius, bg, st.BorderWidth, e.theme.Resolve(st.BorderColor))
	}
	if xe != nil && xe.draw != nil {
		p.at = id
		xe.draw(p, box)
	}
	if n.kind == kindText {
		l, t, _, _ := st.edges()
		p.text(id, box.X+l, box.Y+t)
	}
	if n.first == 0 {
		p.focusRing(id, box, st)
		return
	}
	clips := st.Overflow != 0 && st.Overflow != style.Visible
	ox, oy := x, y
	if clips {
		p.pushClip(box, st.Radius)
	}
	outer, outerXF := p.clip, p.xf
	if clips {
		p.clip = p.clip.Intersect(box)
		if xe := e.ext[id]; xe != nil {
			ox -= xe.scrollX + xe.overX
			oy -= xe.scrollY + xe.overY
		}
		if e.touch != nil {
			// Android's stretch of content past its end.
			if m, ok := e.touch.stretch(id, box); ok {
				p.xf = p.xf.Mul(m.Pixels(p.scale))
			}
		}
	}
	for c := n.first; c != 0; c = e.n(c).next {
		cn := e.n(c)
		if clips && cn.kind != kindGroup && p.clip.Intersect(Rect{ox + cn.x, oy + cn.y, cn.w, cn.h}).Empty() {
			// Out of view: it paints when it comes into it.
			cn.painted = false
			p.culls++
			continue
		}
		p.node(c, ox, oy, childPrev, start, prevOK)
	}
	p.clip, p.xf = outer, outerXF
	if clips {
		bars := float32(1)
		if e.touch != nil {
			// What fingers show of it, as a pull to refresh's indicator,
			// and its scroll indicators only while it moves.
			e.touch.paint(p, id, box)
			bars = e.touch.bars(id)
		}
		p.popClip()
		if xe := e.ext[id]; xe != nil && bars > 0 {
			p.scrollbars(id, box, xe, bars)
			if xe.virt != nil {
				p.virtualBar(box, xe.virt, bars)
			}
		}
	}
	p.focusRing(id, box, st)
}

// ringOwner is a widget that paints the focus ring itself, as a text
// around its link with the focus.
type ringOwner interface{ ownRing() bool }

// focusRing rings the node with the focus, when the keyboard gave it.
func (p *Painter) focusRing(id nodeID, box Rect, st *Style) {
	e := p.e
	if e.focused != id || !e.focusVisible || e.n(id).flags&flagTextInput != 0 {
		return
	}
	if r, ok := e.ext[id].widgetOf().(ringOwner); ok && r.ownRing() {
		return // the text rings its link with the focus
	}
	const w, off = 2, 1
	r := Rect{box.X - off - w, box.Y - off - w, box.W + 2*(off+w), box.H + 2*(off+w)}
	radius := st.Radius
	if radius > 0 {
		radius += off + w
	}
	p.fill(r, radius, style.Transparent, w, e.theme.Focus)
}

// scrollbars paints the thumbs of a scroll container.
func (p *Painter) scrollbars(id nodeID, box Rect, x *nodeExt, alpha float32) {
	c := p.e.theme.Scrollbar
	if alpha < 1 {
		c = c.Alpha(alpha)
	}
	const w, inset = 6, 2
	if x.contentH > box.H+0.5 {
		h := max(box.H*box.H/x.contentH, 24)
		y := box.Y + (box.H-h)*x.scrollY/(x.contentH-box.H)
		p.Fill(Rect{box.X + box.W - w - inset, y, w, h}, c, w/2)
	}
	if x.contentW > box.W+0.5 {
		wd := max(box.W*box.W/x.contentW, 24)
		xx := box.X + (box.W-wd)*x.scrollX/(x.contentW-box.W)
		p.Fill(Rect{xx, box.Y + box.H - w - inset, wd, w}, c, w/2)
	}
}

// virtualBar paints the thumb of a virtual container, from where it is
// among its rows.
func (p *Painter) virtualBar(box Rect, v virtualLayout, alpha float32) {
	off, content, view := v.bar()
	if content <= view+0.5 || view <= 0 {
		return
	}
	const w, inset = 6, 2
	h := max(float64(box.H)*view/content, 24)
	y := float64(box.Y) + (float64(box.H)-h)*min(max(off/(content-view), 0), 1)
	c := p.e.theme.Scrollbar
	if alpha < 1 {
		c = c.Alpha(alpha)
	}
	p.Fill(Rect{box.X + box.W - w - inset, float32(y), w, float32(h)}, c, w/2)
}

// add appends an op.
func (p *Painter) add(op scene.Op) {
	if p.xf.Set {
		op.Transform = p.xf.Mul(op.Transform)
	}
	if p.opacity < 1 {
		if op.Opacity == 0 {
			op.Opacity = p.opacity
		} else {
			op.Opacity *= p.opacity
		}
	}
	p.s.Ops = append(p.s.Ops, op)
}

// snap converts a rectangle to device pixels, its edges on whole pixels.
func (p *Painter) snap(r Rect) scene.Rect {
	s := p.scale
	x0, y0 := round(r.X*s), round(r.Y*s)
	x1, y1 := round((r.X+r.W)*s), round((r.Y+r.H)*s)
	return scene.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

func round(v float32) float32 { return float32(math.Round(float64(v))) }

func (p *Painter) radii(r float32) [4]float32 {
	r *= p.scale
	return [4]float32{r, r, r, r}
}

func (p *Painter) fill(r Rect, radius float32, bg style.Color, bw float32, bc style.Color) {
	op := scene.Op{Kind: scene.OpFill, Rect: p.snap(r), Radii: p.radii(radius), Continuous: continuousCorners, Color: sceneColor(bg)}
	if bw > 0 && bc.A > 0 {
		b := max(round(bw*p.scale), 1)
		op.Border, op.BorderColor = [4]float32{b, b, b, b}, sceneColor(bc)
	}
	p.add(op)
}

// Fill paints r in c, its corners rounded by radius.
func (p *Painter) Fill(r Rect, c style.Color, radius float32) {
	p.fill(r, radius, p.e.theme.Resolve(c), 0, style.Color{})
}

// Border paints the outline of r, width DIPs wide, inside its edges.
func (p *Painter) Border(r Rect, c style.Color, width, radius float32) {
	p.fill(r, radius, style.Transparent, width, p.e.theme.Resolve(c))
}

// Shadow paints the shadow r casts, as CSS's box-shadow.
func (p *Painter) Shadow(r Rect, radius, x, y, blur, spread float32, c style.Color) {
	c = p.e.theme.Resolve(c)
	box := Rect{r.X + x - spread, r.Y + y - spread, r.W + 2*spread, r.H + 2*spread}
	grown := radius
	if grown > 0 {
		grown = max(grown+spread, 0)
	}
	p.add(scene.Op{Kind: scene.OpShadow, Rect: p.snap(box), Radii: p.radii(grown), Continuous: continuousCorners,
		Color: sceneColor(c), Blur: blur * p.scale, Cast: p.snap(r), CastRadii: p.radii(radius)})
}

// Line paints a horizontal or vertical line from (x0, y0) to (x1, y1).
func (p *Painter) Line(x0, y0, x1, y1, width float32, c style.Color) {
	r := Rect{min(x0, x1), min(y0, y1), abs32(x1 - x0), abs32(y1 - y0)}
	if r.W < r.H {
		r.X -= width / 2
		r.W = width
	} else {
		r.Y -= width / 2
		r.H = width
	}
	p.Fill(r, c, 0)
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func (p *Painter) pushClip(r Rect, radius float32) {
	p.add(scene.Op{Kind: scene.OpPushClip, Rect: p.snap(r), Radii: p.radii(radius), Continuous: continuousCorners})
}

func (p *Painter) popClip() { p.s.Ops = append(p.s.Ops, scene.Op{Kind: scene.OpPopClip}) }

// Clip paints what fn paints clipped to r.
func (p *Painter) Clip(r Rect, radius float32, fn func()) {
	p.pushClip(r, radius)
	fn()
	p.popClip()
}

// Theme returns the window's theme.
func (p *Painter) Theme() *Theme { return p.e.theme }

// text paints the text of a text node, from (x, y).
func (p *Painter) text(id nodeID, x, y float32) {
	e := p.e
	n := e.n(id)
	st := e.style(id)
	l, _, r, _ := st.edges()
	l2 := e.shape(id, max(n.w-l-r, 0))
	// The style's color as it is now: a new TextColor repaints, and
	// shapes nothing again.
	ts := e.textStyleOf(id)
	if xe := e.ext[id]; xe != nil {
		if tp, ok := xe.widget.(textPainter); ok {
			tp.paintText(p, l2, x, y, &ts)
			return
		}
	}
	if n.flags&flagMoving != 0 {
		if xe := e.ext[id]; xe.content != nil && xe.motion.tracks[propContent] != nil {
			v := float32(xe.motion.tracks[propContent].value[0])
			e.motion.paint(p, xe.content, v, l2, x, y, Rect{x, y, n.w - l - r, n.h}, ts.color)
			return
		}
	}
	p.Text(l2, x, y, ts.color)
	if ts.underline || ts.strike {
		p.decorate(l2, x, y, 0, len(l2.Runes), ts.color, ts.underline, ts.strike)
	}
}

// textPainter is the widget of a text that paints it itself: a RichText,
// or a text that can be selected.
type textPainter interface {
	paintText(p *Painter, l *text.Layout, x, y float32, ts *textStyle)
}

// Text paints a text laid out with ShapeText at (x, y), in c.
func (p *Painter) Text(l *text.Layout, x, y float32, c style.Color) { p.glyphs(l, x, y, c, nil) }

// glyphs paints the glyphs of l at (x, y) in c, or in the color colorAt
// gives the cluster of a glyph, when it gives one.
func (p *Painter) glyphs(l *text.Layout, x, y float32, c style.Color, colorAt func(cluster int) (style.Color, bool)) {
	if l == nil {
		return
	}
	c = p.e.theme.Resolve(c)
	if c.A == 0 && colorAt == nil {
		return
	}
	sys := p.e.text
	s := p.scale
	shade := text.ShadeOf(c.R, c.G, c.B)
	start := int32(len(p.s.Glyphs))
	gc := sceneColor(c.Alpha(p.opacity))
	base, baseShade := gc, shade
	for li := range l.Lines {
		line := &l.Lines[li]
		if y+line.Y > p.clip.Y+p.clip.H || y+line.Y+line.Height < p.clip.Y {
			p.culls++
			continue
		}
		baseline := sys.Baseline((y + line.Baseline) * s)
		for _, g := range line.Glyphs {
			pen := (x + g.X) * s
			if g.Object {
				continue
			}
			if colorAt != nil {
				gc, shade = base, baseShade
				if sc, ok := colorAt(g.Cluster); ok {
					rc := p.e.theme.Resolve(sc)
					gc, shade = sceneColor(rc.Alpha(p.opacity)), text.ShadeOf(rc.R, rc.G, rc.B)
				}
				if gc.A == 0 {
					continue
				}
			}
			gi := sys.Glyph(g.Font, g.ID, s, pen, shade, false, true)
			if !gi.OK {
				continue
			}
			gb := baseline
			if g.Y != line.Baseline {
				gb = sys.Baseline((y + g.Y) * s)
			}
			p.s.Glyphs = append(p.s.Glyphs, scene.Glyph{
				X: float32(math.Floor(float64(pen))) + gi.Left, Y: gb + gi.Top, W: float32(gi.W), H: float32(gi.H),
				U: gi.X, V: gi.Y, UW: gi.W, VH: gi.H,
				Color: gc, Colored: gi.Colored, Subpixel: gi.Subpixel, Thin: gi.Thin,
			})
		}
	}
	if end := int32(len(p.s.Glyphs)); end > start {
		p.s.Ops = append(p.s.Ops, scene.Op{Kind: scene.OpGlyphs, Start: start, End: end, Transform: p.xf})
	}
}

// ShapeText lays text out in a style, wrapping at width (0 for none), to
// paint with Painter.Text.
func (c *Context) ShapeText(s string, st Style, width float32) *text.Layout {
	e := c.e
	ts := text.Style{Family: st.Font, Size: st.FontSize, Weight: int(st.FontWeight), Italic: st.Italic, LineHeight: st.LineHeight}
	if ts.Family == "" {
		ts.Family = e.theme.Font
	}
	if ts.Size == 0 {
		ts.Size = e.theme.FontSize
	}
	return e.text.Layout(text.Params{Text: s, Style: ts, Width: width})
}
