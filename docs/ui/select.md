# Select

<!-- preview select 230 -->

`ui.Select` makes a drop-down choosing one of a list of strings into a
`*ui.Signal[string]`: a click on it, or Enter, Space, Up or Down while it
has the keyboard focus, opens its options below it. In the open list, the
arrows, Home, End and typing the first letters of an option move among
them, and Enter, Space or a click chooses one. Escape closes the list, and
a press outside closes it and goes no further.

```go
plan := ui.NewSignal("Pro")

ui.Select(plan, []string{"Free", "Pro", "Team"}).Label("Plan")
```

`options` is a `[]string`, or a function, `*ui.Signal[[]string]` or
`*ui.Memo[[]string]` giving one, read as the options open:

```go
plans := ui.NewSignalFunc([]string{"Free", "Pro", "Team"}, slices.Equal)
ui.Select(plan, plans).Label("Plan")
```

The popup shows above the select where there is no room below it, scrolls
when there are more options than the window has room for, and gives the
focus back to the select as it closes. To react to a change, read the
signal in a binding, `ui.Watch` or `ui.Effect`.

For a long list that typing filters, use a [combobox](combobox.md); for a
few options shown at once, a [segmented control](segmented.md).

## Style

`Style` merges over the select's own button style, and `Disabled` takes a
bool, signal, memo or function giving one.

## Headless

`ui.SelectBase(selected)` is a select without a look, of any comparable
type: its `Trigger` opens the options that `Popup` makes with
`Item(value)`, each styled and filled by the app. The option with the
focus is the highlighted one (`Focused` style), the chosen one `Checked`:

```go
sel := ui.SelectBase(size)
sel.Trigger.Label("Size").Style(triggerStyle).Children(func() { ui.Text(size) })
sel.Popup(func(panel ui.Element) {
	panel.Style(panelStyle)
	for _, v := range []string{"S", "M", "L"} {
		sel.Item(v).Label(v).Style(optionStyle).Children(func() { ui.Text(v) })
	}
})
```

Pressing the select, moving to an option and releasing chooses it, as the
system's pop-up buttons do.

## Accessibility

Assistive technology sees a pop-up button (`ui.RolePopUpButton`) whose
value is the choice, named by its `Label`, expanding while open. While
open, the options appear as a list (`ui.RoleList`) of list items
(`ui.RoleListItem`), with the current choice marked selected and checked.
