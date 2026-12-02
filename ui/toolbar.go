package ui

import "github.com/egoist/mygo/style"

// toolbarLooks are the looks of the widgets of this file, under the app's, made
// as the first is.
type toolbarLooks struct{ toolbarStyle, toolbarFlat Style }

var toolbarLooksMade *toolbarLooks

func toolbarLooksOf() *toolbarLooks {
	return looks(&toolbarLooksMade, func() *toolbarLooks {
		return &toolbarLooks{
			toolbarStyle: Style{Direction: style.Horizontal, Align: style.Center, Gap: 4, Padding: style.Pad(4), MinWidth: style.Px(0)},
			toolbarFlat:  Style{Background: style.Transparent, BorderColor: style.Transparent},
		}
	})
}

// Toolbar returns a row of the controls that fn makes, as along the top
// of a window: the buttons in it take no face of their own until hovered.
// It is one stop of Tab, and Left and Right move the focus among its
// controls, Home and End to the first and the last; assistive technology
// sees a toolbar, which Label names. Spacer pushes those after it to the
// end.
//
//	ui.Toolbar(c, func() {
//		ui.Button(c, "Bold").OnClick(app.bold)
//		ui.Spacer(c)
//		ui.Button(c, "Share").OnClick(app.share)
//	}).Label("Format")
func Toolbar(c *Context, fn func()) Element {
	e := c.e
	el := c.add(kindBox).baseStyle(toolbarLooksOf().toolbarStyle).Role(RoleToolbar)
	id := el.id
	el.Children(fn)
	// The buttons fn made lose their face, but for those the app styled.
	e.eachShown(id, func(n nodeID) {
		nd := e.n(n)
		if x := e.ext[n]; x == nil || x.role != RoleButton || e.styles.get(nd.base).Background != style.Palette.Surface {
			return
		}
		flat := e.styles.intern(e.styles.get(nd.base).With(toolbarLooksOf().toolbarFlat))
		if nd.style == nd.base {
			e.setStyle(n, flat)
		}
		nd.base = flat
	})
	el.OnKey(func(k KeyEvent) bool {
		if k.Key == KeyTab && k.Mods&^Shift == 0 {
			e.focusPast(id, k.Mods&Shift != 0)
			return true
		}
		if k.Mods != 0 {
			return false
		}
		var items []nodeID
		e.eachShown(id, func(n nodeID) {
			if f := e.n(n).flags; n != id && f&(flagFocusable|flagTextInput) != 0 && f&flagDisabled == 0 {
				items = append(items, n)
			}
		})
		at := -1
		for i, n := range items {
			if e.within(e.focused, n) {
				at = i
			}
		}
		if at < 0 || len(items) == 0 {
			return false
		}
		to := at
		switch k.Key {
		case KeyRight:
			to = min(at+1, len(items)-1)
		case KeyLeft:
			to = max(at-1, 0)
		case KeyHome:
			to = 0
		case KeyEnd:
			to = len(items) - 1
		default:
			return false
		}
		e.setFocus(items[to], true)
		return true
	})
	return el
}
