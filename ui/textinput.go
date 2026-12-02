package ui

import (
	"unicode/utf8"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/text"
)

// textEditor is a widget that input methods type into.
type textEditor interface {
	// insert replaces the selection, or the runes from to to, with s.
	insert(s string, replace bool, from, to int)
	// compose shows s as the text being composed, its caret at caret.
	compose(s string, caret int, replace bool, from, to int)
	inputState() platform.TextInputState
}

// textEvent types text into the focused editor.
func (e *engine) textEvent(ev platform.SurfaceEvent) {
	if ed := e.editor(); ed != nil {
		handle(func() { ed.insert(ev.Text, ev.Replace, ev.From, ev.To) })
	}
}

func (e *engine) compositionEvent(ev platform.SurfaceEvent) {
	if ed := e.editor(); ed != nil {
		handle(func() { ed.compose(ev.Text, ev.Caret, ev.Replace, ev.From, ev.To) })
	}
}

func (e *engine) editor() textEditor {
	if e.focused == 0 {
		return nil
	}
	x := e.ext[e.focused]
	if x == nil {
		return nil
	}
	ed, _ := x.widget.(textEditor)
	return ed
}

// updateTextInput tells the input method where the focused editor is.
func (e *engine) updateTextInput() {
	ed := e.editor()
	if ed == nil {
		if e.textInput != 0 {
			e.textInput = 0
			e.host.setTextInput(platform.TextInputState{})
		}
		return
	}
	e.textInput = e.focused
	e.host.setTextInput(ed.inputState())
}

// lineEditor is a TextInput's state.
type lineEditor struct {
	e     *engine
	id    nodeID
	value *Signal[string]
	// caret and anchor are the ends of the selection, in runes.
	caret, anchor int
	// composing is the text an input method composes at the caret.
	composing string
	// scroll is how far the text is moved left to show the caret.
	scroll      float32
	layout      *text.Layout
	pad         Edges
	placeholder string
	submit      func()
}

// TextInput returns a one-line text field editing value.
func TextInput(c *Context, value *Signal[string]) *TextInputElement {
	pad := Pad(5, 8)
	el := c.add(kindBox).baseStyle(Style{
		Padding: pad, MinHeight: 28, MinWidth: 80, Radius: 6, Overflow: Clip,
		Background: Palette.Background, BorderWidth: 1, BorderColor: Palette.Border, Cursor: CursorText,
		Focused:  &Style{BorderColor: Palette.Accent},
		Disabled: &Style{Opacity: Frac(0.45)},
	}).Role(RoleTextField)
	e := c.e
	id := el.id
	ed := &lineEditor{e: e, id: id, value: value, pad: pad}
	ed.caret = utf8.RuneCountInString(value.Peek())
	ed.anchor = ed.caret
	x := e.x(id)
	x.widget = ed
	e.n(id).flags |= flagTextInput | flagFocusable
	el.OnKey(ed.key)
	el.OnPointer(func(ev PointerEvent) {
		if ev.Kind != PointerPress && ev.Kind != PointerMove {
			return
		}
		i := ed.indexAt(ev.X)
		ed.caret = i
		if ev.Kind == PointerPress && ev.Mods&Shift == 0 {
			ed.anchor = i
		}
		if ev.Clicks >= 2 {
			ed.anchor, ed.caret = 0, utf8.RuneCountInString(ed.value.Peek())
		}
		ed.changed()
	})
	el.Draw(ed.draw)
	Effect(func() {
		s := value.Get()
		n := utf8.RuneCountInString(s)
		ed.caret, ed.anchor = min(ed.caret, n), min(ed.anchor, n)
		ed.layout = nil
		x.value = s
		e.mark(id, dirtyPaint|dirtyAccess)
	})
	// Its height is a line's.
	el.Children(func() {
		h := c.add(kindBox)
		h.baseStyle(Style{Height: Px(lineHeight(e))})
	})
	return &TextInputElement{Element: el, ed: ed}
}

// lineHeight returns the height of a line of the theme's text.
func lineHeight(e *engine) float32 {
	_, _, lh := e.text.Metrics(text.Style{Family: e.theme.Font, Size: e.theme.FontSize})
	return float32(int(lh + 0.999))
}

// TextInputElement is a TextInput.
type TextInputElement struct {
	Element
	ed *lineEditor
}

// Placeholder shows s while the input is empty.
func (t *TextInputElement) Placeholder(s string) *TextInputElement {
	t.ed.placeholder = s
	t.Element.c.e.x(t.id).label = s
	return t
}

// OnSubmit runs fn when Enter is pressed in the input.
func (t *TextInputElement) OnSubmit(fn func()) *TextInputElement {
	t.ed.submit = fn
	return t
}

func (ed *lineEditor) runes() []rune { return []rune(ed.value.Peek()) }

// shown returns the layout of the text shown, composition included.
func (ed *lineEditor) shown() *text.Layout {
	if ed.layout != nil {
		return ed.layout
	}
	s := ed.value.Peek()
	if ed.composing != "" {
		r := []rune(s)
		s = string(r[:ed.caret]) + ed.composing + string(r[ed.caret:])
	}
	ts := ed.e.textStyleOf(ed.id)
	ed.layout = ed.e.text.Layout(text.Params{Text: s, Style: ts.ts, NoWrap: true})
	return ed.layout
}

func (ed *lineEditor) indexAt(x float32) int {
	return ed.shown().IndexAt(x-ed.pad.Left-1+ed.scroll, 4)
}

// changed repaints the input and tells the input method.
func (ed *lineEditor) changed() {
	ed.layout = nil
	ed.e.mark(ed.id, dirtyPaint|dirtyAccess)
}

func (ed *lineEditor) sel() (int, int) {
	return min(ed.caret, ed.anchor), max(ed.caret, ed.anchor)
}

// replace puts s in place of the runes from a to b.
func (ed *lineEditor) replace(a, b int, s string) {
	r := ed.runes()
	a, b = max(0, min(a, len(r))), max(0, min(b, len(r)))
	if a > b {
		a, b = b, a
	}
	ed.value.Set(string(r[:a]) + s + string(r[b:]))
	ed.caret = a + utf8.RuneCountInString(s)
	ed.anchor = ed.caret
	ed.changed()
}

func (ed *lineEditor) insert(s string, replace bool, from, to int) {
	ed.composing = ""
	a, b := ed.sel()
	if replace {
		a, b = from, to
	}
	ed.replace(a, b, s)
}

func (ed *lineEditor) compose(s string, caret int, replace bool, from, to int) {
	if replace {
		a, b := from, to
		r := ed.runes()
		a, b = max(0, min(a, len(r))), max(0, min(b, len(r)))
		ed.value.Set(string(r[:a]) + string(r[b:]))
		ed.caret, ed.anchor = a, a
	} else if a, b := ed.sel(); a != b {
		ed.replace(a, b, "")
	}
	ed.composing = s
	ed.changed()
}

func (ed *lineEditor) inputState() platform.TextInputState {
	r := ed.e.absRect(ed.id)
	l := ed.shown()
	cx, cy, ch := l.Caret(ed.caret)
	return platform.TextInputState{
		Active: true,
		Caret:  rectF(Rect{r.X + ed.pad.Left + 1 + cx - ed.scroll, r.Y + ed.pad.Top + 1 + cy, 1, ch}),
		Text:   ed.value.Peek(), Start: ed.caret, End: ed.caret,
	}
}

func (ed *lineEditor) key(k KeyEvent) bool {
	r := ed.runes()
	shift := k.Mods&Shift != 0
	move := func(to int) {
		ed.caret = max(0, min(to, len(r)))
		if !shift {
			ed.anchor = ed.caret
		}
		ed.changed()
	}
	a, b := ed.sel()
	switch {
	case k.Key == KeyLeft && k.Mods&(Cmd|Alt) == 0:
		if a != b && !shift {
			move(a)
		} else {
			move(ed.caret - 1)
		}
	case k.Key == KeyRight && k.Mods&(Cmd|Alt) == 0:
		if a != b && !shift {
			move(b)
		} else {
			move(ed.caret + 1)
		}
	case k.Key == KeyHome || k.Key == KeyLeft && k.Mods&Cmd != 0:
		move(0)
	case k.Key == KeyEnd || k.Key == KeyRight && k.Mods&Cmd != 0:
		move(len(r))
	case k.Key == KeyBackspace:
		if a == b {
			a = max(a-1, 0)
		}
		ed.replace(a, b, "")
	case k.Key == KeyDelete:
		if a == b {
			b = min(b+1, len(r))
		}
		ed.replace(a, b, "")
	case k.Key == KeyA && k.Mods == Cmd:
		ed.anchor, ed.caret = 0, len(r)
		ed.changed()
	case (k.Key == KeyC || k.Key == KeyX) && k.Mods == Cmd:
		if a != b {
			if cb := ed.e.host.clipboard(); cb != nil {
				cb.WriteText(string(r[a:b]))
			}
			if k.Key == KeyX {
				ed.replace(a, b, "")
			}
		}
	case k.Key == KeyV && k.Mods == Cmd:
		if cb := ed.e.host.clipboard(); cb != nil {
			if s := cb.ReadText(); s != "" {
				ed.insert(s, false, 0, 0)
			}
		}
	case k.Key == KeyEnter && k.Mods == 0:
		if ed.submit != nil {
			ed.submit()
			return true
		}
		return false
	default:
		return false
	}
	return true
}

// draw paints the text, the selection and the caret.
func (ed *lineEditor) draw(p *Painter, r Rect) {
	e := ed.e
	l := ed.shown()
	x0, y0 := r.X+ed.pad.Left+1, r.Y+ed.pad.Top+1
	w := r.W - ed.pad.Left - ed.pad.Right - 2
	cx, _, ch := l.Caret(ed.caret)
	// Keep the caret in view.
	if cx-ed.scroll > w {
		ed.scroll = cx - w
	} else if cx < ed.scroll {
		ed.scroll = cx
	}
	focused := e.focused == ed.id
	p.Clip(Rect{x0, r.Y, w, r.H}, 0, func() {
		if a, b := ed.sel(); a != b && focused {
			for _, s := range l.Selection(a, b) {
				p.Fill(Rect{x0 + s.X - ed.scroll, y0 + s.Y, s.W, s.H}, Palette.Selection, 0)
			}
		}
		if ed.value.Peek() == "" && ed.composing == "" && ed.placeholder != "" {
			ts := e.textStyleOf(ed.id)
			pl := e.text.Layout(text.Params{Text: ed.placeholder, Style: ts.ts, NoWrap: true})
			p.Text(pl, x0, y0, Palette.TextMuted)
		} else {
			p.Text(l, x0-ed.scroll, y0, e.textStyleOf(ed.id).color)
		}
		if focused {
			p.Fill(Rect{x0 + cx - ed.scroll, y0, 1, max(ch, 1)}, Palette.Text, 0)
		}
	})
}
