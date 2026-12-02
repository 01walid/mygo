package ui

import (
	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
)

// choiceLooks are the looks of tabs and segmented controls, under the
// app's.
type choiceLooks struct{ tabList, tab, segmented, segment Style }

var choiceLooksMade *choiceLooks

func choiceLooksOf() *choiceLooks {
	return looks(&choiceLooksMade, func() *choiceLooks {
		return &choiceLooks{
			tabList: Style{Direction: style.Horizontal, Align: style.Stretch, Gap: 4, NoShrink: true},
			tab: Style{
				Direction: style.Horizontal, Align: style.Center, Padding: style.Pad(8, 12), Radius: 6, NoShrink: true,
				TextColor: style.Palette.TextMuted, NoWrap: true,
				Hover:    &Style{TextColor: style.Palette.Text},
				Checked:  &Style{TextColor: style.Palette.Text, FontWeight: style.Semibold},
				Disabled: &Style{Opacity: style.Frac(0.45)},
			},
			segmented: Style{
				Direction: style.Horizontal, Align: style.Stretch, Padding: style.Pad(2), Gap: 2, Radius: 6, NoShrink: true,
				Background: style.Palette.Surface, BorderWidth: 1, BorderColor: style.Palette.Border,
			},
			segment: Style{
				Direction: style.Horizontal, Align: style.Center, Justify: style.Center, Padding: style.Pad(3, 10), Radius: 4,
				NoShrink: true, NoWrap: true,
				Hover:    &Style{Background: style.Palette.SurfaceHover},
				Pressed:  &Style{Background: style.Palette.SurfacePressed},
				Checked:  &Style{Background: style.Palette.Background, Shadow: style.Shadow{Y: 1, Blur: 2, Color: style.RGBA(0, 0, 0, 0.12)}},
				Disabled: &Style{Opacity: style.Frac(0.45)},
			},
		}
	})
}

// ChoiceElement is a row of choices, of which one is chosen: Tabs and
// Segmented. Choice returns the element of a choice, to disable it or
// style it.
type ChoiceElement struct {
	Element
	items []Element
}

// Choice returns the element of choice i.
func (ch *ChoiceElement) Choice(i int) Element {
	if i < 0 || i >= len(ch.items) {
		return Element{}
	}
	return ch.items[i]
}

// Tabs returns a row of tabs showing labels, of which selected is the
// index of the one chosen. A click chooses a tab, as do the arrows, Home
// and End while one has the keyboard focus, which follows the choice,
// past the tabs disabled. Show the chosen tab's content with TabPanels:
//
//	tab := ui.NewSignal(0)
//	ui.Tabs(c, tab, "General", "Appearance", "Advanced")
//	ui.TabPanels(c, tab, app.general, app.appearance, app.advanced)
//
// Assistive technology sees a tab list, whose tab chosen is checked.
func Tabs(c *Context, selected *Signal[int], labels ...string) *ChoiceElement {
	l := choiceLooksOf()
	ch := choices(c, selected, labels, l.tabList, l.tab, RoleTabList, RoleTab)
	e := c.e
	for _, tab := range ch.items {
		id := tab.id
		// The line under the tab chosen.
		tab.Draw(func(p *Painter, r Rect) {
			if e.n(id).state&stateChecked != 0 {
				p.Fill(Rect{r.X + 6, r.Y + r.H - 2, r.W - 12, 2}, style.Palette.Accent, 1)
			}
		})
	}
	return ch
}

// TabPanels shows panels[i] for the index i that selected holds, as the
// content of Tabs: when the choice changes, the elements of the panel
// shown go and those of the one chosen are made.
func TabPanels(c *Context, selected Reader[int], panels ...func()) Element {
	el := Column(c).baseStyle(Style{Grow: 1, MinWidth: style.Px(0), MinHeight: style.Px(0)}).Role(RoleTabPanel)
	el.Children(func() {
		Dynamic(c, func() {
			i := selected.Get()
			if i >= 0 && i < len(panels) {
				reactive.Untrack(func() struct{} { panels[i](); return struct{}{} })
			}
		})
	})
	return el
}

// Segmented returns a segmented control showing labels, of which selected
// is the index of the one chosen, as a switch between views: a click
// chooses a segment, as do the arrows while it has the focus. Assistive
// technology sees a radio group; name it with Label. FillEqually makes it
// as wide as its parent, its segments sharing the width.
//
//	ui.Segmented(c, app.view, "List", "Grid").Label("View")
func Segmented(c *Context, selected *Signal[int], labels ...string) *ChoiceElement {
	l := choiceLooksOf()
	return choices(c, selected, labels, l.segmented, l.segment, RoleRadioGroup, RoleRadio)
}

// FillEqually makes a Segmented as wide as its parent's content, and
// shares the width equally among its segments.
func (ch *ChoiceElement) FillEqually() *ChoiceElement {
	ch.Style(Style{Width: style.Fill})
	for _, s := range ch.items {
		// From no width, so that they share it all equally.
		s.Style(Style{Width: style.Px(0), Grow: 1, MaxLines: 1})
	}
	return ch
}

// choices makes a row of choices: a click chooses one, the arrows the one
// before or after, round, Home and End the first and last,
// past those disabled, and the focus follows.
func choices(c *Context, selected *Signal[int], labels []string, rowStyle, itemStyle Style, role, itemRole AccessRole) *ChoiceElement {
	e := c.e
	row := c.add(kindBox).baseStyle(rowStyle).Role(role)
	ch := &ChoiceElement{Element: row}
	sel := NewSelector[int](selected)
	choose := func(i, by int, keys bool) {
		n := len(ch.items)
		for range n {
			i = (i%n + n) % n
			if ch.items[i].node() != 0 && e.n(ch.items[i].id).flags&flagDisabled == 0 {
				selected.Set(i)
				if keys {
					e.setFocus(ch.items[i].id, true)
				}
				return
			}
			i += by
		}
	}
	row.Children(func() {
		for i, label := range labels {
			item := c.add(kindBox).baseStyle(itemStyle).Focusable().Role(itemRole).Label(label).
				Checked(func() bool { return sel.Is(i) })
			item.OnClick(func() { choose(i, 1, false) })
			item.Children(func() { Text(c, label) })
			ch.items = append(ch.items, item)
		}
	})
	row.OnKey(func(k KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		at := -1
		for i, it := range ch.items {
			if it.id == e.focused {
				at = i
			}
		}
		if at < 0 {
			return false
		}
		switch k.Key {
		case KeyRight, KeyDown:
			choose(at+1, 1, true)
		case KeyLeft, KeyUp:
			choose(at-1, -1, true)
		case KeyHome:
			choose(0, 1, true)
		case KeyEnd:
			choose(len(ch.items)-1, -1, true)
		default:
			return false
		}
		return true
	})
	return ch
}
