package ui

import (
	"unicode/utf8"

	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/style"
)

// setScroll scrolls a text area's text to y, kept as the paragraph at the
// top of the view and how far into it the view starts.
func (ed *textEdit) setScroll(y float32) {
	ed.top = ed.paraAt(y)
	ed.topOff = y - ed.paraTop(ed.top)
	ed.scrollY = y
}

// layVisible lays out the paragraphs of a text area in a view h high,
// from the one at its top, and sets scrollY from where that one is now.
func (ed *textEdit) layVisible(h float32) {
	ed.top = max(0, min(ed.top, len(ed.paras)-1))
	// Those above it that show in the padding over the view, then those
	// in it and in the padding under it.
	for k, y := ed.top-1, ed.topOff; k >= 0 && y < ed.padT; k-- {
		ed.layoutOf(k)
		y += ed.paras[k].h
	}
	y := -ed.topOff
	for k := ed.top; k < len(ed.paras) && y <= h+ed.padB; k++ {
		ed.layoutOf(k)
		y += ed.paras[k].h
	}
	ed.scrollY = ed.paraTop(ed.top) + ed.topOff
}

// scrollBy scrolls a text area's text.
func (ed *textEdit) scrollBy(dx, dy float32) bool {
	if !ed.multi {
		return false
	}
	y := max(0, min(ed.scrollY+dy, ed.height()-ed.viewH))
	if y == ed.scrollY {
		return false
	}
	ed.setScroll(y)
	ed.e.mark(ed.id, dirtyPaint)
	return true
}

// place scrolls the text so that the caret shows, and lays out the
// paragraphs in view, in a view w×h, with a caret cw wide.
func (ed *textEdit) place(w, h, cw float32) {
	cx, cy, ch := ed.caretXY(ed.caret)
	if !ed.multi {
		// The caret stays in view, and the text fills the input as it can.
		// Text narrower than the input goes where TextAlign puts it, as it
		// did before 1.0: Start is the right of an input laid out right to
		// left. The caret keeps its room inside, at the right too, where
		// the input's clip would cut it away on the edge. It is a negative
		// scroll, which everything that reads it follows.
		tw := ed.layoutOf(0).Width + cw
		if room := w - tw; room >= 0 {
			switch ed.align {
			case text.Center:
				ed.scrollX = -room / 2
			case text.End, text.Right:
				ed.scrollX = -room
			default:
				ed.scrollX = 0
			}
		} else if ed.e.focused != ed.id {
			// Without the focus, it shows its start, as before 1.0 and
			// as AppKit's fields do: its right, laid out right to left.
			ed.scrollX = 0
			if ed.rtl {
				ed.scrollX = tw - w
			}
		} else {
			ed.scrollX = max(0, min(ed.scrollX, tw-w))
			if cx-ed.scrollX > w-cw {
				ed.scrollX = cx - w + cw
			} else if cx < ed.scrollX {
				ed.scrollX = cx
			}
		}
		// Its line is centered in a taller input, as it was before 1.0:
		// a negative scroll, which everything that reads it follows.
		ed.scrollY = min(0, (ed.layoutOf(0).Height-h)/2)
		ed.reveal = false
		return
	}
	ed.layVisible(h)
	if ed.reveal {
		_, cy, ch = ed.caretXY(ed.caret)
		switch {
		case cy < ed.scrollY:
			ed.setScroll(cy)
			ed.layVisible(h)
		case cy+ch > ed.scrollY+h:
			// The paragraphs above the caret's that will show are laid
			// out first, so that their heights, not those estimated, put
			// it at the bottom of the view.
			for k, sum := ed.paraOf(ed.caret), float32(0); k >= 0 && sum < h; k-- {
				ed.layoutOf(k)
				sum += ed.paras[k].h
			}
			_, cy, ch = ed.caretXY(ed.caret)
			ed.setScroll(cy + ch - h)
			ed.layVisible(h)
		}
		ed.reveal = false
	}
	// Within the text, as its heights are known now: what comes into
	// view at its end is measured, which may move the end again.
	for range 3 {
		y := max(0, min(ed.scrollY, ed.height()-h))
		if y == ed.scrollY {
			break
		}
		ed.setScroll(y)
		ed.layVisible(h)
	}
	_ = cx
}

// draw paints the text, the selection, the composition and the caret.
func (ed *textEdit) draw(p *Painter, r Rect) {
	e := ed.e
	st := e.style(ed.id)
	l, t, rr, b := st.edges()
	x0, y0 := r.X+l, r.Y+t
	w, h := max(r.W-l-rr, 0), max(r.H-t-b, 0)
	ed.viewW, ed.viewH = w, h
	bw := st.BorderWidth
	ed.padT, ed.padB = max(t-bw, 0), max(b-bw, 0)
	ts := e.textStyleOf(ed.id)
	caretW := ts.caretWidth()
	ed.setWidth(caretRoom(w, caretW))
	ed.place(w, h, caretW)
	caret := e.caretShown(ed.id) && !ed.readOnly
	selected := e.showsSelection(ed.id)
	cx, cy, ch := ed.caretXY(ed.caret)
	color, sel := ts.color, ts.selectionColor()
	caretColor := style.Palette.Text
	if ts.caret.IsSet() {
		caretColor = ts.caret
	}
	placeholder := style.Palette.TextMuted
	if ts.placeholder.IsSet() {
		placeholder = ts.placeholder
	}
	last := ed.top
	p.Clip(Rect{r.X + bw, r.Y + bw, max(r.W-2*bw, 0), max(r.H-2*bw, 0)}, max(st.Radius-bw, 0), func() {
		ox, oy := x0-ed.scrollX, y0-ed.scrollY
		if ed.n() == 0 && ed.composing == "" && ed.placeholder != "" {
			pp, px := ed.params(ed.placeholder), ox
			if !ed.multi {
				// Aligned in the content box, as wide as its layout.
				pp.Width, pp.Align, px = max(caretRoom(w, caretW), 1), ed.align, x0
			}
			p.Text(e.text.Layout(pp), px, oy, placeholder)
		}
		a, b := ed.sel()
		rs := ed.ranges()
		cp := -1
		if ed.composing != "" {
			cp = ed.paraOf(ed.caret)
		}
		first := 0
		if ed.multi {
			// From the paragraph showing in the padding over the view.
			first = min(ed.top, ed.paraAt(ed.scrollY-ed.padT))
		}
		for k := first; k < len(ed.paras); k++ {
			py := ed.paraTop(k)
			if py > ed.scrollY+h+ed.padB {
				break
			}
			last = k
			pl := ed.layoutOf(k)
			pa, pb := ed.edges(k)
			y := oy + py
			if selected && a != b && b >= pa && a <= pb {
				// Each run selected, apart in the text's order as the
				// arrows may select them in text of both directions.
				for _, r := range rs {
					if r.End < pa || r.Start > pb {
						continue
					}
					la, lb := max(r.Start-pa, 0), min(r.End-pa, pb-pa)
					for _, s := range pl.SelectionOn(la, lb, r.End > pb) {
						p.Fill(Rect{ox + s.X, y + s.Y, s.W, s.H}, sel, 0)
					}
				}
			}
			p.Text(pl, ox, y, color)
			if k == cp {
				at := ed.caret - pa
				for _, s := range pl.Selection(at, at+utf8.RuneCountInString(ed.composing)) {
					p.Fill(Rect{ox + s.X, y + s.Y + s.H - 1.5, s.W, 1}, color, 0)
				}
			}
		}
		if caret && caretW > 0 && (a == b || ed.composing != "") {
			// On whole device pixels, as the system's fields draw it: a
			// width rounded, of one pixel at least, at a pixel's edge.
			sc := p.scale
			x := round((ox+cx)*sc) / sc
			p.Fill(Rect{x, oy + cy, max(round(caretW*sc), 1) / sc, max(ch, 1)}, caretColor, 0)
		}
	})
	if ed.multi {
		ed.forget(ed.top, last)
		if total := ed.height(); total > h+0.5 && h > 0 {
			const sw, inset = 6, 2
			th := max(h*h/total, 24)
			ty := r.Y + t + (h-th)*ed.scrollY/(total-h)
			p.Fill(Rect{r.X + r.W - sw - inset, ty, sw, th}, p.Theme().Scrollbar, sw/2)
		}
	}
}
