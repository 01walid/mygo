# Combobox

<!-- preview combobox 280 -->

`ui.Combobox` makes a text field choosing a `*ui.Signal[string]` among
options: the field shows the current choice, and typing filters the options
below it, those starting with what was typed first and those containing it
after. A click on the field, or Up or Down while closed, shows all options.
Up and Down move among them, Enter or a click chooses one, Escape closes
the list, and the field shows the choice again when it loses the focus.

```go
font := ui.NewSignal("Georgia")
fonts := []string{"Arial", "Courier New", "Georgia", "Helvetica", "Times New Roman"}

ui.Combobox(font, fonts).Label("Font").Style(ui.Style{Width: 240})
```

`options` is a `[]string`, or a function, `*ui.Signal[[]string]` or
`*ui.Memo[[]string]` giving one, read as the options open or filter. The
field keeps the keyboard focus while the user types and chooses, and
updates if the app sets `selected` to another value.

`ui.Combobox` returns a `*ui.TextInputElement`, so `Placeholder`,
`ReadOnly`, `OnSubmit`, `Disabled`, `Label` and `Style` work on it as on a
[text input](text-input.md):

```go
ui.Combobox(font, fonts).Placeholder("Choose a font").Label("Font")
```

To react to a new choice, read the signal in a binding, `ui.Watch` or
`ui.Effect`.

For a short list without typing, use a [select](select.md).

## Accessibility

Assistive technology sees a combo box (`ui.RoleComboBox`) named by its
`Label` (or `Placeholder`), editable as a text field, that expands while
its options are open. While open, the options appear as a list
(`ui.RoleList`) of list items (`ui.RoleListItem`), with the current choice
marked selected and checked.
