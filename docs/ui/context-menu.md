# Context menu

<!-- preview context-menu 180 -->

`Element.ContextMenu` gives an element a menu that opens where the
element is right-clicked (Control-clicked on macOS), on a long press on
touchscreens, and below the element when the menu key or Shift+F10 is
pressed while it or a descendant has the focus. The build function runs
each time the menu opens, reading the app's current state without
following it (`Peek` for signals); each item's `OnClick` runs after the
menu closes:

```go
row.ContextMenu(func(m *ui.Menu) {
	m.Item("Rename").Shortcut(0, ui.KeyF2).OnClick(func() { rename(note) })
	m.Item("Pinned").Checked(note.Pinned.Peek()).OnClick(func() {
		note.Pinned.Set(!note.Pinned.Peek())
	})
	m.Submenu("Move to", func(m *ui.Menu) {
		for _, f := range folders {
			m.Item(f).OnClick(func() { move(note, f) })
		}
	})
	m.Separator()
	m.Item("Delete").Disabled(note.Locked.Peek()).OnClick(func() { deleteNote(note) })
})
```

The innermost element with a context menu takes the click. The system
shows the menu unless the window draws its menus
([below](#every-menu-of-a-window)) or the platform has no native popup
menus, as in browsers, where MyGo draws it in the window.

## Items

Every method on `*ui.MenuItem` returns the item for chaining:

- `Item(label)` adds a normal item; `OnClick(fn)` runs `fn` when chosen.
- `Checked(on)` shows a check mark when `on` is true, for a toggled
  setting; `Radio(on)` marks one item in a group.
- `Disabled(d)` grays the item out so it cannot be chosen.
- `Shortcut(mods, key)` shows a shortcut beside the label; it only draws
  the key, so handle it yourself with `ui.Shortcut`.
- `Subtitle(s)` shows secondary text under the label.
- `Tooltip(s)` describes the item in system menus that show tooltips and
  to assistive technology.
- `Separator()` adds a dividing line, and `Submenu(label, build)` adds an
  item that opens a submenu.

Three additional options apply to menus drawn in the window (system menus
ignore them):

- `Danger()` shows the item in `s.Palette.Danger`, for destructive
  actions. Assistive technology hears no color, so let the label say what
  the item does.
- `Trailing(s)` shows secondary text at the end of the item, before its
  shortcut, such as a file size.
- `m.MaxWidth(w)` caps the drawn menu's width at `w` DIPs, truncating
  long labels with an ellipsis.

`m.EditItems()` adds the editing commands of the text the menu opens
on, enabled as they can act: the platform's (Cut, Copy, Paste, Select
All…) for a text input or area, which has them as its own context menu,
and Copy and Select All for selectable text. A menu of the app's own on
a text input puts them back after its items:

```go
ui.TextInput(query).ContextMenu(func(m *ui.Menu) {
	m.Item("Search the Web").OnClick(searchWeb)
	m.Separator()
	m.EditItems()
})
```

The same menu opens below a button with `Element.Menu`: see
[menu button](menu-button.md). Item icons, custom item `Content` and
`ContextMenuBase` are not yet in MyGo 1.0.

## Drawn in the window

`Element.PopoverMenu` takes the same build function and always draws the
menu in the window with the theme's look:

```go
card.PopoverMenu(func(m *ui.Menu) {
	m.MaxWidth(260)
	m.Item("Play Next").OnClick(func() { playNext(album) })
	m.Item("Pinned").Checked(album.Pinned.Peek()).OnClick(func() {
		album.Pinned.Set(!album.Pinned.Peek())
	})
	m.Submenu("Sort by", func(m *ui.Menu) {
		for _, by := range []string{"Title", "Artist", "Year"} {
			m.Item(by).Radio(sortBy.Peek() == by).OnClick(func() { sortBy.Set(by) })
		}
	})
	m.Separator()
	m.Item("Remove").Danger().Shortcut(0, ui.KeyDelete).Disabled(album.Locked.Peek()).OnClick(func() {
		remove(album)
	})
})
```

A drawn menu opens at the click point (or below the focused element for
the menu key or Shift+F10), flips if it would leave the window, and takes
the focus until it closes, returning focus to the element that had it.

- Up and Down wrap through enabled items, skipping separators and
  disabled items; Home and Page Up jump to the first, End and Page Down
  to the last; typing letters or digits jumps to matching labels.
- Right opens a submenu and Left closes it; hovering an item highlights
  it and opens its submenu.
- Enter and Space choose the highlighted item; Escape closes the topmost
  submenu then the menu; Tab and a press outside close the menu, with the
  outside press swallowed.

### Every menu of a window

`Context.SetMenuPresentation(ui.PopoverMenus)` draws every `ContextMenu`
and `Element.Menu` in the window with the theme's look (including those
of widgets like the [code editor](code-editor.md) and
[rich text editor](rich-text-editor.md)), without changing any menu
functions. Pass `ui.SystemMenus` to restore the default:

```go
c := ui.Current()
ui.Effect(func() {
	if drawnMenus.Get() {
		c.SetMenuPresentation(ui.PopoverMenus)
	} else {
		c.SetMenuPresentation(ui.SystemMenus)
	}
})
```

`PopoverMenu` and `PopoverMenuButton` always draw in the window
regardless of this setting. The window's menu bar, tray menu and Dock
menu stay the system's.

## Testing

In tests, `tt.RightClick` opens a context menu. For system menus,
`tt.Menu` returns item labels, `tt.SystemMenu` inspects the items,
`tt.ChooseMenuItem` chooses by path and `tt.CloseMenu` dismisses it. For
drawn menus (`PopoverMenu`, `PopoverMenus`, or `tt.SetSystemMenus(false)`),
items are ordinary elements found with `tt.HasText` and chosen with
`tt.Click`.

## Accessibility

Assistive technology sees a menu of menu items, check box items and radio
items, with their checked, disabled and description states.
