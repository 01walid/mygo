# Accessibility

Assistive technology, such as VoiceOver on macOS, Orca on Linux and
Narrator or NVDA on Windows, reads a window's native UI as it reads other
apps: the widgets with their roles, names, values and states, the texts,
and the elements that take the focus, as the content changes. It acts on
them as the keyboard and the pointer would: it focuses elements, presses
buttons, scrolls to items, steps sliders and steppers, expands and
collapses tree items, and edits or selects text inputs.

MyGo builds the accessibility tree only once assistive technology asks, so
apps pay nothing for it otherwise.

## Names and keys

Widgets describe themselves, and `ui.Text` reads as text named by its
content. Controls without visible text, such as sliders, text inputs or
icon-only buttons, need a `Label`, which also finds them in
[tests](testing.md). `Label` takes a string, or a signal, memo or function
giving one:

```go
ui.Slider(volume, 0, 100).Label("Volume")
ui.TextInput(query).Placeholder("Search").Label("Search")
ui.Box().Style(ui.Style{Width: 24, Height: 24}).Draw(drawIcon).Label("Unread messages")
```

`Element.Key` names an element for the [automation
plugin](../plugins/automation.md), whose clients find it across runs as
they find keyed rows of `For`, `List`, `Table` and `Tree`:

```go
ui.Button("Add").Key("add").OnClick(add)
```

## Roles

An element appears in the accessibility tree when it is a text, takes the
focus or clicks, or has a `Role` or a `Label`. Built-in widgets set their
own roles; for a custom element drawn as a control of your own, set `Role`:

```go
ui.Box().Style(ui.Style{Width: 36, Height: 20}).
	Focusable().Role(ui.RoleSwitch).Label("Wi-Fi").Checked(wifi).
	OnClick(func() { wifi.Set(!wifi.Peek()) })
```

Available roles in `package ui`:

- **Controls:** `RoleButton`, `RoleToggleButton`, `RoleLink`,
  `RoleCheckBox`, `RoleSwitch`, `RoleRadio`, `RoleRadioGroup`,
  `RoleSlider`, `RoleStepper`, `RoleProgress`, `RoleMeter`,
  `RoleTextField`, `RoleDisclosure`, `RolePopUpButton`, `RoleComboBox`,
  `RoleMenuButton`, `RoleColorWell`.
- **Structure and navigation:** `RoleGroup`, `RoleText`, `RoleHeading`,
  `RoleImage`, `RoleScroll`, `RoleSeparator`, `RoleSplitter`,
  `RoleToolbar`, `RoleNavigation`, `RoleTabList`, `RoleTab`,
  `RoleTabPanel`, `RoleStatus`, `RoleLog`, `RoleTimer`, `RoleAlert`,
  `RoleArticle`.
- **Landmarks:** `RoleRegion` (named with `Label`), `RoleMain`,
  `RoleBanner`, `RoleContentInfo`, `RoleComplementary`, `RoleSearch`,
  `RoleForm`, which screen readers list to move between.
- **Collections:** `RoleList`, `RoleListItem`, `RoleListBox`,
  `RoleOption`, `RoleTable`, `RoleRow`, `RoleCell`, `RoleColumnHeader`,
  `RoleRowHeader`, `RoleTree`, `RoleTreeItem`, `RoleTreeGrid`, `RoleGrid`.
  A list box's options are selectable, `Checked` (or `AccessSelected`)
  saying which is selected.
- **Overlays and menus:** `RoleDialog`, `RoleAlertDialog`, `RolePopup`,
  `RoleTooltip`, `RoleMenu`, `RoleMenuBar`, `RoleMenuItem`,
  `RoleMenuItemCheckBox`, `RoleMenuItemRadio`.
- **Document edits:** `RoleDeletion`, `RoleInsertion`, for content removed
  from or added to a document, as a diff's lines or an old price struck
  out:

```go
ui.Row().Style(ui.Style{Gap: 6}).Children(func() {
	ui.Text("$40").Style(ui.Style{Strikethrough: true, TextColor: s.Palette.TextMuted}).Role(ui.RoleDeletion)
	ui.Text("$30").Role(ui.RoleInsertion)
})
```

The children of buttons, check boxes, switches, radios, sliders, tabs,
images, menu items and the like are presentational, as in ARIA: such an
element reads as one, named by the texts inside it when it has no
`Label`, so that a button showing an icon and "Save" reads as the button
"Save", not as a button and a text.

## States and visibility

Elements report their interactive states automatically:

- `Focusable()` marks an element as focusable and puts it in Tab order.
- `Disabled(v)` marks an element as disabled, takes it out of focus and
  input, and applies its `Disabled` style. `v` may be a `bool`, signal,
  memo or function.
- `Checked(v)` marks a check box, switch, radio, toggle or menu item as
  checked and applies its `Checked` style.
- `Hidden(v)` hides an element and its children from layout, painting,
  input and assistive technology while keeping their state in memory.
- Modal overlays (`ui.Dialog` and `ui.AlertDialog`) hide everything behind
  them from assistive technology while open.
- `AccessHidden(v)` leaves an element and those inside it out of the tree
  while they still show, as HTML's `aria-hidden`: a page sliding out, the
  cards behind the front one of a stack.
- `IgnoreInput(v)` lets the pointer and the keyboard pass an element and
  those inside it, which still show and read: a row's delete button shown
  only while the row is hovered. With `AccessHidden` too, they are inert.
- `AccessDisabled(v)` tells assistive technology that an element and those
  inside it are unavailable, as HTML's `aria-disabled`, while they keep the
  focus and the pointer: a submit button while the form is not valid,
  whose `Tooltip` says why.
- `AccessSelected(v)` says an option, a tab or a cell is selected without
  showing it as `Checked`; on an option it replaces `Checked`.
- `PositionInSet(pos, size)` gives an element's place among all of its
  set, for a list that makes only the items in view ("12 of 50").
- `Controls(target)` names the element an element controls, as a
  disclosure button's region; screen readers offer to move there.
- `Lang(tag)` sets the language of the texts inside an element, a BCP 47
  tag, in which the text stack draws them, as the Han characters of
  Japanese apart from Chinese.
- `LabelledBy(label)` names an element by another one, as a form's label
  beside its input; `Description(text)` and `DescribedBy(desc)` tell more
  than the name, as help text read after it.
- `Invalid(v)` says what was typed is not valid, and `ErrorMessage(msg)`
  names the element saying why.
- `ActiveDescendant(child)` names the option a field highlights while it
  keeps the focus, as a combobox's (`ComboboxBase` sets it).
- `Sort(dir)` tells the order a table's rows are sorted in by the column
  whose header the element is.

```go
ui.Button("Delete").OnClick(remove).IgnoreInput(func() bool { return !hovered.Get() })
ui.Column().AccessHidden(leaving).Children(oldPage)
ui.Text("直").Lang("ja")
```

## Announcements

`Context.Announce` asks screen readers to read a text out once, after what
they are reading: news the focus does not bring, as a task done. Toasts
announce their title and description so.

Elements with the roles of live regions are read out as they change:
what a `RoleLog` gains and a `RoleStatus`'s text after what screen
readers are reading, a `RoleAlert`'s at once. `Tester.Alerts` returns
what alerts read out.

```go
ui.Button("Export").OnClick(func() {
	app.export()
	c.Announce("Exported 12 photos")
})
```

## Custom descriptions

Widgets that keep their own text, selection, range or virtual items, such
as a code editor or diff viewer, describe them with `Element.Access` and
`Element.AccessChildren`:

```go
el.Access(func(n *platform.AccessNode) {
	n.Value = doc.Text()
	n.SelStart, n.SelEnd = doc.Selection()
})
```

`Access` runs when the accessibility tree is read, after the element's
role, label and states are filled in. Call `el.Repaint()` or
`el.Relayout()` when what it describes changes. `AccessChildren` appends
synthetic child nodes under the element (for example, the visible lines of
a diff) with stable IDs derived from the parent's `ID`.

## Testing

A `ui.Tester` inspects the tree that assistive technology receives via
`Tester.Access()`, which returns a `*platform.AccessTree`:

```go
tt := ui.NewTester(view, 400, 300)
tree := tt.Access()
for _, n := range tree.Nodes {
	if n.Role == ui.RoleSwitch && n.Label == "Wi-Fi" {
		// inspect n.States, n.Value, n.Bounds, ...
	}
}
```

`Tester.Find`, `Click`, `Focus` and `Checked` also match elements by their
text or `Label`. `Tester.UseScreenReader` has the window read as by a
screen reader, after which `Tester.Announcements` returns what the view
announced.

## Not yet in 1.0

These accessibility methods of elements from pre-1.0 are not yet in
1.0: `Error`, `Expanded`, `Value`, `Range`, `Step`, `Level`, `Busy`,
`Current`, `RoleDescription`, `HasPopup`, `Orientation`, `KeyShortcuts`,
`Multiselectable`, `ReadOnly`, `Multiline`, `RowCount`, `ColumnCount`,
`RowIndex` and `ColumnIndex` (set them in `Element.Access`), and
`RoleNone`.
