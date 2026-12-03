package ui

import (
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// toggleLooks are the looks of toggles, radio buttons and check box
// groups, under the app's, made as the first is.
type toggleLooks struct {
	toggle, toggleBase, radio, radioBase, dot, dotOn, group, checks Style
}

var toggleLooksMade *toggleLooks

func toggleLooksOf() *toggleLooks {
	return looks(&toggleLooksMade, func() *toggleLooks {
		return &toggleLooks{
			toggle: buttonStyle.With(Style{
				NoShrink: true, NoWrap: true,
				Checked: &Style{Background: style.Palette.SurfacePressed},
			}),
			toggleBase: Style{Direction: style.Horizontal, Align: style.Center, Justify: style.Center, NoShrink: true},
			radioBase:  Style{Direction: style.Horizontal, Align: style.Center, NoShrink: true},
			radio:      Style{Direction: style.Horizontal, Align: style.Center, NoShrink: true, Gap: 8, Cursor: style.CursorDefault},
			dot: Style{
				Width: 16, Height: 16, Radius: 8, NoShrink: true,
				Background: style.Palette.Background, BorderWidth: 1, BorderColor: style.Palette.Border,
				Hover: &Style{BorderColor: style.Palette.Accent},
			},
			dotOn:  Style{Background: style.Palette.Accent, BorderColor: style.Palette.Accent},
			group:  Style{Gap: 8, NoShrink: true},
			checks: Style{Gap: 8, Padding: style.Pad(0, 0, 0, 24)},
		}
	})
}

// ToggleBase returns a toggle button without a look: a row that turns on
// over when clicked, or with Space or Enter while it has the focus, and
// that assistive technology sees as a toggle button, pressed while on
// holds true. Toggle is ToggleBase with the theme's look; give it
// children and a Style of your own.
func ToggleBase(on *Signal[bool]) Element {
	return toggleBase(cur(), on)
}

func toggleBase(c *Context, on *Signal[bool]) Element {
	el := c.add(kindBox).baseStyle(toggleLooksOf().toggleBase).Focusable().Role(RoleToggleButton).Checked(on)
	el.OnClick(func() { on.Set(!on.Peek()) })
	return el
}

// Toggle returns a button that stays pressed while on holds true, as Bold
// in an editor's toolbar: a click presses it or lets it go, as do Space
// and Enter while it has the focus. Give it other content, such as an
// icon, with Children and an empty label, and name it with Label:
//
//	ui.Toggle(app.bold, "").Label("Bold").Children(func() { ui.Icon(boldIcon) })
//
// It shows its Checked style while pressed.
func Toggle(on *Signal[bool], label string) Element {
	c := cur()
	el := toggleBase(c, on).baseStyle(toggleLooksOf().toggle)
	if label != "" {
		el.Label(label).Children(func() { Text(label) })
	}
	return el
}

// ToggleGroup returns a row of the toggles and buttons that fn makes,
// drawn joined as the segments of one control, as Bold, Italic and
// Underline. They are one stop of Tab, among which the arrows move the
// focus, round, and Home and End to the first and the last; Tab comes
// back to the one it left. Name the group with Label.
//
//	ui.ToggleGroup(func() {
//		ui.Toggle(app.bold, "B").Label("Bold")
//		ui.Toggle(app.italic, "I").Label("Italic")
//	}).Label("Style")
func ToggleGroup(fn func()) Element {
	c := cur()
	e := c.e
	cl := choiceLooksOf()
	el := c.add(kindBox).baseStyle(cl.segmented).Role(RoleGroup)
	id := el.id
	el.Children(fn)
	// The toggles and buttons fn made take the look of segments, but
	// for those the app styled.
	tl := toggleLooksOf()
	toggle, button := e.styles.intern(tl.toggle), e.styles.intern(buttonStyle)
	segment := e.styles.intern(cl.segment.With(Style{Checked: tl.segmentOn()}))
	e.eachShown(id, func(n nodeID) {
		nd := e.n(n)
		if n == id || nd.base != toggle && nd.base != button {
			return
		}
		if nd.style == nd.base {
			e.setStyle(n, segment)
		}
		nd.base = segment
	})
	members := e.roving(id)
	if len(members) > 0 {
		e.rove(members, members[0])
	}
	el.OnKey(func(k KeyEvent) bool { return e.groupKey(id, k, false) })
	return el
}

// segmentOn is how a toggle that is on looks as a segment: raised from
// the track, as the segment chosen of a Segmented.
func (l *toggleLooks) segmentOn() *Style {
	return choiceLooksOf().segment.Checked
}

// roving returns the members of the group id that take the focus: the
// elements inside it that do, but those disabled.
func (e *engine) roving(id nodeID) []nodeID {
	var items []nodeID
	e.eachShown(id, func(n nodeID) {
		if f := e.n(n).flags; n != id && f&(flagFocusable|flagTextInput) != 0 && f&flagDisabled == 0 {
			items = append(items, n)
		}
	})
	return items
}

// rove makes at the one of members that Tab stops at, the others taking
// the focus only from the arrows or a press: the group is one stop of
// Tab, as ARIA's roving tab index.
func (e *engine) rove(members []nodeID, at nodeID) {
	for _, m := range members {
		if e.n(m).flags&flagRemoved == 0 {
			e.x(m).noTab = m != at
		}
	}
}

// groupKey moves the focus among the members of the group id as the
// arrows ask, round, and Home and End to the ends; choose clicks the
// member it moves to, as a radio group chooses. It reports whether it
// took the key.
func (e *engine) groupKey(id nodeID, k KeyEvent, choose bool) bool {
	if k.Mods != 0 {
		return false
	}
	items := e.roving(id)
	at := -1
	for i, n := range items {
		if e.within(e.focused, n) {
			at = i
		}
	}
	if at < 0 {
		return false
	}
	n := len(items)
	var to int
	switch k.Key {
	case KeyRight, KeyDown, KeyLeft, KeyUp:
		by := 1
		if k.Key == KeyLeft || k.Key == KeyUp {
			by = -1
		}
		to = at + by
		if to < 0 || to >= n {
			if e.inToolbar(id) {
				// Past its ends, a group in a toolbar leaves the arrows
				// to it.
				return false
			}
			to = (to + n) % n
		}
	case KeyHome:
		to = 0
	case KeyEnd:
		to = n - 1
	default:
		return false
	}
	e.setFocus(items[to], true)
	e.reveal(items[to])
	if choose {
		e.activate(items[to])
	} else {
		e.rove(items, items[to])
	}
	return true
}

// inToolbar reports whether id is inside a Toolbar.
func (e *engine) inToolbar(id nodeID) bool {
	for a := e.n(id).parent; a != 0; a = e.n(a).parent {
		if x := e.ext[a]; x != nil && x.role == RoleToolbar {
			return true
		}
	}
	return false
}

// radioOn is the widget of a radio button: whether it is the one chosen.
type radioOn struct{ on *Memo[bool] }

// RadioBase returns a radio button without a look: a row that chooses
// value into selected when clicked, or with Space or Enter while it has
// the focus, and that assistive technology sees as a radio button, on
// while selected holds value. Radio is RadioBase with the theme's look;
// give it children and a Style of your own, whose Checked style shows
// while it is on.
func RadioBase[T comparable](selected *Signal[T], value T) Element {
	el, _ := radioBase(cur(), selected, value)
	return el
}

func radioBase[T comparable](c *Context, selected *Signal[T], value T) (Element, *Memo[bool]) {
	on := NewMemo(func() bool { return selected.Get() == value })
	el := c.add(kindBox).baseStyle(toggleLooksOf().radioBase).Focusable().Role(RoleRadio).Checked(on)
	el.OnClick(func() { selected.Set(value) })
	c.e.x(el.id).widget = radioOn{on}
	return el, on
}

// Radio returns a radio button that chooses value into selected, with a
// label. Put the choices in a RadioGroup, which makes them one stop of
// Tab that the arrows choose among.
func Radio[T comparable](selected *Signal[T], value T, label string) Element {
	c := cur()
	l := toggleLooksOf()
	el, on := radioBase(c, selected, value)
	el.baseStyle(l.radio)
	el.Children(func() {
		dot := c.add(kindBox).baseStyle(l.dot)
		dot.Style(func() Style {
			if on.Get() {
				return l.dotOn
			}
			return Style{}
		})
		// The dot inside, drawn as the style changes repaint it.
		dot.Draw(func(p *Painter, r Rect) {
			if on.Peek() {
				const d = 6
				p.Fill(Rect{r.X + (r.W-d)/2, r.Y + (r.H-d)/2, d, d}, style.Palette.AccentText, d/2)
			}
		})
		if label != "" {
			Text(label)
		}
	})
	if label != "" {
		el.Label(label)
	}
	return el
}

// RadioGroup returns a column of the radio buttons that fn makes (Radio,
// RadioBase), which are one stop of Tab: Tab goes to the one chosen, or
// the first while none is, and the arrows choose among them, round, as
// do Home and End. Assistive technology sees a radio group; name it with
// Label. Make it a row with a Style of Direction Horizontal.
//
//	size := ui.NewSignal("Medium")
//	ui.RadioGroup(func() {
//		for _, s := range []string{"Small", "Medium", "Large"} {
//			ui.Radio(size, s, s)
//		}
//	}).Label("Size")
func RadioGroup(fn func()) Element {
	c := cur()
	e := c.e
	el := c.add(kindBox).baseStyle(toggleLooksOf().group).Role(RoleRadioGroup)
	id := el.id
	el.Children(fn)
	members := e.roving(id)
	var ons []*Memo[bool]
	for _, m := range members {
		if r, ok := e.x(m).widget.(radioOn); ok {
			ons = append(ons, r.on)
		} else {
			ons = append(ons, nil)
		}
	}
	// Tab stops at the one chosen.
	Effect(func() {
		at := nodeID(0)
		if len(members) > 0 {
			at = members[0]
		}
		for i, on := range ons {
			if on != nil && on.Get() {
				at = members[i]
			}
		}
		e.rove(members, at)
	})
	el.OnKey(func(k KeyEvent) bool { return e.groupKey(id, k, true) })
	return el
}

// CheckboxGroup returns a check box over the check boxes that fn makes,
// indented below it, as a list of permissions: it is checked while they
// all are and mixed while some are, and a click, or Space while it has
// the focus, checks them all, or none while they all are. Assistive
// technology sees a check box, mixed while some are checked, named
// label, over a group of the others.
//
//	ui.CheckboxGroup("Notifications", func() {
//		ui.Checkbox(app.mail, "Mail")
//		ui.Checkbox(app.calendar, "Calendar")
//	})
func CheckboxGroup(label string, fn func()) Element {
	c := cur()
	e := c.e
	l := toggleLooksOf()
	g := c.add(kindBox).baseStyle(l.group)
	g.Children(func() {
		head := c.add(kindBox).baseStyle(Style{Direction: style.Horizontal, Align: style.Center, Gap: 8, Cursor: style.CursorDefault}).
			Focusable().Role(RoleCheckBox).Label(label)
		var box Element
		head.Children(func() {
			box = c.add(kindBox).baseStyle(Style{
				Width: 16, Height: 16, Radius: 4, BorderWidth: 1, BorderColor: style.Palette.Border,
				Background: style.Palette.Background, NoShrink: true,
			})
			Text(label)
		})
		list := c.add(kindBox).baseStyle(l.checks).Role(RoleGroup).Label(label)
		list.Children(fn)
		var boxes []*Signal[bool]
		e.eachShown(list.id, func(n nodeID) {
			if x := e.ext[n]; x != nil && x.role == RoleCheckBox {
				if b, ok := x.widget.(*Signal[bool]); ok {
					boxes = append(boxes, b)
				}
			}
		})
		// 0 none checked, 1 all, 2 some.
		state := NewMemo(func() int {
			on := 0
			for _, b := range boxes {
				if b.Get() {
					on++
				}
			}
			switch {
			case on == 0:
				return 0
			case on == len(boxes):
				return 1
			}
			return 2
		})
		head.Checked(func() bool { return state.Get() == 1 })
		box.Style(func() Style {
			if state.Get() != 0 {
				return Style{Background: style.Palette.Accent, BorderColor: style.Palette.Accent}
			}
			return Style{}
		})
		box.Draw(func(p *Painter, r Rect) {
			ink := p.Theme().AccentText
			switch state.Peek() {
			case 1:
				p.Fill(Rect{r.X + 4, r.Y + 7.5, 3, 1.6}, ink, 0.8)
				p.Fill(Rect{r.X + 6, r.Y + 5, 6, 1.6}, ink, 0.8)
			case 2:
				p.Fill(Rect{r.X + 4, r.Y + 7.2, 8, 1.6}, ink, 0.8)
			}
		})
		hid := head.id
		e.x(hid).access = func(n *platform.AccessNode) {
			if state.Peek() == 2 {
				n.States |= platform.AccessMixed
			}
		}
		Watch(state.Get, func(_, _ int) {
			box.Repaint()
			e.mark(hid, dirtyAccess)
		})
		head.OnClick(func() {
			all := state.Peek() != 1
			for _, b := range boxes {
				b.Set(all)
			}
		})
	})
	return g
}
