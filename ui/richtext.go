package ui

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/style"
)

// Span is a run of a RichText's text in a look of its own.
type Span struct {
	Text string
	// Style is the run's look over the text's: its text properties (Font,
	// FontSize, FontWeight, Italic, TextColor, LetterSpacing, Underline,
	// Strikethrough), and Background, which highlights it. Its Hover
	// applies, but for the font, while the pointer is on a link.
	Style Style
	// Link makes the run a link opening the URL in the browser when
	// clicked, OnClick one running fn: in the theme's accent, underlined
	// while the pointer is on it, unless Style says otherwise.
	Link    string
	OnClick func()
}

// Spans are the runs of a RichText.
type Spans []Span

// SpansValue is what RichText takes: spans, or a function, signal or
// memo giving them.
type SpansValue interface {
	~[]Span | func() []Span | *Signal[[]Span] | *Memo[[]Span]
}

// linkSpan is the look of a run that is a link.
var linkSpan = Style{TextColor: style.Palette.Accent, Hover: &Style{Underline: true}}

// RichText returns a text made of runs in looks of their own, which wrap
// together as one paragraph, or several at newlines:
//
//	ui.RichText(c, ui.Spans{
//		{Text: "Read "},
//		{Text: "the guide", Link: "https://example.com/guide"},
//		{Text: " to start, ", Style: ui.Style{FontWeight: s.Bold}},
//		{Text: "today", Style: ui.Style{Italic: true, TextColor: s.Palette.Danger}},
//	})
//
// A function, signal or memo of spans makes the text follow them. The
// element's Style is the text's, which the spans' styles go over.
func RichText[V SpansValue](c *Context, spans V) Element {
	el := c.add(kindText)
	e, id := c.e, el.id
	tn := e.textNode(id)
	set := func(s []Span) { tn.setSpans(s) }
	switch x := any(spans).(type) {
	case func() []Span:
		reactive.NewEffect(func() {
			s := x()
			reactive.Untrack(func() struct{} { set(s); return struct{}{} })
		})
	case *Signal[[]Span]:
		reactive.NewEffect(func() {
			s := x.Get()
			reactive.Untrack(func() struct{} { set(s); return struct{}{} })
		})
	case *Memo[[]Span]:
		reactive.NewEffect(func() {
			s := x.Get()
			reactive.Untrack(func() struct{} { set(s); return struct{}{} })
		})
	default:
		set(spansOf(spans))
	}
	return el
}

// spansOf returns a Spans or a []Span as a []Span.
func spansOf[V SpansValue](v V) []Span {
	switch x := any(v).(type) {
	case []Span:
		return x
	case Spans:
		return x
	}
	return nil
}

// textNode is the widget of a text with runs of their own (RichText), or
// one that can be selected (Selectable).
type textNode struct {
	e  *engine
	id nodeID

	// spans are the runs, ends where each ends, in runes, and enc their
	// fonts as text.EncodeSpans writes them.
	spans []Span
	ends  []int
	enc   string
	links bool
	// hover is the link the pointer is on, press the one it pressed, -1
	// for none.
	hover, press int

	// selectable lets the pointer select the text; caret and anchor are
	// the ends of the selection, unit, from and to what a press selected,
	// as in a text input.
	selectable    bool
	caret, anchor int
	unit          int
	from, to      int
	b             *text.Boundaries
}

// textNode returns the widget of the text node id, made on first use.
func (e *engine) textNode(id nodeID) *textNode {
	x := e.x(id)
	if tn, ok := x.widget.(*textNode); ok {
		return tn
	}
	tn := &textNode{e: e, id: id, hover: -1, press: -1}
	x.widget = tn
	x.onPointer = tn.pointer
	x.onHover = tn.hovered
	return tn
}

// setSpans makes s the runs of the text.
func (tn *textNode) setSpans(s []Span) {
	e := tn.e
	if e.n(tn.id).flags&flagRemoved != 0 {
		return
	}
	tn.spans = s
	tn.ends = tn.ends[:0]
	var b strings.Builder
	var runs []text.Span
	fonts, links := false, false
	end := 0
	for _, sp := range s {
		b.WriteString(sp.Text)
		end += utf8.RuneCountInString(sp.Text)
		tn.ends = append(tn.ends, end)
		st := sp.Style
		run := text.Span{End: end, Family: st.Font, Size: st.FontSize, Weight: int(st.FontWeight),
			Italic: st.Italic, LetterSpacing: st.LetterSpacing}
		if k := len(runs) - 1; k >= 0 && sameFont(runs[k], run) {
			// One run of a font, however many colors: spans that differ in
			// color alone, as text fading in, shape as one.
			runs[k].End = end
		} else {
			runs = append(runs, run)
		}
		fonts = fonts || st.Font != "" || st.FontSize != 0 || st.FontWeight != 0 || st.Italic || st.LetterSpacing != 0
		links = links || sp.Link != "" || sp.OnClick != nil
	}
	enc := ""
	if fonts {
		enc = text.EncodeSpans(runs)
	}
	tn.links = links
	if links {
		e.n(tn.id).flags |= flagClickable | flagHovers
	}
	str := b.String()
	if str == e.texts[tn.id] && enc == tn.enc && e.tcache[tn.id].ok {
		// The same text in the same fonts, as spans fading in: it paints
		// in its new colors, keeping its shape, its selection and the
		// link the pointer is on.
		e.mark(tn.id, dirtyPaint)
		return
	}
	tn.enc = enc
	tn.hover, tn.press = -1, -1
	tn.b = nil
	e.texts[tn.id] = str
	e.tcache[tn.id].ok = false
	tn.caret, tn.anchor = 0, 0
	e.mark(tn.id, dirtyText|dirtyLayout|dirtyPaint|dirtyAccess)
}

func (tn *textNode) spanParams() string { return tn.enc }

// sameFont reports whether two runs are in the same font.
func sameFont(a, b text.Span) bool {
	a.End = b.End
	return a == b
}

// spanAt returns the run holding rune i, -1 for none.
func (tn *textNode) spanAt(i int) int {
	k := sort.SearchInts(tn.ends, i+1)
	if k >= len(tn.spans) {
		return -1
	}
	return k
}

// spanStyle returns the look of run k: a link's, and its Hover's while
// the pointer is on it.
func (tn *textNode) spanStyle(k int) Style {
	sp := &tn.spans[k]
	st := sp.Style
	if sp.Link != "" || sp.OnClick != nil {
		st = linkSpan.With(st)
	}
	if k == tn.hover && st.Hover != nil {
		st = st.With(*st.Hover)
	}
	return st
}

// layout returns the text's layout, as it painted last.
func (tn *textNode) layout() (*text.Layout, float32, float32) {
	e := tn.e
	n := e.n(tn.id)
	l, t, r, _ := e.style(tn.id).edges()
	return e.shape(tn.id, max(n.w-l-r, 0)), l, t
}

// linkAt returns the link at (x, y) in the element, -1 for none.
func (tn *textNode) linkAt(x, y float32) int {
	if !tn.links {
		return -1
	}
	lay, l, t := tn.layout()
	x, y = x-l, y-t
	start := 0
	for k, sp := range tn.spans {
		end := tn.ends[k]
		if sp.Link != "" || sp.OnClick != nil {
			for _, r := range lay.Selection(start, end) {
				if x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
					return k
				}
			}
		}
		start = end
	}
	return -1
}

// pointerOver follows the pointer over the text: on a link, it is the
// link's, which shows it so.
func (tn *textNode) pointerOver(x, y float32) style.Cursor {
	k := tn.linkAt(x, y)
	if k != tn.hover {
		tn.hover = k
		tn.e.mark(tn.id, dirtyPaint)
	}
	if k >= 0 {
		return style.CursorPointer
	}
	return 0
}

func (tn *textNode) hovered(in bool) {
	if !in && tn.hover >= 0 {
		tn.hover = -1
		tn.e.mark(tn.id, dirtyPaint)
	}
}

// pointer follows a press: on a link, a release on it opens it; elsewhere
// it selects, as in a text input.
func (tn *textNode) pointer(ev PointerEvent) {
	e := tn.e
	switch ev.Kind {
	case PointerPress:
		tn.press = tn.linkAt(ev.X, ev.Y)
		if tn.press >= 0 || !tn.selectable || ev.Button != 0 {
			return
		}
		e.setFocus(tn.id, false)
		i := tn.indexAt(ev.X, ev.Y)
		tn.unit = max(1, min(ev.Clicks, 3))
		if ev.Mods&Shift != 0 && tn.unit == 1 {
			tn.caret = i
			tn.from, tn.to = tn.anchor, tn.anchor
		} else {
			tn.from, tn.to = tn.unitAt(i, tn.unit)
			tn.anchor, tn.caret = tn.from, tn.to
		}
		e.mark(tn.id, dirtyPaint)
	case PointerMove:
		if tn.press >= 0 || !tn.selectable || tn.unit == 0 {
			return
		}
		a, b := tn.unitAt(tn.indexAt(ev.X, ev.Y), tn.unit)
		if a < tn.from {
			tn.anchor, tn.caret = tn.to, a
		} else {
			tn.anchor, tn.caret = tn.from, max(b, tn.to)
		}
		e.mark(tn.id, dirtyPaint)
	case PointerRelease, PointerCancel:
		k := tn.press
		tn.press, tn.unit = -1, 0
		if ev.Kind == PointerRelease && k >= 0 && tn.linkAt(ev.X, ev.Y) == k {
			sp := tn.spans[k]
			if sp.OnClick != nil {
				sp.OnClick()
			} else {
				e.openURL(sp.Link)
			}
		}
	}
}

// indexAt returns the rune closest to (x, y) in the element.
func (tn *textNode) indexAt(x, y float32) int {
	lay, l, t := tn.layout()
	return lay.IndexAt(x-l, y-t)
}

// unitAt returns what a press at rune i selects: the place, the word
// around it or the paragraph.
func (tn *textNode) unitAt(i, unit int) (int, int) {
	s := []rune(tn.e.texts[tn.id])
	switch unit {
	case 2:
		if len(s) == 0 {
			return 0, 0
		}
		if tn.b == nil {
			tn.b = &text.Boundaries{}
			tn.b.Reset(s)
		}
		return tn.b.WordAt(min(i, len(s)-1))
	case 3:
		a, b := i, i
		for a > 0 && s[a-1] != '\n' {
			a--
		}
		for b < len(s) && s[b] != '\n' {
			b++
		}
		if b < len(s) {
			b++ // its newline
		}
		return a, b
	}
	return i, i
}

func (tn *textNode) sel() (int, int) { return min(tn.caret, tn.anchor), max(tn.caret, tn.anchor) }

// key copies and selects the text while it has the focus.
func (tn *textNode) key(k KeyEvent) bool {
	runes := []rune(tn.e.texts[tn.id])
	n := len(runes)
	tn.caret, tn.anchor = min(tn.caret, n), min(tn.anchor, n)
	a, b := tn.sel()
	switch {
	case k.Key == KeyC && k.Mods == Cmd:
		if a == b {
			return false
		}
		if cb := tn.e.host.clipboard(); cb != nil {
			cb.WriteText(string(runes[a:b]))
		}
	case k.Key == KeyA && k.Mods == Cmd:
		tn.anchor, tn.caret = 0, n
	case (k.Key == KeyLeft || k.Key == KeyRight) && k.Mods == Shift:
		if k.Key == KeyLeft {
			tn.caret = max(tn.caret-1, 0)
		} else {
			tn.caret = min(tn.caret+1, n)
		}
	default:
		return false
	}
	tn.e.mark(tn.id, dirtyPaint)
	return true
}

// focus drops the selection as the text loses the focus.
func (tn *textNode) focus(in bool) {
	if !in && tn.caret != tn.anchor {
		tn.caret, tn.anchor = 0, 0
		tn.e.mark(tn.id, dirtyPaint)
	}
}

// paintText paints the selection, the runs' backgrounds, the glyphs in
// the runs' colors, and their lines.
func (tn *textNode) paintText(p *Painter, l *text.Layout, x, y float32, ts *textStyle) {
	e := tn.e
	if a, b := tn.sel(); a != b && e.focused == tn.id {
		for _, r := range l.Selection(a, b) {
			p.Fill(Rect{x + r.X, y + r.Y, r.W, r.H}, style.Palette.Selection, 0)
		}
	}
	if len(tn.spans) == 0 {
		p.Text(l, x, y, ts.color)
		p.decorate(l, x, y, 0, len(l.Runes), ts.color, ts.underline, ts.strike)
		return
	}
	start := 0
	for k := range tn.spans {
		if st := tn.spanStyle(k); st.Background.IsSet() {
			for _, r := range l.Selection(start, tn.ends[k]) {
				p.Fill(Rect{x + r.X, y + r.Y, r.W, r.H}, st.Background, 0)
			}
		}
		start = tn.ends[k]
	}
	// The runs' colors, worked out once per paint.
	colors := make([]style.Color, len(tn.spans))
	for k := range tn.spans {
		colors[k] = ts.color
		if c := tn.spanStyle(k).TextColor; c.IsSet() {
			colors[k] = c
		}
	}
	p.glyphs(l, x, y, ts.color, func(cluster int) (style.Color, bool) {
		if k := tn.spanAt(cluster); k >= 0 {
			return colors[k], true
		}
		return style.Color{}, false
	})
	start = 0
	for k := range tn.spans {
		st := tn.spanStyle(k)
		p.decorate(l, x, y, start, tn.ends[k], colors[k], ts.underline || st.Underline, ts.strike || st.Strikethrough)
		start = tn.ends[k]
	}
}

// Selectable lets the text be selected with the pointer, by dragging, a
// double press (a word) or a triple press (a paragraph), and copied with
// Cmd+C; Cmd+A selects it all. The selection goes as another element
// takes the focus. It applies to Text, Textf and RichText, within the one
// element.
func (el Element) Selectable() Element {
	id := el.node()
	if id == 0 || el.c.e.n(id).kind != kindText {
		return el
	}
	e := el.c.e
	tn := e.textNode(id)
	tn.selectable = true
	x := e.x(id)
	x.onKey = tn.key
	x.onFocus = tn.focus
	n := e.n(id)
	n.flags |= flagClickable
	// The text cursor, under the app's style.
	cur := Style{Cursor: style.CursorText}
	n.base = e.styles.intern(cur.With(*e.styles.get(n.base)))
	e.setStyle(id, e.styles.intern(cur.With(*e.styles.get(n.style))))
	return el
}
