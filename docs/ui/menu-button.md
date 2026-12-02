# Menu button

<!-- preview menu-button 120 -->

`ui.MenuButton` makes a button showing a label and a down arrow that
opens a menu below it on a click, or on Enter, Space, Down or Up while
focused. The build function runs each time the menu opens, reading the
app's current state without following it (`Peek` for signals); each
item's `OnClick` runs after the menu closes:

```go
sortBy := ui.NewSignal("Name")

ui.MenuButton("Sort by", func(m *ui.Menu) {
	for _, by := range []string{"Name", "Date", "Size"} {
		m.Item(by).Checked(sortBy.Peek() == by).OnClick(func() { sortBy.Set(by) })
	}
})
```

## Items

Menu buttons take the same `*ui.Menu` items as
[context menus](context-menu.md#items): `Item`, `OnClick`, `Checked`,
`Radio`, `Disabled`, `Shortcut`, `Subtitle`, `Tooltip`, `Separator`,
`Submenu`, and (for drawn menus) `Danger`, `Trailing` and `MaxWidth`.

## Any button

`Element.Menu` attaches the same menu to any button, such as an icon-only
button:

```go
ui.Button("").Label("More").Tooltip("More").Children(func() {
	ui.Icon(dotsIcon)
}).Menu(func(m *ui.Menu) {
	m.Item("Duplicate").OnClick(duplicate)
	m.Item("Delete").OnClick(deleteItem)
})
```

## Drawn in the window

`ui.PopoverMenuButton` and `Element.PopoverMenuButton` take the same
build function and always draw the menu in the window with the theme's
look, matching [`PopoverMenu`](context-menu.md#drawn-in-the-window). One
menu function can serve both a row's right-click menu and its ⋯ button:

```go
menu := func(m *ui.Menu) {
	m.Item("Rename").Shortcut(0, ui.KeyF2).OnClick(func() { rename(note) })
	m.Item("Pinned").Checked(note.Pinned.Peek()).OnClick(func() {
		note.Pinned.Set(!note.Pinned.Peek())
	})
	m.Separator()
	m.Item("Delete").Danger().Disabled(note.Locked.Peek()).OnClick(func() { deleteNote(note) })
}

ui.Row().PopoverMenu(menu).Children(func() {
	ui.Text(note.Title).Style(ui.Style{Grow: 1})
	ui.Button("").Label("More").Children(func() {
		ui.Icon(dotsIcon)
	}).PopoverMenuButton(menu)
})
```

To draw every `Menu` and `ContextMenu` of a window in the window without
changing individual call sites, call
`c.SetMenuPresentation(ui.PopoverMenus)` (see
[every menu of a window](context-menu.md#every-menu-of-a-window)).

A drawn menu opens below the button (or above it where the window lacks
room), closes when the button is clicked again, and uses the same
keyboard navigation as `PopoverMenu`: Up, Down, Home, End, Page Up, Page
Down and typing move among items; Right and Left open and close submenus;
Enter and Space choose; Escape, Tab and outside presses close the menu
and return focus to the button.

`PopoverMenuButtonOptions`, `MenuBase` and `SplitButton` are not yet in
MyGo 1.0.

## Testing

In tests, `tt.Click` opens the button's menu. For system menus,
`tt.Menu`, `tt.ChooseMenuItem` and `tt.CloseMenu` inspect and choose
items; for drawn menus (`PopoverMenuButton`, `PopoverMenus`, or
`tt.SetSystemMenus(false)`), items are elements found with `tt.HasText`
and chosen with `tt.Click`.

## Accessibility

Assistive technology sees a menu button (`RoleMenuButton`), expanded
while its menu shows, and the menu with its items, check box items and
radio items.
