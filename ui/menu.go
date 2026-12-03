package ui

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
)

// Menu is a menu being built, by the function given to ContextMenu,
// PopoverMenu, Element.Menu, MenuButton or PopoverMenuButton. The function
// runs each time the menu opens, reading the app's state as it is then
// (without following it); its items show in the order it adds them, and
// what they do is their OnClick:
//
//	row.ContextMenu(func(m *ui.Menu) {
//		m.Item("Open").Shortcut(ui.Cmd, ui.KeyO).OnClick(app.open)
//		m.Item("Pinned").Checked(app.pinned.Peek()).OnClick(app.togglePin)
//		m.Separator()
//		m.Submenu("Move to", func(m *ui.Menu) {
//			for _, f := range folders {
//				m.Item(f).OnClick(func() { app.move(f) })
//			}
//		})
//		m.Item("Delete…").Danger().Disabled(app.locked.Peek()).OnClick(app.confirmDelete)
//	})
type Menu struct {
	items    []*MenuItem
	maxWidth float32
}

// MenuItem is an item of a Menu. Its methods set it up and return it, for
// chaining.
type MenuItem struct {
	label, subtitle, trailing, tooltip string
	kind                               platform.MenuItemType
	checked, disabled, danger          bool
	mods                               Modifiers
	key                                Key
	onClick                            func()
	sub                                *Menu
}

func (m *Menu) add(label string, kind platform.MenuItemType) *MenuItem {
	it := &MenuItem{label: label, kind: kind}
	m.items = append(m.items, it)
	return it
}

// Item adds an item showing label.
func (m *Menu) Item(label string) *MenuItem { return m.add(label, platform.MenuItemNormal) }

// Separator adds a line between groups of items.
func (m *Menu) Separator() { m.add("", platform.MenuItemSeparator) }

// Submenu adds an item showing label that opens a submenu, which build
// fills.
func (m *Menu) Submenu(label string, build func(m *Menu)) *MenuItem {
	it := m.add(label, platform.MenuItemSubmenu)
	it.sub = &Menu{}
	build(it.sub)
	return it
}

// MaxWidth keeps the menu, as drawn in the window, at most w DIPs wide:
// labels too long for it end with an ellipsis. The system's menus take no
// width from it.
func (m *Menu) MaxWidth(w float32) *Menu {
	m.maxWidth = w
	return m
}

// OnClick runs fn when the item is chosen, after the menu closed.
func (it *MenuItem) OnClick(fn func()) *MenuItem {
	it.onClick = fn
	return it
}

// Disabled grays the item out when d is true: it cannot be chosen.
func (it *MenuItem) Disabled(d bool) *MenuItem {
	it.disabled = d
	return it
}

// Checked shows a check mark by the item when on is true, as for a setting
// that choosing the item toggles.
func (it *MenuItem) Checked(on bool) *MenuItem {
	if it.sub == nil {
		it.kind, it.checked = platform.MenuItemCheckbox, on
	}
	return it
}

// Radio shows the item as one of a group choosing one setting, chosen
// when on is true.
func (it *MenuItem) Radio(on bool) *MenuItem {
	if it.sub == nil {
		it.kind, it.checked = platform.MenuItemRadio, on
	}
	return it
}

// Shortcut shows a key with modifiers by the item, as the shortcut doing
// the same, which the view handles itself (ui.Shortcut).
func (it *MenuItem) Shortcut(mods Modifiers, key Key) *MenuItem {
	it.mods, it.key = mods, key
	return it
}

// Subtitle shows s under the item's label, smaller.
func (it *MenuItem) Subtitle(s string) *MenuItem {
	it.subtitle = s
	return it
}

// Trailing shows s at the end of the item, before its shortcut, as a
// value beside a name. The system's menus show the label alone.
func (it *MenuItem) Trailing(s string) *MenuItem {
	it.trailing = s
	return it
}

// Danger shows the item in the theme's Danger color, as one that deletes
// or discards, in the menus drawn in the window.
func (it *MenuItem) Danger() *MenuItem {
	it.danger = true
	return it
}

// Tooltip describes the item, as the pointer rests on it in the system's
// menus that show tips, and to assistive technology.
func (it *MenuItem) Tooltip(s string) *MenuItem {
	it.tooltip = s
	return it
}

// choosable reports whether the keys and the pointer stop at the item.
func (it *MenuItem) choosable() bool {
	return it.kind != platform.MenuItemSeparator && !it.disabled
}

// platformMenu returns the menu as the system's menus take it, its items
// numbered in byID.
func (m *Menu) platformMenu(byID *[]*MenuItem) *platform.Menu {
	pm := &platform.Menu{}
	for _, it := range m.items {
		*byID = append(*byID, it)
		p := &platform.MenuItem{
			ID: len(*byID), Type: it.kind, Label: it.label, Subtitle: it.subtitle,
			Enabled: !it.disabled, Visible: true, Checked: it.checked, ToolTip: it.tooltip,
			Accelerator: accelerator(it.mods, it.key),
		}
		if it.sub != nil {
			p.Submenu = it.sub.platformMenu(byID)
		}
		pm.Items = append(pm.Items, p)
	}
	return pm
}

// MenuPresentation is how a window shows the menus of ContextMenu and
// Element.Menu.
type MenuPresentation uint8

const (
	// SystemMenus shows them as the system's menus, where the platform
	// has them.
	SystemMenus MenuPresentation = iota
	// PopoverMenus draws them in the window, as PopoverMenu does.
	PopoverMenus
)

// SetMenuPresentation sets how the window shows the menus of ContextMenu
// and Element.Menu.
func (c *Context) SetMenuPresentation(p MenuPresentation) { c.e.drawnMenus = p == PopoverMenus }

// ContextMenu gives the element a context menu, which build fills as it
// opens. It opens where the element is clicked with the secondary button,
// or Control-clicked on macOS, and below the element for the menu key or
// Shift+F10 while it or an element inside it has the focus. The innermost
// element with a context menu takes the click. The system shows it, unless
// the window draws its menus (SetMenuPresentation) or the platform has no
// menus of its own.
func (el Element) ContextMenu(build func(m *Menu)) Element {
	return el.menuTrigger(build, false, false)
}

// PopoverMenu gives the element a context menu drawn in the window, with
// the theme's look, as ContextMenu does while the window draws its menus.
func (el Element) PopoverMenu(build func(m *Menu)) Element {
	return el.menuTrigger(build, true, false)
}

// Menu makes the element a menu button: a click, or Enter, Space, Up or
// Down while it has the focus, opens a menu below it that build fills.
// The system shows it, unless the window draws its menus.
func (el Element) Menu(build func(m *Menu)) Element {
	return el.menuTrigger(build, false, true)
}

// PopoverMenuButton makes the element a menu button whose menu is drawn
// in the window, as Menu does while the window draws its menus.
func (el Element) PopoverMenuButton(build func(m *Menu)) Element {
	return el.menuTrigger(build, true, true)
}

// MenuButton returns a button showing label that opens a menu below it,
// which build fills (Element.Menu).
func MenuButton(label string, build func(m *Menu)) Element {
	return Button(label + " ▾").Label(label).Menu(build)
}

// PopoverMenuButton returns a button showing label that opens a menu
// drawn in the window below it (Element.PopoverMenuButton).
func PopoverMenuButton(label string, build func(m *Menu)) Element {
	return Button(label + " ▾").Label(label).PopoverMenuButton(build)
}

// menuTrigger is an element opening a menu: its context menu, or the menu
// of a menu button.
type menuTrigger struct {
	el     Element
	build  func(m *Menu)
	drawn  bool
	button bool
	open   *Signal[bool]
	dm     *drawnMenu
}

func (el Element) menuTrigger(build func(m *Menu), drawn, button bool) Element {
	id := el.node()
	if id == 0 {
		return el
	}
	e := el.c.e
	t := &menuTrigger{el: el, build: build, drawn: drawn, button: button, open: NewSignal(false)}
	reactive.OnCleanup(t.close)
	if !button {
		e.x(id).onMenu = t.openAt
		return el
	}
	el.Focusable()
	if x := e.x(id); x.role == 0 || x.role == RoleButton {
		x.role = RoleMenuButton
	}
	expands(el, t.open.Get)
	el.OnClick(func() { t.toggle(false) })
	el.OnKey(func(k KeyEvent) bool {
		switch {
		case k.Mods != 0:
			return false
		case k.Key == KeyEnter || k.Key == KeySpace || k.Key == KeyDown:
			t.toggle(true)
		case k.Key == KeyUp:
			if !t.open.Peek() {
				t.show(Point{}, true)
				if t.dm != nil {
					t.dm.setHi(t.dm.step(len(t.dm.m.items), -1), true)
				}
			}
		default:
			return false
		}
		return true
	})
	return el
}

// toggle opens a menu button's menu, or closes it.
func (t *menuTrigger) toggle(keys bool) {
	if t.open.Peek() {
		t.close()
		return
	}
	t.show(Point{}, keys)
}

// openAt opens a context menu at p.
func (t *menuTrigger) openAt(p Point, keys bool) {
	t.close()
	t.show(p, keys)
}

// show builds the menu and shows it: the system's, or drawn.
func (t *menuTrigger) show(p Point, keys bool) {
	el := t.el
	id := el.node()
	if id == 0 {
		return
	}
	e := el.c.e
	m := &Menu{}
	reactive.Untrack(func() struct{} { t.build(m); return struct{}{} })
	if len(m.items) == 0 {
		return
	}
	r := e.shownBox(id)
	rtl := e.rtlAt(id)
	if t.button {
		p = Point{r.X, r.Y + r.H}
		if rtl {
			// Its top right corner, at the button's.
			p.X = r.X + r.W
		}
	}
	if !t.drawn && !e.drawnMenus {
		var byID []*MenuItem
		pm := m.platformMenu(&byID)
		pm.RightToLeft = rtl
		if e.host.popupMenu(pm, p.X, p.Y, func(n int) {
			if n >= 1 && n <= len(byID) && byID[n-1].onClick != nil && !byID[n-1].disabled {
				e.handle(byID[n-1].onClick)
			}
		}) {
			return
		}
	}
	dm := &drawnMenu{c: el.c, m: m, closed: func() { t.dm = nil; t.open.Set(false) }}
	dm.l = layer{flags: layerOutside | layerSwallow | layerEscape}
	if t.button {
		dm.l.anchor, dm.l.place = id, Placement{Offset: 4}
	} else {
		dm.l.at = Rect{p.X, p.Y, 0, 0}
	}
	t.dm = dm
	t.open.Set(true)
	dm.show(keys)
}

// close closes the drawn menu showing.
func (t *menuTrigger) close() {
	if t.dm != nil {
		t.dm.close()
	}
}

// menuStyle is the look of a menu drawn in the window, menuRowStyle of
// its items, and menuHiStyle of the item highlighted.
func menuStyle() Style {
	return Style{
		Padding: style.Pad(4), Radius: 8, MinWidth: 160, Overflow: style.Scroll,
		Background: style.Palette.Background, BorderWidth: 1, BorderColor: style.Palette.Border,
		Shadow: style.Shadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.16)},
	}
}

func menuRowStyle() Style {
	return Style{
		Direction: style.Horizontal, Align: style.Center, Gap: 8, Padding: style.Pad(4, 8), MinHeight: 24, Radius: 5,
		Disabled: &Style{Opacity: style.Frac(0.45)},
	}
}

func menuHiStyle() Style {
	return Style{Background: style.Palette.Accent, TextColor: style.Palette.AccentText}
}

// mutedStyle is the look of secondary text, and menuMuted of a menu
// item's shortcut and marks, in the color of its label, highlighted or
// not.
func mutedStyle() Style { return Style{TextColor: style.Palette.TextMuted} }
func menuMuted() Style  { return Style{Opacity: style.Frac(0.6)} }

// typePause is how long after a letter typed in a menu the next one adds
// to it, rather than starting anew.
const typePause = time.Second

// drawnMenu is a menu drawn in the window, in a layer: a context menu,
// a menu button's, a submenu, or the options of a select or a combobox.
type drawnMenu struct {
	c *Context
	m *Menu
	l layer
	// hi is the item highlighted, -1 for none, and rows the items' rows (0
	// for separators).
	hi    *Signal[int]
	rows  []nodeID
	panel Element
	// parent is the menu a submenu opened from, sub the submenu open, from
	// the item subOf.
	parent, sub *drawnMenu
	subOf       int
	typed       string
	typedAt     time.Time
	// rowsOwner owns what the rows bind, made anew with them (setMenu).
	rowsOwner *reactive.Owner
	// list draws a select's options, a list box; keepFocus leaves the
	// focus where it is, as in a combobox's field.
	list, keepFocus bool
	// closed runs once the menu closed, chose with the item chosen.
	closed func()
	chose  func(it *MenuItem)
}

// show opens the menu, with the first item highlighted for the keyboard.
func (dm *drawnMenu) show(keys bool) {
	c := dm.c
	if dm.hi == nil {
		dm.hi = NewSignal(-1)
	}
	dm.l.dismiss = dm.close
	c.pushLayer(&dm.l, func(panel Element) {
		dm.panel = panel
		dm.build()
	})
	switch {
	case keys:
		dm.setHi(dm.step(-1, 1), true)
	case dm.hi.Peek() >= 0:
		dm.setHi(dm.hi.Peek(), true)
	case !dm.keepFocus && dm.parent == nil:
		// A submenu the pointer opened leaves the keys to its parent.
		c.e.setFocus(dm.panel.id, false)
	}
}

// build makes the menu's panel and rows.
func (dm *drawnMenu) build() {
	panel := dm.panel
	st := menuStyle()
	if dm.m.maxWidth > 0 {
		st.MaxWidth = style.Px(dm.m.maxWidth)
	}
	panel.baseStyle(st).OnKey(dm.key)
	if dm.list {
		panel.Role(RoleList)
	} else {
		panel.Role(RoleMenu)
	}
	if !dm.keepFocus {
		panel.Focusable()
	}
	reactive.OnCleanup(func() { dm.rowsOwner.Dispose() })
	dm.buildRows()
}

// setMenu shows the items of m in place of those showing, with item hi
// highlighted, as a combobox's options follow what is typed.
func (dm *drawnMenu) setMenu(m *Menu, hi int) {
	dm.rowsOwner.Dispose()
	dm.c.e.clearGroup(dm.panel.id)
	dm.m = m
	dm.hi.Set(hi)
	dm.buildRows()
	if hi >= 0 {
		dm.setHi(hi, true)
	}
}

// buildRows makes the rows of the menu's items.
func (dm *drawnMenu) buildRows() {
	dm.rowsOwner = reactive.NewRoot()
	dm.rowsOwner.Run(func() { dm.c.in(dm.panel.id, 0, dm.rowsIn) })
}

func (dm *drawnMenu) rowsIn() {
	c, e := dm.c, dm.c.e
	sel := NewSelector[int](dm.hi)
	marks := false
	for _, it := range dm.m.items {
		marks = marks || it.kind == platform.MenuItemCheckbox || it.kind == platform.MenuItemRadio
	}
	dm.rows = make([]nodeID, len(dm.m.items))
	for i, it := range dm.m.items {
		if it.kind == platform.MenuItemSeparator {
			Box().Style(Style{Padding: style.Pad(4, 0)}).Children(func() {
				Box().Style(Style{Height: style.Px(1), Background: style.Palette.Border}).Role(RoleSeparator)
			})
			continue
		}
		row := c.add(kindBox).baseStyle(menuRowStyle()).Role(dm.role(it)).Label(it.label)
		if !dm.keepFocus {
			row.Focusable()
		}
		dm.rows[i] = row.id
		x := e.x(row.id)
		if it.tooltip != "" || it.subtitle != "" {
			x.desc = strings.TrimSpace(it.subtitle + " " + it.tooltip)
		}
		if it.checked {
			x.states |= platform.AccessChecked
		}
		if dm.list && it.checked {
			x.states |= platform.AccessSelected
		}
		if it.disabled {
			row.Disabled(true)
		}
		var own Style
		if it.danger {
			own.TextColor = style.Palette.Danger
		}
		row.Style(func() Style {
			if sel.Is(i) {
				return menuHiStyle()
			}
			return own
		})
		row.OnHover(func(in bool) {
			if in {
				dm.pointerAt(i)
			}
		})
		row.OnClick(func() { dm.activate(i, false) })
		row.Children(func() {
			if marks {
				mark := ""
				switch {
				case it.checked && it.kind == platform.MenuItemRadio && !dm.list:
					mark = "•"
				case it.checked:
					mark = "✓"
				}
				Text(mark).Style(Style{Width: 12, NoShrink: true})
			}
			Column().Style(Style{Grow: 1}).Children(func() {
				lst := Style{}
				if dm.m.maxWidth > 0 {
					lst.MaxLines = 1
				}
				Text(it.label).Style(lst)
				if it.subtitle != "" {
					Text(it.subtitle).Style(menuMuted().With(Style{FontSize: e.theme.FontSize - 2}))
				}
			})
			if it.trailing != "" {
				Text(it.trailing).Style(menuMuted())
			}
			if s := shortcutText(it.mods, it.key); s != "" {
				Text(s).Style(menuMuted())
			}
			if it.sub != nil {
				Text("›").Style(menuMuted())
			}
		})
	}
}

// role returns the role of an item's row.
func (dm *drawnMenu) role(it *MenuItem) AccessRole {
	switch {
	case dm.list:
		return RoleListItem
	case it.kind == platform.MenuItemCheckbox:
		return RoleMenuItemCheckBox
	case it.kind == platform.MenuItemRadio:
		return RoleMenuItemRadio
	}
	return RoleMenuItem
}

// root returns the menu the submenus open from.
func (dm *drawnMenu) root() *drawnMenu {
	for dm.parent != nil {
		dm = dm.parent
	}
	return dm
}

// step returns the item a key moving from item from by dir goes to,
// round, skipping those it cannot choose; from -1 starts at an end.
func (dm *drawnMenu) step(from, dir int) int {
	n := len(dm.m.items)
	if n == 0 {
		return -1
	}
	i := from
	for range n {
		switch {
		case i < 0 && dir > 0:
			i = 0
		case i < 0 || i >= n:
			i = n - 1
		default:
			i = (i + dir + n) % n
		}
		if dm.m.items[i].choosable() {
			return i
		}
	}
	return -1
}

// setHi highlights item i; keys says the keyboard moved it, which then
// takes the focus there and scrolls it into view.
func (dm *drawnMenu) setHi(i int, keys bool) {
	dm.hi.Set(i)
	if i < 0 || i >= len(dm.rows) || dm.rows[i] == 0 {
		return
	}
	e := dm.c.e
	if !dm.keepFocus {
		e.setFocus(dm.rows[i], false)
	}
	if keys {
		e.reveal(dm.rows[i])
	}
}

// pointerAt follows the pointer onto item i.
func (dm *drawnMenu) pointerAt(i int) {
	it := dm.m.items[i]
	if !it.choosable() {
		return
	}
	if dm.sub != nil && dm.subOf != i {
		dm.sub.close()
	}
	dm.setHi(i, false)
	if it.sub != nil {
		dm.openSub(i, false)
	}
}

// activate chooses item i, or opens its submenu.
func (dm *drawnMenu) activate(i int, keys bool) {
	if i < 0 || i >= len(dm.m.items) {
		return
	}
	it := dm.m.items[i]
	if !it.choosable() {
		return
	}
	if it.sub != nil {
		dm.setHi(i, keys)
		dm.openSub(i, keys)
		return
	}
	root := dm.root()
	root.close()
	if it.onClick != nil {
		it.onClick()
	}
	if root.chose != nil {
		root.chose(it)
	}
}

// openSub opens the submenu of item i beside it.
func (dm *drawnMenu) openSub(i int, keys bool) {
	if dm.sub != nil && dm.subOf == i {
		if keys {
			dm.sub.setHi(dm.sub.step(-1, 1), true)
		}
		return
	}
	if dm.sub != nil {
		dm.sub.close()
	}
	sub := &drawnMenu{c: dm.c, m: dm.m.items[i].sub, parent: dm}
	sub.l = layer{flags: layerOutside | layerEscape, anchor: dm.rows[i],
		place: Placement{Side: SideRight, Offset: 2}}
	dm.sub, dm.subOf = sub, i
	sub.closed = func() {
		if dm.sub == sub {
			dm.sub = nil
		}
	}
	sub.show(keys)
}

// close closes the menu and its submenus; the focus goes back to where it
// was as it opened.
func (dm *drawnMenu) close() {
	if !dm.l.open {
		return
	}
	if dm.sub != nil {
		dm.sub.close()
	}
	dm.c.e.popLayer(&dm.l)
	if dm.closed != nil {
		dm.closed()
	}
}

// key handles the keys of the menu.
func (dm *drawnMenu) key(k KeyEvent) bool {
	hi := dm.hi.Peek()
	mods := k.Mods &^ Shift
	switch {
	case mods != 0:
		return false
	case k.Key == KeyDown:
		dm.setHi(dm.step(hi, 1), true)
	case k.Key == KeyUp:
		dm.setHi(dm.step(hi, -1), true)
	case k.Key == KeyHome || k.Key == KeyPageUp:
		dm.setHi(dm.step(-1, 1), true)
	case k.Key == KeyEnd || k.Key == KeyPageDown:
		dm.setHi(dm.step(len(dm.m.items), -1), true)
	case dm.c.e.lineKey(dm.panel.id, k.Key) == KeyRight:
		if hi >= 0 && dm.m.items[hi].sub != nil {
			dm.activate(hi, true)
		}
	case dm.c.e.lineKey(dm.panel.id, k.Key) == KeyLeft:
		if dm.parent != nil {
			dm.close()
		}
	case k.Key == KeyEnter || k.Key == KeySpace && dm.typed == "":
		dm.activate(hi, true)
	case k.Key == KeyEscape:
		dm.close()
	case k.Key == KeyTab:
		dm.root().close()
	default:
		r := keyRune(k.Key)
		if r == 0 {
			return false
		}
		dm.typeAhead(r)
	}
	return true
}

// typeAhead goes to the item whose label starts with the letters typed:
// the same letter again goes to the next one starting with it, and other
// letters add up while typed within typePause of each other.
func (dm *drawnMenu) typeAhead(r rune) {
	now := dm.c.e.clock()
	if now.Sub(dm.typedAt) > typePause {
		dm.typed = ""
	}
	dm.typedAt = now
	from := dm.hi.Peek()
	s := string(r)
	if strings.Trim(dm.typed, s) == "" {
		// The same letter again: the next item starting with it.
		dm.typed += s
		from++
	} else {
		dm.typed += s
		s = dm.typed
	}
	n := len(dm.m.items)
	for k := range n {
		i := (max(from, 0) + k) % n
		it := dm.m.items[i]
		if it.choosable() && strings.HasPrefix(strings.ToLower(it.label), s) {
			dm.setHi(i, true)
			return
		}
	}
}

// keyRune returns the letter or digit a key types, lower case, 0 for
// other keys.
func keyRune(k Key) rune {
	switch {
	case k >= KeyA && k <= KeyZ:
		return rune('a' + k - KeyA)
	case k >= Key0 && k <= Key9:
		return rune('0' + k - Key0)
	}
	return 0
}

// accelerator writes a key with modifiers as the system's menus take it.
func accelerator(mods Modifiers, key Key) string {
	name := keyName(key)
	if name == "" {
		return ""
	}
	var b strings.Builder
	for _, m := range []struct {
		mod  Modifiers
		name string
	}{{Super, "Super"}, {Ctrl, "Ctrl"}, {Alt, "Alt"}, {Shift, "Shift"}} {
		if mods&m.mod != 0 {
			b.WriteString(m.name)
			b.WriteByte('+')
		}
	}
	b.WriteString(name)
	return b.String()
}

// shortcutText writes a key with modifiers as a menu drawn in the window
// shows it: "⇧⌘K" on a Mac, "Ctrl+Shift+K" elsewhere.
func shortcutText(mods Modifiers, key Key) string {
	name := keyName(key)
	if name == "" {
		return ""
	}
	if len(name) == 1 {
		name = strings.ToUpper(name)
	}
	var b strings.Builder
	if platform.MacKeys {
		for _, m := range []struct {
			mod  Modifiers
			name string
		}{{Ctrl, "⌃"}, {Alt, "⌥"}, {Shift, "⇧"}, {Super, "⌘"}} {
			if mods&m.mod != 0 {
				b.WriteString(m.name)
			}
		}
		b.WriteString(name)
		return b.String()
	}
	for _, m := range []struct {
		mod  Modifiers
		name string
	}{{Ctrl, "Ctrl"}, {Super, "Win"}, {Alt, "Alt"}, {Shift, "Shift"}} {
		if mods&m.mod != 0 {
			b.WriteString(m.name)
			b.WriteByte('+')
		}
	}
	b.WriteString(name)
	return b.String()
}

// keyName returns the name of a key in an accelerator.
func keyName(k Key) string {
	switch {
	case k >= KeyA && k <= KeyZ:
		return string(rune('a' + k - KeyA))
	case k >= Key0 && k <= Key9:
		return string(rune('0' + k - Key0))
	case k >= KeyF1 && k <= KeyF12:
		return "F" + strconv.Itoa(int(k-KeyF1)+1)
	}
	switch k {
	case KeyEnter:
		return "Enter"
	case KeyEscape:
		return "Escape"
	case KeyBackspace:
		return "Backspace"
	case KeyTab:
		return "Tab"
	case KeySpace:
		return "Space"
	case KeyDelete:
		return "Delete"
	case KeyHome:
		return "Home"
	case KeyEnd:
		return "End"
	case KeyPageUp:
		return "PageUp"
	case KeyPageDown:
		return "PageDown"
	case KeyLeft:
		return "Left"
	case KeyRight:
		return "Right"
	case KeyUp:
		return "Up"
	case KeyDown:
		return "Down"
	case KeyMinus:
		return "-"
	case KeyEqual:
		return "="
	case KeyComma:
		return ","
	case KeyPeriod:
		return "."
	case KeySlash:
		return "/"
	}
	return ""
}
