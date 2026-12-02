package ui

import (
	"time"

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/internal/text"
)

// Pose moves, scales and turns an element where it paints, after layout:
// the elements around it stay where the layout put them, and the pointer
// finds the element where it shows. Pose is a field of Style, so that a
// state (Hover: &ui.Style{Pose: ui.Pose{Y: -2}}) or a Transition's Enter
// and Exit can pose it, and a Transition animates it.
//
// It moves by X and Y DIPs and by XPercent and YPercent percent of the
// element's own width and height, scales by Scale (0 keeps the size) and
// turns by Rotate degrees, clockwise, around OriginX and OriginY, a part
// of the element's box from its left and top edges (its center when not
// set). Pose{Scale: 1} is no pose, which a style merged over another with
// a pose takes away.
type Pose struct {
	X, Y               float32
	XPercent, YPercent float32
	Scale              float32
	Rotate             float32
	OriginX, OriginY   Fraction
}

// matrix returns the pose of an element whose box is r, moved by (dx, dy)
// more, as a map of window DIPs, and whether it moves anything.
func (p *Pose) matrix(r Rect, dx, dy float32) (scene.Affine, bool) {
	tx := p.X + p.XPercent/100*r.W + dx
	ty := p.Y + p.YPercent/100*r.H + dy
	s := p.Scale
	if s == 0 {
		s = 1
	}
	if s == 1 && p.Rotate == 0 {
		if tx == 0 && ty == 0 {
			return scene.Affine{}, false
		}
		return scene.Translation(tx, ty), true
	}
	ox, oy := r.X+r.W/2, r.Y+r.H/2
	if p.OriginX.set {
		ox = r.X + p.OriginX.v*r.W
	}
	if p.OriginY.set {
		oy = r.Y + p.OriginY.v*r.H
	}
	m := scene.Translation(ox+tx, oy+ty).Mul(scene.Rotation(p.Rotate)).Mul(scene.Scaling(s, s)).Mul(scene.Translation(-ox, -oy))
	return m, true
}

// Transition animates the changes of an element's style: when its
// resolved style changes, as a binding sets another, a state (Hover,
// Pressed, Focused, Disabled, Checked) comes or goes, or the theme
// changes, the properties it names go from what they showed to their new
// values as its Animation says, Smooth's spring when it is zero. A
// running transition paints, and lays out only for Size, but never runs a
// binding or a component, and the window draws frames only while one
// moves.
//
//	button := ui.Style{
//		Background: ui.Palette.Surface,
//		Hover:      &ui.Style{Background: ui.Palette.SurfaceHover, Pose: ui.Pose{Y: -1}},
//		Transition: &ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond}},
//	}
//
// With none of its properties set, it animates every one that paints:
// Colors (background, border and text colors), Opacity, Radius, Shadow
// and Pose. Position glides the element from where it was in its parent
// to where the layout puts it, as rows of a For moving; Size resizes it,
// its content laid out at each size on the way. Neither animates unless
// named, and changes that resizing the window makes do not animate.
//
// An element's Enter style is where it comes from as it appears, in a
// parent that was there in the frame before (so that a page or a dialog
// showing all at once does not animate every element in it), and its Exit
// style where it goes as it leaves: removed by a Show, a For or a
// Dynamic, or with an overlay closing, it stays where it was, taking no
// room, no input and no focus and read by no assistive technology, until
// it got there.
//
// While the desktop asks for less motion, the Pose, Position and Size
// change at once; colors, opacity, radius and shadows still change
// smoothly, so that an Enter or Exit that fades still fades, in place.
type Transition struct {
	Animation Animation
	// What animates.
	Colors, Opacity, Radius, Shadow, Pose bool
	Position, Size                        bool
}

// TransitionValue is what Style.Transition takes: a *Transition. It is
// an interface so that apps whose styles have no transition do not link
// the code that animates: it comes with the first *Transition an app
// makes.
type TransitionValue interface {
	motion() motionEngine
}

func (t *Transition) motion() motionEngine { return motionCode{} }

// transitionOf returns the transition of s, nil for none.
func transitionOf(s *Style) *Transition {
	t, _ := s.Transition.(*Transition)
	return t
}

// motionEngine is the code that animates, which the engine reaches only
// through this interface, made by a *Transition or a ContentTransition:
// apps with neither do not link it ("Apps pay only for what they use" in
// AGENTS.md).
type motionEngine interface {
	// restyled animates what the change of id's style from a to b
	// changed.
	restyled(e *engine, id nodeID, a, b *Style)
	// tick moves the tracks to now, before a frame lays out and paints.
	tick(e *engine, now time.Time)
	// theme animates the colors of the theme old to the window's.
	theme(e *engine, old *Theme)
	// glide moves id, which the layout moved by (-dx, -dy), from where it
	// showed; sized returns the size it shows as the layout gives it w×h.
	glide(e *engine, id nodeID, dx, dy float32)
	sized(e *engine, id nodeID, w, h float32) (float32, float32)
	// leave takes id out of the view, after its Exit; leaveLayer the
	// nodes of l, closing, and reports whether some stay as they do.
	leave(e *engine, id nodeID) bool
	leaveLayer(e *engine, l *layer) bool
	// content starts a text's ContentTransition, and paint paints it.
	content(e *engine, id nodeID, cm *contentMotion, s string)
	paint(p *Painter, cm *contentMotion, v float32, l *text.Layout, x, y float32, box Rect, c Color)
	// fadeWith returns a style fading in and out as one with s comes and
	// goes, if it does.
	fadeWith(s *Style) (Style, bool)
}

// motionCode is the motionEngine.
type motionCode struct{}

func (motionCode) restyled(e *engine, id nodeID, a, b *Style) { e.transition(id, a, b) }
func (motionCode) tick(e *engine, now time.Time)              { e.tick(now) }
func (motionCode) theme(e *engine, old *Theme)                { e.themeTransition(old) }
func (motionCode) glide(e *engine, id nodeID, dx, dy float32) { e.glide(id, dx, dy) }
func (motionCode) sized(e *engine, id nodeID, w, h float32) (float32, float32) {
	return e.sized(id, w, h)
}
func (motionCode) leave(e *engine, id nodeID) bool     { return e.leave(id) }
func (motionCode) leaveLayer(e *engine, l *layer) bool { return e.leaveLayer(l) }
func (motionCode) content(e *engine, id nodeID, cm *contentMotion, s string) {
	e.changeContent(id, cm, s)
}
func (motionCode) paint(p *Painter, cm *contentMotion, v float32, l *text.Layout, x, y float32, box Rect, c Color) {
	p.paintContent(cm, v, l, x, y, box, c)
}

func (motionCode) fadeWith(s *Style) (Style, bool) {
	tr := transitionOf(s)
	if tr == nil || s.Enter == nil && s.Exit == nil {
		return Style{}, false
	}
	fade := &Style{Opacity: Frac(0)}
	return Style{Transition: &Transition{Opacity: true, Animation: tr.Animation}, Enter: fade, Exit: fade}, true
}

// The properties a transition animates, each a track of the node.
const (
	propBackground = iota
	propBorder
	propText
	propOpacity
	propRadius
	propShadow
	propPose
	propPosition
	propSize
	// propContent goes from 0 to 1 as a ContentTransition's text changes.
	propContent
	propCount
)

// props returns the properties t animates, a bit each.
func (t *Transition) props() uint16 {
	var p uint16
	if t.Colors {
		p |= 1<<propBackground | 1<<propBorder | 1<<propText
	}
	if t.Opacity {
		p |= 1 << propOpacity
	}
	if t.Radius {
		p |= 1 << propRadius
	}
	if t.Shadow {
		p |= 1 << propShadow
	}
	if t.Pose {
		p |= 1 << propPose
	}
	if p == 0 && !t.Position && !t.Size {
		p = 1<<propBackground | 1<<propBorder | 1<<propText | 1<<propOpacity | 1<<propRadius | 1<<propShadow | 1<<propPose
	}
	if t.Position {
		p |= 1 << propPosition
	}
	if t.Size {
		p |= 1 << propSize
	}
	return p
}

// moves reports whether a property moves things, which the desktop asking
// for less motion changes at once.
func moves(prop int) bool { return prop == propPose || prop == propPosition || prop == propSize }

// motionState is what a node shows while its tracks move.
type motionState struct {
	tracks [propCount]*track
	// style is what the node paints: its resolved style, with the values
	// of the tracks in place of what they animate.
	style Style
	// dx, dy is how far a Position track has the node from its place,
	// w, h the size a Size track gives it.
	dx, dy, w, h float32
}

// movingRef is a node whose tracks move.
type movingRef struct {
	id  nodeID
	gen uint32
}

// paintStyle returns the style id paints: its resolved style, or what its
// tracks show of it while they move.
func (e *engine) paintStyle(id nodeID) *Style {
	if e.n(id).flags&flagMoving != 0 {
		return &e.ext[id].motion.style
	}
	return e.style(id)
}

// matrixOf returns the pose of id, whose box in the window is r, and
// whether it has one: its style's Pose, and where a Position track has it.
func (e *engine) matrixOf(id nodeID, r Rect) (scene.Affine, bool) {
	n := e.n(id)
	st := e.paintStyle(id)
	var dx, dy float32
	if n.flags&flagMoving != 0 {
		m := e.ext[id].motion
		dx, dy = m.dx, m.dy
	}
	if st.Pose == (Pose{}) && dx == 0 && dy == 0 {
		return scene.Affine{}, false
	}
	return st.Pose.matrix(r, dx, dy)
}

// unpose maps p, a point of the window, to where it is under the poses of
// id and its ancestors: in the boxes the layout gave them.
func (e *engine) unpose(id nodeID, p Point) Point {
	var chain [32]nodeID
	k := 0
	for a := id; a != 0 && k < len(chain); a = e.n(a).parent {
		if e.n(a).kind != kindGroup {
			chain[k] = a
			k++
		}
	}
	for i := k - 1; i >= 0; i-- {
		a := chain[i]
		m, ok := e.matrixOf(a, e.absRect(a))
		if !ok {
			continue
		}
		if inv, ok := m.Inverse(); ok {
			p.X, p.Y = inv.Point(p.X, p.Y)
		}
	}
	return p
}

// values returns what a style shows of a property, as numbers a track
// moves: colors premultiplied, from 0 to 1, in the theme.
func (e *engine) values(prop int, s *Style, buf *[maxChannels]float64) []float64 {
	color := func(c Color, out []float64) {
		if !c.set {
			out[0], out[1], out[2], out[3] = 0, 0, 0, 0
			return
		}
		c = c.resolve(e.theme)
		a := float64(c.A) / 255
		out[0], out[1], out[2], out[3] = float64(c.R)/255*a, float64(c.G)/255*a, float64(c.B)/255*a, a
	}
	switch prop {
	case propBackground:
		color(s.Background, buf[:4])
		return buf[:4]
	case propBorder:
		color(s.BorderColor, buf[:4])
		return buf[:4]
	case propText:
		color(s.TextColor, buf[:4])
		return buf[:4]
	case propOpacity:
		buf[0] = 1
		if s.Opacity.set {
			buf[0] = float64(s.Opacity.v)
		}
		return buf[:1]
	case propRadius:
		buf[0] = float64(s.Radius)
		return buf[:1]
	case propShadow:
		sh := s.Shadow
		buf[0], buf[1], buf[2], buf[3] = float64(sh.X), float64(sh.Y), float64(sh.Blur), float64(sh.Spread)
		color(sh.Color, buf[4:8])
		return buf[:8]
	case propPose:
		p := s.Pose
		sc := p.Scale
		if sc == 0 {
			sc = 1
		}
		buf[0], buf[1], buf[2], buf[3], buf[4], buf[5] = float64(p.X), float64(p.Y), float64(p.XPercent), float64(p.YPercent), float64(sc), float64(p.Rotate)
		return buf[:6]
	}
	return buf[:0]
}

// colorOf returns the color of premultiplied channels.
func colorOf(v []float64) Color {
	a := v[3]
	if a <= 0 {
		return Transparent
	}
	ch := func(x float64) uint8 { return uint8(max(0, min(x/a, 1))*255 + 0.5) }
	return Color{R: ch(v[0]), G: ch(v[1]), B: ch(v[2]), A: uint8(min(a, 1)*255 + 0.5), set: true}
}

// show puts what the tracks of m show into its style, over the resolved
// style st.
func (m *motionState) show(st *Style) {
	m.style = *st
	s := &m.style
	for prop, t := range m.tracks {
		if t == nil {
			continue
		}
		v := t.value[:t.n]
		switch prop {
		case propBackground:
			s.Background = colorOf(v)
		case propBorder:
			s.BorderColor = colorOf(v)
		case propText:
			s.TextColor = colorOf(v)
		case propOpacity:
			s.Opacity = Frac(float32(v[0]))
		case propRadius:
			s.Radius = max(float32(v[0]), 0)
		case propShadow:
			s.Shadow = Shadow{X: float32(v[0]), Y: float32(v[1]), Blur: max(float32(v[2]), 0), Spread: float32(v[3]), Color: colorOf(v[4:8])}
		case propPose:
			p := st.Pose
			p.X, p.Y, p.XPercent, p.YPercent = float32(v[0]), float32(v[1]), float32(v[2]), float32(v[3])
			p.Scale, p.Rotate = float32(v[4]), float32(v[5])
			s.Pose = p
		case propPosition:
			m.dx, m.dy = float32(v[0]), float32(v[1])
		case propSize:
			m.w, m.h = max(float32(v[0]), 0), max(float32(v[1]), 0)
		}
	}
	if m.tracks[propPosition] == nil {
		m.dx, m.dy = 0, 0
	}
}

// motionOf returns the motion of id, made on first use.
func (e *engine) motionOf(id nodeID) *motionState {
	x := e.x(id)
	if x.motion == nil {
		x.motion = &motionState{}
	}
	return x.motion
}

// transition animates the properties of id whose values its style's
// change from a to b changed, as b's Transition says, from what they
// showed. It runs as the style changes, between frames or as one lays
// out, and only starts tracks, which the frames then move.
func (e *engine) transition(id nodeID, a, b *Style) {
	n := e.n(id)
	tr := transitionOf(b)
	moving := n.flags&flagMoving != 0
	if tr == nil {
		if moving {
			e.stopMotion(id)
		}
		return
	}
	if !n.laid {
		// Not shown yet: it shows its style at once, or comes from its
		// Enter.
		if b.Enter != nil && n.flags&flagEntering == 0 && e.enters(id) {
			n.flags |= flagEntering
			from := b.With(*b.Enter)
			e.animate(id, &from, b, tr)
		} else if moving {
			e.animate(id, nil, b, tr)
		}
		return
	}
	e.animate(id, a, b, tr)
}

// animate heads the tracks of id for what b shows, from what they show,
// or from what a shows for those that do not move; a nil a moves only the
// tracks moving already.
func (e *engine) animate(id nodeID, a, b *Style, tr *Transition) {
	now := e.clock()
	props := tr.props()
	var m *motionState
	if x := e.ext[id]; x != nil {
		m = x.motion
	}
	var fbuf, tbuf [maxChannels]float64
	started := false
	for prop := range propPosition {
		if props&(1<<prop) == 0 {
			continue
		}
		to := e.values(prop, b, &tbuf)
		var t *track
		if m != nil {
			t = m.tracks[prop]
		}
		if t == nil {
			if a == nil {
				continue
			}
			from := e.values(prop, a, &fbuf)
			if prop == propShadow {
				shadowEnds(from, to, a.Shadow, b.Shadow)
			}
			if equal(from, to) {
				continue
			}
			if moves(prop) && e.reduceMotion {
				continue
			}
			if m == nil {
				m = e.motionOf(id)
			}
			t = &track{}
			t.jump(from, now)
			m.tracks[prop] = t
		} else if prop == propShadow && b.Shadow == (Shadow{}) {
			// Going away: to no shadow where it is.
			copy(tbuf[:4], t.value[:4])
		}
		if moves(prop) && e.reduceMotion {
			t.jump(to, now)
		} else {
			t.to(to, tr.Animation, now)
		}
		started = true
	}
	if m == nil {
		return
	}
	if !started && e.n(id).flags&flagMoving == 0 {
		return
	}
	e.startMoving(id, m)
}

// shadowEnds gives a shadow coming or going the place and size of the
// other end, transparent: it fades in place rather than growing.
func shadowEnds(from, to []float64, a, b Shadow) {
	if a == (Shadow{}) {
		copy(from[:4], to[:4])
	}
	if b == (Shadow{}) {
		copy(to[:4], from[:4])
	}
}

func equal(a, b []float64) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// startMoving has the frames move the tracks of id.
func (e *engine) startMoving(id nodeID, m *motionState) {
	n := e.n(id)
	m.show(e.style(id))
	if n.flags&flagMoving == 0 {
		n.flags |= flagMoving
		e.moving = append(e.moving, movingRef{id, n.gen})
	}
	e.markTree(id, dirtyPaint)
	if m.tracks[propSize] != nil {
		e.relayout(id)
	}
}

// stopMotion puts id at its style at once: its content transition, if it
// moves, goes on.
func (e *engine) stopMotion(id nodeID) {
	n := e.n(id)
	m := e.ext[id].motion
	size := m.tracks[propSize] != nil
	content := m.tracks[propContent]
	m.tracks = [propCount]*track{}
	m.tracks[propContent] = content
	n.flags &^= flagEntering
	if content == nil {
		n.flags &^= flagMoving
	} else {
		m.show(e.style(id))
	}
	e.markTree(id, dirtyPaint)
	if size {
		e.relayout(id)
	}
}

// relayout lays id out again in the next frame, at the size it has, as
// its Size track moves.
func (e *engine) relayout(id nodeID) {
	n := e.n(id)
	n.dirty |= dirtyLayout
	e.mark(id, dirtyPaint)
	for p := n.parent; p != 0; p = e.n(p).parent {
		e.n(p).dirty |= dirtyLayout << 16
	}
}

// tick moves the tracks of the nodes to now, before the frame lays out
// and paints what they show. Nodes whose tracks all came to rest show
// their style again, and those that were leaving go.
func (e *engine) tick(now time.Time) {
	if len(e.moving) == 0 {
		return
	}
	list := e.moving
	e.moving = nil
	var done []nodeID
	for _, r := range list {
		n := e.n(r.id)
		if n.gen != r.gen || n.flags&(flagRemoved|flagMoving) != flagMoving {
			continue
		}
		m := e.ext[r.id].motion
		size := false
		rest := true
		for prop, t := range m.tracks {
			if t == nil {
				continue
			}
			t.advance(now)
			if prop == propSize {
				size = true
			}
			if !t.moving && !t.pending {
				m.tracks[prop] = nil
			} else {
				rest = false
			}
		}
		m.show(e.style(r.id))
		if m.tracks[propContent] == nil {
			if cm := e.ext[r.id].content; cm != nil {
				cm.old = nil
			}
		}
		e.markTree(r.id, dirtyPaint)
		if size {
			e.relayout(r.id)
		}
		if rest {
			n.flags &^= flagMoving | flagEntering
			if n.flags&flagExiting != 0 {
				done = append(done, r.id)
			}
			continue
		}
		e.moving = append(e.moving, r)
	}
	for _, id := range done {
		e.finishExit(id)
	}
}

// enters reports whether id, being made, comes in with its Enter: when
// the element it goes into was there in the frame before, or is a layer
// over the window opening, as a dialog's backdrop, whose panel comes in.
func (e *engine) enters(id nodeID) bool {
	if e.stats.Frames == 0 || e.closed {
		return false
	}
	p := e.n(id).parent
	for p != 0 && e.n(p).kind == kindGroup {
		p = e.n(p).parent
	}
	if p == 0 {
		// A layer's root: its panel.
		return true
	}
	if e.n(p).laid {
		return true
	}
	if e.n(p).parent == 0 {
		for _, l := range e.layers {
			if l.root == p {
				return l.flags&layerFill != 0
			}
		}
	}
	return false
}

// leave takes id out of the view: at once, or, where it or the nodes a
// group of it holds have an Exit, once they went to it. It reports whether
// something of id stays as it leaves.
func (e *engine) leave(id nodeID) bool {
	n := e.n(id)
	if n.kind == kindGroup {
		if !e.leaveChildren(id) {
			e.remove(id)
			return false
		}
		n = e.n(id)
		n.flags |= flagExiting
		e.mark(n.parent, dirtyLayout|dirtyPaint|dirtyAccess)
		return true
	}
	if e.startExit(id) {
		return true
	}
	e.remove(id)
	return false
}

// leaveChildren has the children of id leave, and reports whether one
// stays as it does.
func (e *engine) leaveChildren(id nodeID) bool {
	stays := false
	for c := e.n(id).first; c != 0; {
		next := e.n(c).next
		if e.n(c).flags&flagExiting != 0 || e.leave(c) {
			stays = true
		}
		c = next
	}
	return stays
}

// startExit sends id to its Exit, if it has one and was shown, and
// reports whether it goes there: it takes no room, input or focus from
// then on, and goes once its tracks come to rest.
func (e *engine) startExit(id nodeID) bool {
	n := e.n(id)
	st := e.style(id)
	tr := transitionOf(st)
	if st.Exit == nil || tr == nil || !n.laid || e.closed || n.flags&flagHidden != 0 {
		return false
	}
	to := e.styles.intern(st.With(*st.Exit))
	n.flags |= flagExiting
	n.rstyle = to
	e.animate(id, st, e.styles.get(to), tr)
	n = e.n(id)
	if n.flags&flagMoving == 0 {
		n.flags &^= flagExiting
		return false
	}
	e.gone(id)
	if n.parent != 0 {
		e.mark(n.parent, dirtyLayout|dirtyPaint|dirtyAccess)
	}
	return true
}

// gone moves the focus, the press and the hover out of id, which leaves.
func (e *engine) gone(id nodeID) {
	if e.focused != 0 && e.within(e.focused, id) {
		e.setFocus(0, false)
	}
	if e.pressed != 0 && e.within(e.pressed, id) {
		e.pressed = 0
	}
	if e.hovered != 0 && e.within(e.hovered, id) {
		e.setHover(0)
	}
}

// finishExit removes id, which left: a group, or a layer's root, once the
// nodes it held left too.
func (e *engine) finishExit(id nodeID) {
	n := e.n(id)
	if n.flags&(flagRemoved|flagMoving) != 0 || n.flags&flagExiting == 0 {
		return
	}
	parent := n.parent
	if (n.kind == kindGroup || parent == 0) && n.first != 0 {
		return
	}
	if parent == 0 {
		e.dropGhost(id)
		return
	}
	e.remove(id)
	if e.n(parent).flags&flagExiting != 0 {
		e.finishExit(parent)
	}
}

// leaveLayer has the nodes of l, closing, leave, and reports whether some
// stay as they do: then l's root stays in the stack, in a layer of its
// own that takes no input, until they left.
func (e *engine) leaveLayer(l *layer) bool {
	if !e.hasExits(l.root) {
		return false
	}
	root := l.root
	stays := e.leaveChildren(root)
	if e.startExit(root) {
		stays = true
	}
	if !stays {
		return false
	}
	e.n(root).flags |= flagExiting
	e.gone(root)
	return true
}

// hasExits reports whether id or a node inside it has an Exit.
func (e *engine) hasExits(id nodeID) bool {
	if e.style(id).Exit != nil {
		return true
	}
	for c := e.n(id).first; c != 0; c = e.n(c).next {
		if e.hasExits(c) {
			return true
		}
	}
	return false
}

// dropGhost takes away the layer whose root left.
func (e *engine) dropGhost(root nodeID) {
	for i, l := range e.layers {
		if l.root == root && l.ghost {
			e.layers = append(e.layers[:i], e.layers[i+1:]...)
			break
		}
	}
	e.retire(root)
	e.restack = true
	e.wake()
}

// themeTransition animates the colors of the elements whose transitions
// animate them from how the theme old showed them to how the window's
// theme does.
func (e *engine) themeTransition(old *Theme) {
	for i := 1; i < len(e.nodes); i++ {
		id := nodeID(i)
		n := e.n(id)
		if n.kind == 0 || n.flags&flagRemoved != 0 || !n.laid {
			continue
		}
		st := e.style(id)
		tr := transitionOf(st)
		if tr == nil || !st.hasTokens() {
			continue
		}
		// What it showed, in the theme it showed it in.
		from := *e.paintStyle(id)
		from.Background = from.Background.resolve(old)
		from.BorderColor = from.BorderColor.resolve(old)
		from.TextColor = from.TextColor.resolve(old)
		from.Shadow.Color = from.Shadow.Color.resolve(old)
		e.animate(id, &from, st, &Transition{Animation: tr.Animation, Colors: true, Shadow: true})
	}
}

// hasTokens reports whether s has colors of the theme.
func (s *Style) hasTokens() bool {
	return s.Background.token != 0 || s.BorderColor.token != 0 || s.TextColor.token != 0 || s.Shadow.Color.token != 0
}

// Animating reports whether the window's elements are moving: it draws
// frames until they come to rest.
func (t *Tester) Animating() bool { return len(t.e.moving) > 0 }

// FrameRequested reports whether the window asked for a frame after its
// last one: while something moves, and never at rest.
func (t *Tester) FrameRequested() bool {
	t.h.mu.Lock()
	posted := len(t.h.posted) > 0
	t.h.mu.Unlock()
	return t.h.asked || posted
}

// SetReduceMotion says whether the desktop asks for less motion, as
// Preferences.ReduceMotion does.
func (t *Tester) SetReduceMotion(on bool) { t.e.reduceMotion = on }

// glide moves id, which the layout moved by (-dx, -dy) in its parent,
// from where it showed to its new place, if its transition animates its
// Position.
func (e *engine) glide(id nodeID, dx, dy float32) {
	st := e.style(id)
	tr := transitionOf(st)
	if tr == nil || tr.props()&(1<<propPosition) == 0 || e.n(id).flags&flagExiting != 0 {
		return
	}
	var t *track
	if x := e.ext[id]; x != nil && x.motion != nil {
		t = x.motion.tracks[propPosition]
	}
	if e.reduceMotion {
		if t != nil {
			e.ext[id].motion.tracks[propPosition] = nil
		}
		return
	}
	m := e.motionOf(id)
	now := e.clock()
	if t == nil {
		t = &track{}
		t.jump([]float64{float64(dx), float64(dy)}, now)
		m.tracks[propPosition] = t
	} else {
		// Where it shows stays where it was: its offset grows by what its
		// place moved, and goes on to it as it went.
		t.advance(now)
		t.value[0] += float64(dx)
		t.value[1] += float64(dy)
		t.from[0] += float64(dx)
		t.from[1] += float64(dy)
	}
	t.to([]float64{0, 0}, tr.Animation, now)
	e.startMoving(id, m)
}

// sized returns the size id shows as the layout gives it w×h: w×h, or
// the size on the way there of its Size transition.
func (e *engine) sized(id nodeID, w, h float32) (float32, float32) {
	n := e.n(id)
	st := e.style(id)
	var m *motionState
	var t *track
	if x := e.ext[id]; x != nil && x.motion != nil {
		m = x.motion
		t = m.tracks[propSize]
	}
	tr := transitionOf(st)
	if tr == nil || tr.props()&(1<<propSize) == 0 || e.resized || e.reduceMotion ||
		n.flags&flagExiting != 0 {
		if t != nil {
			m.tracks[propSize] = nil
		}
		return w, h
	}
	now := e.clock()
	to := []float64{float64(w), float64(h)}
	if t == nil {
		if n.w == w && n.h == h {
			return w, h
		}
		m = e.motionOf(id)
		t = &track{}
		t.jump([]float64{float64(n.w), float64(n.h)}, now)
		m.tracks[propSize] = t
		t.to(to, tr.Animation, now)
		e.startMoving(id, m)
	} else {
		t.to(to, tr.Animation, now)
		if !t.moving && !t.pending {
			return w, h
		}
		m.show(st)
	}
	return m.w, m.h
}

// unposeAt maps p into the box r of id, the way the pose of id moved what
// it paints, for a point already mapped under its ancestors' poses.
func (e *engine) unposeAt(id nodeID, r Rect, p Point) Point {
	if e.n(id).flags&(flagMoving|flagPosed) == 0 {
		return p
	}
	m, ok := e.matrixOf(id, r)
	if !ok {
		return p
	}
	if inv, ok := m.Inverse(); ok {
		p.X, p.Y = inv.Point(p.X, p.Y)
	}
	return p
}
