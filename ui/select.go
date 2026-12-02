package ui

import (
	"strings"

	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
)

// readList returns the items of a ListValue as they are now.
func readList[T any, V ListValue[T]](v V) []T {
	switch x := any(v).(type) {
	case []T:
		return x
	case func() []T:
		return reactive.Untrack(x)
	case *Signal[[]T]:
		return x.Peek()
	case *Memo[[]T]:
		return reactive.Untrack(x.Get)
	}
	return nil
}

// selectStyle is the look of a select's button.
func selectStyle() Style {
	return buttonStyle.With(Style{Justify: style.Start, MinWidth: 120, Padding: style.Pad(5, 8, 5, 10)})
}

// Select returns a drop-down choosing one of options into selected: a
// click on it, or Enter, Space, Up or Down while it has the focus, opens
// the options below it, where the arrows, Home, End and the first letters
// of an option move among them and Enter, Space or a click chooses one;
// Escape closes them, and a press outside closes them and goes no
// further, as the system's pop-up menus do. options is a slice, or a
// function, signal or memo giving one, read as the options open.
//
//	ui.Select(c, plan, []string{"Free", "Pro", "Team"}).Label("Plan")
//
// The options show above the select where there is no room below it,
// scroll when there are more than the window has room for, and give the
// focus back to the select as they close.
func Select[V ListValue[string]](c *Context, selected *Signal[string], options V) Element {
	e := c.e
	el := c.add(kindBox).baseStyle(selectStyle()).Focusable().Role(RolePopUpButton)
	id := el.id
	open := NewSignal(false)
	var dm *drawnMenu
	expands(el, open.Get)
	Effect(func() {
		v := selected.Get()
		if e.n(id).flags&flagRemoved == 0 {
			e.x(id).value = v
			e.mark(id, dirtyAccess)
		}
	})
	el.Children(func() {
		Text(c, selected).Style(Style{Grow: 1})
		Text(c, "▾").Style(mutedStyle())
	})
	show := func(keys bool) {
		if dm != nil {
			dm.close()
			return
		}
		opts := readList[string](options)
		m := &Menu{}
		hi := -1
		cur := selected.Peek()
		for i, o := range opts {
			m.Item(o).Radio(o == cur).OnClick(func() { selected.Set(o) })
			if o == cur {
				hi = i
			}
		}
		if len(opts) == 0 {
			return
		}
		dm = &drawnMenu{c: c, m: m, list: true, closed: func() { dm = nil; open.Set(false) }}
		dm.l = layer{flags: layerOutside | layerSwallow | layerEscape, anchor: id, place: Placement{Offset: 4}}
		dm.hi = NewSignal(hi)
		open.Set(true)
		dm.show(keys && hi < 0)
		// As wide as the select at least.
		dm.panel.Style(Style{MinWidth: style.Px(e.n(id).w)})
	}
	OnCleanup(func() {
		if dm != nil {
			dm.close()
		}
	})
	el.OnClick(func() { show(false) })
	el.OnKey(func(k KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch k.Key {
		case KeyEnter, KeySpace, KeyUp, KeyDown:
			show(true)
			return true
		}
		return false
	})
	return el
}

// Combobox returns a field choosing selected among options, as typing
// filters them: the field shows the choice, and what is typed in it shows
// the options matching it below it, those starting with it first; a
// click on the field or Down shows them all. Up and Down move among them,
// Enter or a click chooses one, Escape closes them, and the field shows
// the choice again as it loses the focus. The field keeps the focus while
// the user types and chooses.
//
//	ui.Combobox(c, font, fonts).Label("Font")
func Combobox[V ListValue[string]](c *Context, selected *Signal[string], options V) *TextInputElement {
	e := c.e
	text := NewSignal(selected.Peek())
	open := NewSignal(false)
	var dm *drawnMenu
	// quiet is the text the combobox set itself, which shows no options,
	// until the effect following the text saw it.
	var quiet *string
	setText := func(s string) {
		if s != text.Peek() {
			quiet = &s
			text.Set(s)
		}
	}
	var input *TextInputElement
	choose := func(o string) {
		selected.Set(o)
		setText(o)
	}
	menuOf := func(filter string) (*Menu, int) {
		opts := readList[string](options)
		f := strings.ToLower(filter)
		var first, rest []string
		for _, o := range opts {
			l := strings.ToLower(o)
			switch {
			case strings.HasPrefix(l, f):
				first = append(first, o)
			case strings.Contains(l, f):
				rest = append(rest, o)
			}
		}
		m := &Menu{}
		hi := -1
		cur := selected.Peek()
		for i, o := range append(first, rest...) {
			m.Item(o).Radio(o == cur).OnClick(func() { choose(o) })
			if o == cur && filter == "" {
				hi = i
			}
		}
		if filter != "" && len(m.items) > 0 {
			hi = 0
		}
		return m, hi
	}
	show := func(filter string) {
		m, hi := menuOf(filter)
		if len(m.items) == 0 {
			if dm != nil {
				dm.close()
			}
			return
		}
		if dm != nil {
			dm.setMenu(m, hi)
			return
		}
		dm = &drawnMenu{c: c, m: m, list: true, keepFocus: true, closed: func() { dm = nil; open.Set(false) }}
		dm.l = layer{flags: layerOutside | layerEscape | layerKeepFocus, anchor: input.id, place: Placement{Offset: 4}}
		dm.hi = NewSignal(hi)
		open.Set(true)
		dm.show(false)
		dm.panel.Style(Style{MinWidth: style.Px(e.n(input.id).w)})
		if hi >= 0 {
			dm.setHi(hi, true)
		}
	}
	box := Box(c)
	box.Children(func() { input = TextInput(c, text) })
	input.Role(RoleComboBox)
	expands(input.Element, open.Get)
	// What is typed shows the options matching it.
	Effect(func() {
		s := text.Get()
		if q := quiet; q != nil {
			quiet = nil
			if *q == s {
				return
			}
		}
		if e.focused != input.id {
			return
		}
		Untrack(func() struct{} { show(s); return struct{}{} })
	})
	// The choice changed elsewhere shows in the field.
	Effect(func() {
		s := selected.Get()
		Untrack(func() struct{} { setText(s); return struct{}{} })
	})
	OnCleanup(func() {
		if dm != nil {
			dm.close()
		}
	})
	input.OnClick(func() {
		if dm == nil {
			show("")
		}
	})
	input.OnFocus(func(in bool) {
		if !in {
			if dm != nil {
				dm.close()
			}
			setText(selected.Peek())
		}
	})
	// The keys the field leaves.
	box.OnKey(func(k KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		switch k.Key {
		case KeyDown, KeyUp:
			if dm == nil {
				show("")
				return true
			}
			return dm.key(k)
		case KeyEnter:
			if dm != nil && dm.hi.Peek() >= 0 {
				dm.activate(dm.hi.Peek(), true)
				return true
			}
		case KeyEscape:
			if dm != nil {
				dm.close()
				return true
			}
		}
		return false
	})
	return input
}
