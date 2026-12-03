//go:build !mygo_noinspector

package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
)

// What the inspector paints over the content, in a layer of its own that
// takes no input (inspector.go): the element under the pointer in the
// tree or picked, as Chrome does, its content in blue, its padding in
// green and its border in yellow, with a label of its size; the element
// chosen outlined; and the layouts of the containers whose badge is on:
// their padding, the boxes of their children and the room between them
// hatched.

// The colors of the overlay.
var (
	inspContent = style.RGBA(111, 168, 220, 0.55)
	inspPadding = style.RGBA(147, 196, 125, 0.55)
	inspBorder  = style.RGBA(255, 229, 153, 0.66)
	inspOutline = style.RGBA(26, 115, 232, 1)
	inspGap     = style.RGBA(168, 85, 247, 0.28)
	inspGapLine = style.RGBA(168, 85, 247, 0.85)
	inspLabelBg = style.RGBA(32, 33, 36, 0.92)
)

// showsBox reports whether id is in the window with a box to outline.
func (in *inspector) showsBox(id nodeID, gen uint32) bool {
	e := in.e
	return e.alive(id, gen) && e.n(id).kind != kindGroup && e.shown(id) && !in.mine(id)
}

// litPrint fingerprints what the overlay paints: what it outlines and
// where, which it paints again when that changes.
func (in *inspector) litPrint() string {
	e := in.e
	var b strings.Builder
	box := func(id nodeID) {
		fmt.Fprint(&b, id, e.absRect(id), ";")
	}
	if in.hovered != 0 && in.showsBox(in.hovered, in.hovGen) {
		box(in.hovered)
		fmt.Fprint(&b, e.style(in.hovered).Padding, e.style(in.hovered).BorderWidth)
	}
	b.WriteByte('|')
	if id := in.selected(); id != 0 && in.showsBox(id, e.n(id).gen) {
		box(id)
	}
	b.WriteByte('|')
	for id := range in.layoutOn {
		if !in.showsBox(id, e.n(id).gen) {
			continue
		}
		box(id)
		for c := e.firstKid(id); c != 0; c = e.nextKid(c, id) {
			box(c)
		}
	}
	fmt.Fprint(&b, e.width-e.dock, e.height-e.dockH)
	return b.String()
}

// paintOverlay paints over the content.
func (in *inspector) paintOverlay(p *Painter, _ Rect) {
	e := in.e
	if !in.open {
		return
	}
	p.Clip(Rect{0, 0, e.width - e.dock, e.height - e.dockH}, 0, func() {
		for id := range in.layoutOn {
			if in.showsBox(id, e.n(id).gen) {
				in.paintLayout(p, id)
			}
		}
		if id := in.selected(); id != 0 && in.showsBox(id, e.n(id).gen) && id != in.hovered {
			p.Border(e.absRect(id), inspOutline, 1, 0)
		}
		if in.hovered != 0 && in.showsBox(in.hovered, in.hovGen) {
			in.paintBoxes(p, in.hovered)
			in.paintLabel(p, in.hovered)
		}
	})
}

// ring fills what of outer is not in inner.
func ring(p *Painter, outer, inner Rect, c style.Color) {
	if outer.Empty() {
		return
	}
	if inner.Empty() {
		p.Fill(outer, c, 0)
		return
	}
	p.Fill(Rect{outer.X, outer.Y, outer.W, inner.Y - outer.Y}, c, 0)
	p.Fill(Rect{outer.X, inner.Y + inner.H, outer.W, outer.Y + outer.H - inner.Y - inner.H}, c, 0)
	p.Fill(Rect{outer.X, inner.Y, inner.X - outer.X, inner.H}, c, 0)
	p.Fill(Rect{inner.X + inner.W, inner.Y, outer.X + outer.W - inner.X - inner.W, inner.H}, c, 0)
}

// inset returns r less l, t, rr and b on its sides.
func inset(r Rect, l, t, rr, b float32) Rect {
	return Rect{r.X + l, r.Y + t, max(r.W-l-rr, 0), max(r.H-t-b, 0)}
}

// paintBoxes paints id's border, padding and content.
func (in *inspector) paintBoxes(p *Painter, id nodeID) {
	e := in.e
	r := e.absRect(id)
	st := e.style(id)
	bw := st.BorderWidth
	pb := inset(r, bw, bw, bw, bw)
	cb := inset(pb, st.Padding.Left, st.Padding.Top, st.Padding.Right, st.Padding.Bottom)
	ring(p, r, pb, inspBorder)
	ring(p, pb, cb, inspPadding)
	p.Fill(cb, inspContent, 0)
}

// paintLabel paints the tag and size of id beside it.
func (in *inspector) paintLabel(p *Painter, id nodeID) {
	e := in.e
	r := e.absRect(id)
	s := in.tagOf(id) + "  " + fmtNum(r.W) + " × " + fmtNum(r.H)
	l := p.ShapeText(s, Style{FontSize: 11}, inf)
	if l == nil {
		return
	}
	w, h := l.Width+12, l.Height+6
	x := max(min(r.X, e.width-e.dock-w-2), 2)
	y := r.Y + r.H + 4
	if y+h > e.height-e.dockH {
		y = max(r.Y-h-4, 2)
	}
	p.Fill(Rect{x, y, w, h}, inspLabelBg, 3)
	p.Text(l, x+6, y+3, style.RGB(255, 255, 255))
}

// paintLayout paints the layout of the container id: its padding, its
// children's boxes, and the room between them.
func (in *inspector) paintLayout(p *Painter, id nodeID) {
	e := in.e
	r := e.absRect(id)
	st := e.style(id)
	bw := st.BorderWidth
	cb := inset(r, bw+st.Padding.Left, bw+st.Padding.Top, bw+st.Padding.Right, bw+st.Padding.Bottom)
	ring(p, inset(r, bw, bw, bw, bw), cb, inspPadding.Alpha(0.6))
	p.Border(cb, inspGapLine, 1, 0)
	if t := in.tracks[id]; t != nil && t.gen == e.n(id).gen && st.isGrid() {
		in.paintTracks(p, r, t)
		return
	}
	if st.Wrap {
		// Lines: the children's boxes alone.
		for c := e.firstKid(id); c != 0; c = e.nextKid(c, id) {
			p.Border(e.absRect(c), inspGapLine, 1, 0)
		}
		return
	}
	row := st.Direction == style.Horizontal
	var prev Rect
	first := true
	for c := e.firstKid(id); c != 0; c = e.nextKid(c, id) {
		if e.style(c).Position == style.Absolute {
			continue
		}
		k := e.absRect(c)
		p.Border(k, inspGapLine, 1, 0)
		// The room before it: from the content's start for the first.
		var gap Rect
		switch {
		case row && first:
			gap = Rect{cb.X, cb.Y, k.X - cb.X, cb.H}
		case row:
			gap = Rect{prev.X + prev.W, cb.Y, k.X - prev.X - prev.W, cb.H}
		case first:
			gap = Rect{cb.X, cb.Y, cb.W, k.Y - cb.Y}
		default:
			gap = Rect{cb.X, prev.Y + prev.H, cb.W, k.Y - prev.Y - prev.H}
		}
		hatch(p, gap)
		prev, first = k, false
	}
	if !first {
		// The room after the last.
		if row {
			hatch(p, Rect{prev.X + prev.W, cb.Y, cb.X + cb.W - prev.X - prev.W, cb.H})
		} else {
			hatch(p, Rect{cb.X, prev.Y + prev.H, cb.W, cb.Y + cb.H - prev.Y - prev.H})
		}
	}
}

// hatch fills r with stripes.
func hatch(p *Painter, r Rect) {
	if r.W < 0.5 || r.H < 0.5 {
		return
	}
	p.Fill(r, inspGap, 0)
	p.Clip(r, 0, func() {
		for d := float32(0); d < r.W+r.H; d += 6 {
			p.Line(r.X+d, r.Y, r.X+d-r.H, r.Y+r.H, 1, inspGapLine)
		}
	})
}

// paintTracks paints a grid's tracks, as its layout placed them in its box
// r: the lines along their edges, numbered from 1 as ColumnStart and
// RowStart count them, and the gaps between them hatched.
func (in *inspector) paintTracks(p *Painter, r Rect, t *inspTracks) {
	if len(t.cols) == 0 || len(t.rows) == 0 {
		return
	}
	top, bottom := r.Y+t.rows[0][0], r.Y+t.rows[len(t.rows)-1][0]+t.rows[len(t.rows)-1][1]
	left, right := r.X+t.cols[0][0], r.X+t.cols[len(t.cols)-1][0]+t.cols[len(t.cols)-1][1]
	for i, c := range t.cols {
		x := r.X + c[0]
		if i > 0 {
			prev := t.cols[i-1]
			hatch(p, Rect{r.X + prev[0] + prev[1], top, x - r.X - prev[0] - prev[1], bottom - top})
		}
		p.Line(x, top, x, bottom, 1, inspGapLine)
		p.Line(x+c[1], top, x+c[1], bottom, 1, inspGapLine)
		in.lineNumber(p, i+1, x, top-12)
	}
	for i, rw := range t.rows {
		y := r.Y + rw[0]
		if i > 0 {
			prev := t.rows[i-1]
			hatch(p, Rect{left, r.Y + prev[0] + prev[1], right - left, y - r.Y - prev[0] - prev[1]})
		}
		p.Line(left, y, right, y, 1, inspGapLine)
		p.Line(left, y+rw[1], right, y+rw[1], 1, inspGapLine)
		in.lineNumber(p, i+1, left-12, y)
	}
}

// lineNumber paints the number of a grid's line at (x, y).
func (in *inspector) lineNumber(p *Painter, n int, x, y float32) {
	l := p.ShapeText(fmt.Sprint(n), Style{FontSize: 9}, inf)
	if l == nil {
		return
	}
	p.Fill(Rect{x, y, l.Width + 4, l.Height}, inspGapLine, 2)
	p.Text(l, x+2, y, style.RGB(255, 255, 255))
}
