package ui

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/internal/l10n"
	"github.com/egoist/mygo/style"
)

// SearchField returns a field for searching, editing query: a magnifying
// glass, the text, and a button clearing it while it holds any, as
// Escape does then; an Escape in the empty field goes on to what holds
// it, as a dialog. It shows Search while empty, until Placeholder says
// otherwise, and assistive technology sees a search field; name it with
// Label. The clear button is no stop of Tab and leaves the focus in the
// field, as AppKit's.
//
//	ui.SearchField(app.query).Label("Search mail").OnSubmit(app.search)
func SearchField(query *Signal[string]) *TextInputElement {
	c := cur()
	input := TextInput(query)
	ed := input.ed
	ed.search = true
	input.baseStyle(inputStyle.With(Style{Padding: style.Pad(5, 26, 5, 28)}))
	input.Placeholder(l10n.Search())
	clear := func() {
		ed.replaceAll("")
	}
	ed.keys = func(k KeyEvent) bool {
		if k.Key != KeyEscape || k.Mods != 0 || ed.text == "" {
			return false
		}
		clear()
		return true
	}
	input.Children(func() {
		mark := Style{Position: style.Absolute, Top: style.Px(0), Bottom: style.Px(0), Justify: style.Center}
		c.add(kindBox).baseStyle(mark.With(Style{Left: style.Px(8), TextColor: style.Palette.TextMuted})).Children(func() {
			glass := c.add(kindBox).baseStyle(Style{Width: 14, Height: 14})
			id := glass.id
			glass.Draw(func(p *Painter, r Rect) {
				var path Path
				s := r.W / 14
				path.Circle(r.X+6*s, r.Y+6*s, 4.25*s)
				path.MoveTo(r.X+9.25*s, r.Y+9.25*s).LineTo(r.X+12.5*s, r.Y+12.5*s)
				p.StrokePath(&path, 1.5*s, c.e.textStyleOf(id).color)
			})
		})
		Show(func() bool { return query.Get() != "" }, func() {
			c.add(kindBox).baseStyle(mark.With(Style{Right: style.Px(6)})).Children(func() {
				x := c.add(kindBox).baseStyle(Style{
					Width: 16, Height: 16, Radius: 8, Background: style.Palette.TextMuted.Alpha(0.5), Cursor: style.CursorDefault,
					Hover: &Style{Background: style.Palette.TextMuted.Alpha(0.7)},
				}).Role(RoleButton).Label(l10n.Clear()).OnClick(clear)
				x.Draw(func(p *Painter, r Rect) { paintCross(p, r, 1.5, style.Palette.Background) })
			})
		})
	})
	return input
}

// paintCross paints an x across the middle of r, as of a button clearing
// or taking out something.
func paintCross(p *Painter, r Rect, width float32, color style.Color) {
	k := r.W * 0.3
	var x Path
	x.MoveTo(r.X+k, r.Y+k).LineTo(r.X+r.W-k, r.Y+r.H-k).MoveTo(r.X+r.W-k, r.Y+k).LineTo(r.X+k, r.Y+r.H-k)
	p.StrokePath(&x, width, color)
}

// suggestions is the list of what completes the text of an input, drawn
// below anchor, as Autocomplete's and TokenField's: the focus stays in
// the input, which passes it its arrows, Enter and Escape (key).
type suggestions struct {
	c      *Context
	anchor nodeID
	open   *Signal[bool]
	dm     *drawnMenu
	choose func(string)
}

func newSuggestions(c *Context, anchor nodeID, choose func(string)) *suggestions {
	s := &suggestions{c: c, anchor: anchor, open: NewSignal(false), choose: choose}
	OnCleanup(s.close)
	return s
}

// show shows items, none highlighted, or closes the list for none.
func (s *suggestions) show(items []string) {
	if len(items) == 0 {
		s.close()
		return
	}
	m := &Menu{}
	for _, it := range items {
		m.Item(it).OnClick(func() { s.choose(it) })
	}
	if s.dm != nil {
		s.dm.setMenu(m, -1)
		return
	}
	dm := &drawnMenu{c: s.c, m: m, list: true, keepFocus: true}
	dm.closed = func() {
		if s.dm == dm {
			s.dm = nil
		}
		s.open.Set(false)
	}
	dm.l = layer{flags: layerOutside | layerEscape | layerKeepFocus, anchor: s.anchor, place: Placement{Offset: 4}}
	s.dm = dm
	s.open.Set(true)
	dm.show(false)
	dm.panel.Style(Style{MinWidth: style.Px(s.c.e.n(s.anchor).w)})
}

func (s *suggestions) close() {
	if s.dm != nil {
		s.dm.close()
	}
}

// key takes the keys of the list while it shows: Up and Down move among
// the suggestions, Enter chooses the one highlighted, Escape closes it.
func (s *suggestions) key(k KeyEvent) bool {
	if s.dm == nil || k.Mods != 0 {
		return false
	}
	switch k.Key {
	case KeyDown, KeyUp:
		return s.dm.key(k)
	case KeyEnter:
		if hi := s.dm.hi.Peek(); hi >= 0 {
			s.dm.activate(hi, true)
			return true
		}
	case KeyEscape:
		s.dm.close()
		return true
	}
	return false
}

// readListNow returns the items of a ListValue, tracked: an effect
// reading them runs again as they change.
func readListNow[T any, V ListValue[T]](v V) []T {
	switch x := any(v).(type) {
	case []T:
		return x
	case func() []T:
		return x()
	case *Signal[[]T]:
		return x.Get()
	case *Memo[[]T]:
		return x.Get()
	}
	return nil
}

// matching returns the options containing query, ignoring case, those
// starting with it first.
func matching(options []string, query string) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	var starts, contains []string
	for _, o := range options {
		switch l := strings.ToLower(o); {
		case strings.HasPrefix(l, q):
			starts = append(starts, o)
		case strings.Contains(l, q):
			contains = append(contains, o)
		}
	}
	return append(starts, contains...)
}

// Autocomplete returns a text input editing value, which suggests below
// it those of suggestions containing what was typed, those starting with
// it first, as a city among those known; unlike a Combobox's, the value
// is what was typed, which need not be one of them. Up and Down move
// among them and Enter takes one, as does a click; Enter on none is the
// input's OnSubmit, and Escape closes them. suggestions is a slice, or a
// function, signal or memo giving one, which the suggestions follow as it
// changes. Name it with Label.
//
//	ui.Autocomplete(app.city, cities).Label("City")
func Autocomplete[V ListValue[string]](value *Signal[string], suggestions V) *TextInputElement {
	c := cur()
	e := c.e
	input := TextInput(value)
	input.Role(RoleComboBox)
	input.AutoComplete(AutoCompleteList)
	ed := input.ed
	// quiet is the text a suggestion taken set, which suggests nothing.
	var quiet *string
	s := newSuggestions(c, input.id, func(v string) {
		quiet = &v
		ed.replaceAll(v)
	})
	expands(input.Element, s.open.Get)
	ed.keys = s.key
	Effect(func() {
		v := value.Get()
		all := readListNow[string](suggestions)
		if q := quiet; q != nil {
			quiet = nil
			if *q == v {
				return
			}
		}
		if e.focused != input.id || strings.TrimSpace(v) == "" {
			Untrack(func() struct{} { s.close(); return struct{}{} })
			return
		}
		var shown []string
		for _, o := range matching(all, v) {
			if !strings.EqualFold(o, v) {
				shown = append(shown, o)
			}
		}
		Untrack(func() struct{} { s.show(shown); return struct{}{} })
	})
	input.OnFocus(func(in bool) {
		if !in {
			s.close()
		}
	})
	return input
}

// TokenFieldElement is a TokenField: the field, which Style lays out and
// Disabled disables, with methods for its input.
type TokenFieldElement struct {
	Element
	input *TextInputElement
	text  *Signal[string]
	// given says that the app matches the suggestions itself (Query).
	given *Signal[bool]
}

// Label names the field's input, which assistive technology sees.
func (t *TokenFieldElement) Label(s string) *TokenFieldElement {
	t.input.Label(s)
	return t
}

// Placeholder shows s in the input while it is empty.
func (t *TokenFieldElement) Placeholder(s string) *TokenFieldElement {
	t.input.Placeholder(s)
	return t
}

// Focus gives the input the keyboard focus.
func (t *TokenFieldElement) Focus() { t.input.Focus() }

// Query binds q to the text being typed in the field's input, for an app
// that looks suggestions up as the user types, as a mail's recipients in
// an address book: q follows typing, and what an input method composes
// comes as it is committed, as a text input's value does; adding a token
// clears it, and setting q sets the text. The app looks up what q holds,
// after a pause in typing if it likes (Context.After), and passes what it
// found as the field's suggestions, a signal or a function: the field
// shows them as given, in their order, leaving out only those already
// tokens, rather than those containing the text, so that a lookup folding
// accents finds Émile for "emile". With Query, assistive technology sees
// a combo box whose suggestions complete what was typed, even while there
// are none to show.
//
//	to := ui.TokenField(app.to, app.found).Label("To").Query(app.query)
func (t *TokenFieldElement) Query(q *Signal[string]) *TokenFieldElement {
	text := t.text
	if v := q.Peek(); v != text.Peek() {
		t.input.ed.replaceAll(v)
		t.input.ed.hist = textHistory{}
	}
	Watch(text.Get, func(v, _ string) { q.Set(v) })
	Watch(q.Get, func(v, _ string) {
		if v != text.Peek() {
			text.Set(v)
		}
	})
	t.input.Role(RoleComboBox)
	t.input.AutoComplete(AutoCompleteList)
	t.given.Set(true)
	return t
}

// tokenLooks are the looks of token fields.
type tokenLooks struct{ field, chip, remove, input Style }

var tokenLooksMade *tokenLooks

func tokenLooksOf() *tokenLooks {
	return looks(&tokenLooksMade, func() *tokenLooks {
		return &tokenLooks{
			field: inputStyle.With(Style{
				Direction: style.Horizontal, Align: style.Center, Gap: 4, Wrap: true, Padding: style.Pad(3, 4), Cursor: style.CursorText,
			}),
			chip: Style{
				Direction: style.Horizontal, Align: style.Center, Gap: 4, Padding: style.Pad(1, 4, 1, 8), NoShrink: true,
				Radius: 4, Background: style.Palette.SurfacePressed, NoWrap: true,
			},
			remove: Style{
				Width: 14, Height: 14, Radius: 4, TextColor: style.Palette.TextMuted, Cursor: style.CursorDefault,
				Hover: &Style{Background: style.Palette.SurfaceHover},
			},
			input: Style{Grow: 1, MinWidth: 80, MinHeight: 20, Padding: style.Pad(1, 2), Overflow: style.Clip, Cursor: style.CursorText},
		}
	})
}

// TokenField returns a field of tokens, as of tags or the recipients of a
// mail: tokens shows as chips, each with a button taking it out, before
// an input where Enter or a comma adds what was typed, and Backspace in
// it while empty takes out the last. The suggestions containing what was
// typed show below it, those starting with it first, leaving out those
// already tokens: Up and Down move among them, and Enter or a click adds
// one. suggestions is a slice, or a function, signal or memo giving one;
// with none (a nil slice) it suggests nothing, and assistive technology
// sees a text field rather than a combo box. Label names its input;
// Query binds what is being typed, for suggestions the app looks up as
// the user types.
//
//	ui.TokenField(app.tags, allTags).Label("Tags")
//
// The chips wrap onto more lines as they fill the field, the input
// taking the room left on the last line, or a line of its own.
func TokenField[V ListValue[string]](tokens *Signal[[]string], suggestions V) *TokenFieldElement {
	c := cur()
	e := c.e
	l := tokenLooksOf()
	text := NewSignal("")
	given := NewSignal(false)
	field := c.add(kindBox).baseStyle(l.field)
	t := &TokenFieldElement{Element: field, text: text, given: given}
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s != "" && !slices.Contains(tokens.Peek(), s) {
			tokens.Set(append(slices.Clip(tokens.Peek()), s))
		}
	}
	remove := func(tok string) {
		if at := slices.Index(tokens.Peek(), tok); at >= 0 {
			tokens.Set(slices.Delete(slices.Clone(tokens.Peek()), at, at+1))
		}
	}
	var input *TextInputElement
	field.Children(func() {
		For(tokens, func(s string) string { return s }, func(tok string) {
			c.add(kindBox).baseStyle(l.chip).Children(func() {
				Text(tok)
				x := c.add(kindBox).baseStyle(l.remove).Role(RoleButton).Label(l10n.RemoveToken(tok)).OnClick(func() { remove(tok) })
				e.x(x.id).keepFocus = true
				id := x.id
				x.Draw(func(p *Painter, r Rect) { paintCross(p, r, 1.25, e.textStyleOf(id).color) })
			})
		})
		input = TextInput(text)
		input.baseStyle(l.input)
	})
	t.input = input
	ed := input.ed
	if list, ok := any(suggestions).([]string); !ok || len(list) > 0 {
		input.Role(RoleComboBox)
		input.AutoComplete(AutoCompleteList)
	}
	clearText := func() { ed.replaceAll("") }
	s := newSuggestions(c, field.id, func(v string) {
		add(v)
		clearText()
	})
	expands(input.Element, s.open.Get)
	ed.keys = func(k KeyEvent) bool {
		if s.key(k) {
			return true
		}
		switch {
		case k.Mods != 0:
		case k.Key == KeyEnter && ed.composing == "":
			if strings.TrimSpace(ed.text) == "" {
				return false
			}
			add(ed.text)
			clearText()
			return true
		case k.Key == KeyBackspace && ed.text == "" && ed.composing == "":
			if n := len(tokens.Peek()); n > 0 {
				remove(tokens.Peek()[n-1])
			}
			return true
		}
		return false
	}
	// A comma adds what is before it.
	Watch(text.Get, func(v, _ string) {
		if !strings.Contains(v, ",") {
			return
		}
		parts := strings.Split(v, ",")
		for _, p := range parts[:len(parts)-1] {
			add(p)
		}
		ed.replaceAll(parts[len(parts)-1])
	})
	Effect(func() {
		v := text.Get()
		all := readListNow[string](suggestions)
		have := tokens.Get()
		asGiven := given.Get()
		if e.focused != input.id || strings.TrimSpace(v) == "" {
			Untrack(func() struct{} { s.close(); return struct{}{} })
			return
		}
		if !asGiven {
			all = matching(all, v)
		}
		var shown []string
		for _, o := range all {
			if !slices.Contains(have, o) {
				shown = append(shown, o)
			}
		}
		Untrack(func() struct{} { s.show(shown); return struct{}{} })
	})
	// The field shows the focus of its input, and a press in it beside
	// the chips gives the input the focus.
	input.OnFocus(func(in bool) {
		e.setState(field.id, stateFocused, in)
		if !in {
			s.close()
		}
	})
	field.OnClick(func() { e.setFocus(input.id, false) })
	e.x(field.id).keepFocus = true
	return t
}
