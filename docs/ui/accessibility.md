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

- **Controls:** `RoleButton`, `RoleLink`, `RoleCheckBox`, `RoleSwitch`,
  `RoleRadio`, `RoleRadioGroup`, `RoleSlider`, `RoleStepper`,
  `RoleProgress`, `RoleMeter`, `RoleTextField`, `RoleDisclosure`,
  `RolePopUpButton`, `RoleComboBox`, `RoleMenuButton`.
- **Structure and navigation:** `RoleGroup`, `RoleText`, `RoleImage`,
  `RoleScroll`, `RoleSeparator`, `RoleSplitter`, `RoleToolbar`,
  `RoleNavigation`, `RoleTabList`, `RoleTab`, `RoleTabPanel`,
  `RoleStatus`.
- **Collections:** `RoleList`, `RoleListItem`, `RoleTable`, `RoleRow`,
  `RoleCell`, `RoleColumnHeader`, `RoleTree`, `RoleTreeItem`, `RoleGrid`.
- **Overlays and menus:** `RoleDialog`, `RoleAlertDialog`, `RolePopup`,
  `RoleTooltip`, `RoleMenu`, `RoleMenuItem`, `RoleMenuItemCheckBox`,
  `RoleMenuItemRadio`.
- **Document edits:** `RoleDeletion`, `RoleInsertion`, for content removed
  from or added to a document, as a diff's lines or an old price struck
  out:

```go
ui.Row().Style(ui.Style{Gap: 6}).Children(func() {
	ui.Text("$40").Style(ui.Style{Strikethrough: true, TextColor: s.Palette.TextMuted}).Role(ui.RoleDeletion)
	ui.Text("$30").Role(ui.RoleInsertion)
})
```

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
text or `Label`.

## Not yet in 1.0

These accessibility APIs from pre-1.0 are not yet in 1.0: `LabelledBy`,
`DescribedBy`, `Description`, `Error`, `Invalid`, `ErrorMessage`,
`Expanded`, `Value`, `Range`, `Step`, `Level`, `PositionInSet`,
`ActiveDescendant`, `Busy`, `Current`, `AutoComplete`, `RoleDescription`,
`Controls`, `HasPopup`, `Sort`, `Orientation`, `KeyShortcuts`,
`Multiselectable`, `ReadOnly`, `Multiline`, `RowCount`, `ColumnCount`,
`RowIndex`, `ColumnIndex`, `AccessSelected`, `AccessDisabled`,
`AccessHidden`, `IgnoreInput`, `Context.Announce`, live-region
announcements (`RoleLog`, `RoleAlert`, `RoleStatus`), and the additional
ARIA roles (`RoleNone`, `RoleHeading`, `RoleRegion`, `RoleForm`,
`RoleSearch`, `RoleArticle`, `RoleTimer`, `RoleMain`, `RoleBanner`,
`RoleContentInfo`, `RoleComplementary`, `RoleRowHeader`, `RoleTreeGrid`,
`RoleListBox`, `RoleOption`).
