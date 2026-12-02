package ui

import (
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/transfer"
)

// What a widget made outside this package needs of the engine beyond
// elements, styles and handlers: sizing its element's content itself,
// taking what input methods type, the clipboard's formats, opening links,
// and painting text of several colors. ui/richtext's editor is made of
// these.

// measureFunc sizes an element's content (Element.Measure).
type measureFunc func(maxW, maxH float32) (float32, float32)

func (f measureFunc) measureContent(maxW, maxH float32) (float32, float32) { return f(maxW, maxH) }

// Measure sizes the element's content with fn, in place of its children:
// fn returns the size of the content within maxW×maxH (1e30 for
// unbounded), to which the element's padding and border are added. It
// runs as the element lays out anew; call Relayout when what it measures
// changes. An element measured so has no other widget.
func (el Element) Measure(fn func(maxW, maxH float32) (w, h float32)) Element {
	if id := el.node(); id != 0 {
		el.c.e.x(id).widget = measureFunc(fn)
		el.c.e.mark(id, dirtyLayout|dirtyPaint)
	}
	return el
}

// Relayout lays the element out anew in the next frame, and paints it:
// its Measure function measures again. In a List, the list places its
// rows again, and the rows below move if its height changed. An element
// with a Placer places its children again, without laying out what is
// around it: as it scrolls, or what it shows changes.
func (el Element) Relayout() {
	if id := el.node(); id != 0 {
		e := el.c.e
		if x := e.ext[id]; x != nil {
			if p, ok := x.virt.(placesAlone); ok && p.placesAlone() {
				e.mark(id, dirtyWindow|dirtyPaint|dirtyAccess)
				return
			}
		}
		e.mark(id, dirtyLayout|dirtyPaint)
	}
}

// placesAlone is a virtual layout whose element places its children
// again without laying out what is around it (a Placer's). An interface,
// not the type, so that apps without Placers do not link them.
type placesAlone interface{ placesAlone() bool }

// TextClient is what an editor of its own, as ui/richtext's, gives its
// element (Element.TextClient) for input methods to type into it.
type TextClient interface {
	// InsertText puts s in place of the selection, or, with replace, of
	// the runes from to to of the text TextInputState last gave.
	InsertText(s string, replace bool, from, to int)
	// Compose shows s as the text an input method composes at the caret,
	// its own caret caret runes in; with replace, in place of the runes
	// from to to of the text TextInputState gave. An empty s ends it.
	Compose(s string, caret int, replace bool, from, to int)
	// EndComposition drops what is composed, as the element loses the
	// focus.
	EndComposition()
	// TextInputState tells input methods where the caret is, in the
	// window, and the text around it.
	TextInputState() TextInputState
}

// TextInputState is what input methods read of an editor: the caret's
// box in the window, the text around it (its paragraph), and the
// selection in that text, in runes.
type TextInputState struct {
	Caret      Rect
	Text       string
	Start, End int
	Multiline  bool
}

// textClient makes a TextClient the element's text editor.
type textClient struct{ tc TextClient }

func (c textClient) insert(s string, replace bool, from, to int) {
	c.tc.InsertText(s, replace, from, to)
}
func (c textClient) compose(s string, caret int, replace bool, from, to int) {
	c.tc.Compose(s, caret, replace, from, to)
}
func (c textClient) blur() { c.tc.EndComposition() }

// pointerOver asks the client for the cursor where the pointer is, if it
// tells one (PointerCursor).
func (c textClient) pointerOver(x, y float32) Cursor {
	if pc, ok := c.tc.(interface{ PointerCursor(x, y float32) Cursor }); ok {
		return pc.PointerCursor(x, y)
	}
	return 0
}
func (c textClient) inputState() platform.TextInputState {
	s := c.tc.TextInputState()
	return platform.TextInputState{Active: true, Caret: rectF(s.Caret), Text: s.Text, Start: s.Start, End: s.End,
		Traits: platform.TextTraits{Multiline: s.Multiline}}
}

// TextClient makes the element an editor that input methods type into,
// through tc: it takes the focus, and the keys and the text typed while
// it has it (OnKey hears the keys). A tc with a method PointerCursor(x, y
// float32) Cursor tells the cursor where the pointer is over the element
// or what is in it, at (x, y) in the element's box, 0 for the element's
// own: a hand over a link. One with a method Command(name string, run
// bool) bool takes the commands of the Edit and Format menus while it has
// the focus ("copy", "paste", "bold", "alignCenter"…, as
// platform.SurfaceCommand names them), which on macOS take their keys
// before OnKey hears them: it reports whether the command acts now, for
// the menu to enable its item, and does it when run is set.
func (el Element) TextClient(tc TextClient) Element {
	if id := el.node(); id != 0 {
		e := el.c.e
		e.x(id).widget = textClient{tc}
		e.n(id).flags |= flagTextInput | flagFocusable | flagClickable
		if _, ok := tc.(commander); ok && e.events[platform.SurfaceCommand] == nil {
			e.on(platform.SurfaceCommand, func(ev platform.SurfaceEvent) bool { return e.command(ev.Text, true) })
			e.on(platform.SurfaceCommandEnabled, func(ev platform.SurfaceEvent) bool { return e.command(ev.Text, false) })
		}
	}
	return el
}

// commander is a TextClient that takes the menus' commands.
type commander interface {
	Command(name string, run bool) bool
}

// command has the focused TextClient take a menu's command.
func (e *engine) command(name string, run bool) bool {
	ed := e.editor()
	c, ok := ed.(textClient)
	if !ok {
		return false
	}
	cm, ok := c.tc.(commander)
	if !ok {
		return false
	}
	took := false
	if run {
		handle(func() { took = cm.Command(name, true) })
	} else {
		took = cm.Command(name, false)
	}
	return took
}

// Focused reports whether the element has the keyboard focus.
func (el Element) Focused() bool {
	id := el.node()
	return id != 0 && el.c.e.focused == id
}

// FocusWithin reports whether the element or one inside it has the
// keyboard focus.
func (el Element) FocusWithin() bool {
	id := el.node()
	if id == 0 {
		return false
	}
	e := el.c.e
	for f := e.focused; f != 0; f = e.n(f).parent {
		if f == id {
			return true
		}
	}
	return false
}

// Clipboard is the system's clipboard, for widgets that copy and paste
// formats of their own beside text.
type Clipboard struct{ cb clipboard }

// dataClipboard is a clipboard that holds formats beside text: the
// system's, and a Tester's.
type dataClipboard interface {
	ReadData(formats []transfer.Format) (transfer.Data, error)
	WriteData(data transfer.Data, concealed bool, released func()) error
}

// Clipboard returns the window's clipboard.
func (c *Context) Clipboard() Clipboard { return Clipboard{c.e.host.clipboard()} }

// Text returns the text on the clipboard.
func (c Clipboard) Text() string {
	if c.cb == nil {
		return ""
	}
	return c.cb.ReadText()
}

// SetText puts s on the clipboard.
func (c Clipboard) SetText(s string) {
	if c.cb != nil {
		c.cb.WriteText(s)
	}
}

// Data returns what the clipboard holds in formats, as many of them as it
// has: all of them for none.
func (c Clipboard) Data(formats ...transfer.Format) transfer.Data {
	if d, ok := c.cb.(dataClipboard); ok {
		data, err := d.ReadData(formats)
		if err == nil {
			return data
		}
	}
	if s := c.Text(); s != "" {
		return transfer.TextData(s)
	}
	return transfer.Data{}
}

// SetData puts data on the clipboard, in each of its formats.
func (c Clipboard) SetData(data transfer.Data) {
	if d, ok := c.cb.(dataClipboard); ok && d.WriteData(data, false, nil) == nil {
		return
	}
	if b, err := data.Read(transfer.Text); err == nil {
		c.SetText(string(b))
	}
}

// OpenURL opens url in the system's browser.
func (c *Context) OpenURL(url string) { c.e.openURL(url) }

// TextColored paints a text laid out with ShapeText at (x, y), each glyph
// in the color colorAt gives the rune it shows (its first, in a cluster),
// or in c where it gives none.
func (p *Painter) TextColored(l *text.Layout, x, y float32, c Color, colorAt func(rune int) (Color, bool)) {
	p.glyphs(l, x, y, c, colorAt)
}

// Decorate paints the underline (under) and the strikethrough (strike) of
// the runes from from to to of l, laid out at (x, y), in c.
func (p *Painter) Decorate(l *text.Layout, x, y float32, from, to int, c Color, under, strike bool) {
	p.decorate(l, x, y, from, to, c, under, strike)
}

// ShapeText lays text out in a style, wrapping at width (0 for none),
// outside any window, in the system's font unless the style names one:
// for what an app sizes before it shows, as a chip drawn in a rich text.
// Paint it with Painter.Text.
func ShapeText(s string, st Style, width float32) *text.Layout {
	ts := text.Style{Family: st.Font, Size: st.FontSize, Weight: int(st.FontWeight), Italic: st.Italic, LineHeight: st.LineHeight}
	if ts.Size == 0 {
		ts.Size = defaultFontSize()
	}
	return text.Shared().Layout(text.Params{Text: s, Style: ts, Width: width})
}
