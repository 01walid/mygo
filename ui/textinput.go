package ui

import (
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// textEditor is a widget that input methods type into.
type textEditor interface {
	// insert replaces the selection, or the runes from to to, with s.
	insert(s string, replace bool, from, to int)
	// compose shows s as the text being composed, its caret at caret.
	compose(s string, caret int, replace bool, from, to int)
	inputState() platform.TextInputState
	// blur ends what is composed as the editor loses the focus.
	blur()
}

// textEvent types text into the focused editor.
func (e *engine) textEvent(ev platform.SurfaceEvent) {
	if ed := e.editor(); ed != nil {
		e.handle(func() { ed.insert(ev.Text, ev.Replace, ev.From, ev.To) })
	}
}

func (e *engine) compositionEvent(ev platform.SurfaceEvent) {
	if ed := e.editor(); ed != nil {
		e.handle(func() { ed.compose(ev.Text, ev.Caret, ev.Replace, ev.From, ev.To) })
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

// inputStyle is the look of text inputs and text areas.
var inputStyle = Style{
	Padding: style.Pad(5, 8), MinHeight: 28, MinWidth: 80, Radius: 6, Overflow: style.Clip,
	Background: style.Palette.Background, BorderWidth: 1, BorderColor: style.Palette.Border, Cursor: style.CursorText,
	Focused:  &Style{BorderColor: style.Palette.Accent},
	Disabled: &Style{Opacity: style.Frac(0.45)},
	Invalid:  &Style{BorderColor: style.Palette.Danger},
}

// TextInput returns a one-line text field editing value. It keeps the
// caret, the selection and its history of edits itself: typing sets
// value, and a value the app sets replaces the text and its history.
//
// Keys move the caret by characters, words (Option on macOS, Control
// elsewhere) and to the ends; Shift selects; Cmd+A, C, X, V, Z and
// Shift+Cmd+Z select all, copy, cut, paste, undo and redo.
func TextInput(value *Signal[string]) *TextInputElement {
	c := here()
	el := c.add(kindBox).baseStyle(inputStyle).Role(RoleTextField)
	ed := newTextEdit(c.e, el.id, value, false)
	return &TextInputElement{Element: el, ed: ed}
}

// TextInputElement is a TextInput.
type TextInputElement struct {
	Element
	ed *textEdit
}

// Placeholder shows s while the input is empty.
func (t *TextInputElement) Placeholder(s string) *TextInputElement {
	t.ed.setPlaceholder(s)
	return t
}

// OnSubmit runs fn when Enter is pressed in the input.
func (t *TextInputElement) OnSubmit(fn func()) *TextInputElement {
	t.ed.submit = fn
	return t
}

// ReadOnly keeps the text from being changed while on is true: it can
// still be selected and copied. It takes a bool, or a function, signal or
// memo giving one.
func (t *TextInputElement) ReadOnly[V BoolValue](v V) *TextInputElement {
	t.ed.setReadOnly(v)
	return t
}

// setPlaceholder shows s in the empty input, and names it.
func (ed *textEdit) setPlaceholder(s string) {
	ed.placeholder = s
	if x := ed.e.x(ed.id); x.label == "" || x.label == ed.placeholder {
		x.label = s
	}
	ed.e.mark(ed.id, dirtyPaint|dirtyAccess)
}

// setReadOnly binds whether the text can be changed.
func (ed *textEdit) setReadOnly[V BoolValue](v V) {
	bindBool(v, func(on bool) {
		ed.readOnly = on
		ed.e.mark(ed.id, dirtyPaint)
	})
}
