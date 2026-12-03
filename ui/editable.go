package ui

import (
	"strings"

	"github.com/egoist/mygo/style"
)

// editableLooks are the looks of an EditableText: its text, and the input
// in its place while it is edited, of the same size.
type editableLooks struct{ box, text, input Style }

var editableLooksMade *editableLooks

func editableLooksOf() *editableLooks {
	return looks(&editableLooksMade, func() *editableLooks {
		edge := Style{Padding: style.Pad(2, 4), BorderWidth: 1, Radius: 4, Grow: 1, MinWidth: 0, MinHeight: 22}
		return &editableLooks{
			box:  Style{Direction: style.Horizontal, Align: style.Center, MinWidth: 0},
			text: edge.With(Style{BorderColor: style.Transparent}),
			input: edge.With(Style{
				MinWidth: 80, Overflow: style.Clip, Cursor: style.CursorText,
				Background: style.Palette.Background, BorderColor: style.Palette.Accent,
			}),
		}
	})
}

// EditableText shows value as a text that the user edits in place, as a
// file's name in Finder: a double click on it, or Enter while it has the
// focus, shows a text input of it in its place, with the text before its
// extension selected. Enter keeps what was typed, as moving the focus
// away does, and Escape goes back; value changes only as editing ends.
// It takes the focus, as Tab and a click give it.
//
//	ui.EditableText(doc.title)
func EditableText(value *Signal[string]) Element {
	c := cur()
	e := c.e
	l := editableLooksOf()
	editing := NewSignal(false)
	el := c.add(kindBox).baseStyle(l.box)
	id := el.id
	start := func() bool {
		if editing.Peek() || e.disabledIn(id, 0) {
			return false
		}
		editing.Set(true)
		return true
	}
	el.OnPointer(func(ev PointerEvent) {
		if ev.Kind == PointerPress && ev.Button == 0 && ev.Clicks == 2 {
			start()
		}
	})
	el.Children(func() {
		Show(editing, func() {
			draft := NewSignal(value.Peek())
			input := TextInput(draft)
			input.baseStyle(l.input)
			ed := input.ed
			// done ends editing, keeping what was typed or not; back gives
			// the focus back to the text.
			done := func(keep, back bool) {
				if !editing.Peek() {
					return
				}
				if keep {
					value.Set(draft.Peek())
				}
				editing.Set(false)
				if back {
					e.setFocus(id, true)
				}
			}
			input.OnSubmit(func() { done(true, true) })
			ed.keys = func(k KeyEvent) bool {
				if k.Key == KeyEscape && k.Mods == 0 {
					done(false, true)
					return true
				}
				return false
			}
			// The focus went elsewhere: what was typed stays.
			input.OnFocus(func(in bool) {
				if !in {
					done(true, false)
				}
			})
			// The name before its extension, as Finder selects.
			end := len(ed.runes)
			if dot := strings.LastIndexByte(ed.text, '.'); dot > 0 {
				end = len([]rune(ed.text[:dot]))
			}
			ed.anchor, ed.caret = 0, end
			e.setFocus(input.id, true)
		}, func() {
			c.add(kindBox).baseStyle(l.text).Children(func() {
				Text(value).Style(Style{NoWrap: true})
			})
		})
	})
	el.Focusable().OnKey(func(k KeyEvent) bool {
		return k.Key == KeyEnter && k.Mods == 0 && start()
	})
	return el
}
