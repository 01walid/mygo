# Tooltip

<!-- preview tooltip 160 -->

`Tooltip` shows a tip once the pointer rests on an element, or when keyboard
focus moves to it from the keyboard, and sets the element's description for
assistive technology:

```go
ui.Button("").Label("Share").Tooltip("Share with others").OnClick(share).Children(func() {
	ui.Icon(shareIcon)
})
```

`Tooltip` takes a `string`, or a signal, memo, or function returning one,
which it follows while showing:

```go
ui.Button("Commit").
	Disabled(func() bool { return staged.Get() == 0 }).
	Tooltip(func() string {
		if staged.Get() == 0 {
			return "Stage changes to commit them"
		}
		return "Commit staged changes"
	}).
	OnClick(commit)
```

## Behavior

- **Timing.** A tip appears after the pointer rests on the element for `0.6`
  seconds (`Theme.TooltipDelay`), or immediately when keyboard focus lands on
  the element. Within two thirds of the delay (`0.4` seconds by default) after
  a tip hides, the next tip appears immediately, so moving across a toolbar
  feels instant.
- **Placement.** The tip goes above the element, centered (`SideTop`, offset
  `6`), or flips below it when there is no room above.
- **Dismissal.** Moving the pointer off the element hides the tip. Pressing
  the element or pressing Escape hides it until the pointer (or focus) leaves
  and returns.
- **Nesting and disabled elements.** Over nested elements, the innermost
  element's tip shows, and only one tip shows at a time. A disabled element
  still shows its tip under the pointer so it can explain why it is
  unavailable; it still takes no clicks or keyboard focus.

The tip uses `s.Palette.Text` as its background and `s.Palette.Background` for
its text.

## The delay

`Theme.TooltipDelay` controls how long the pointer rests before a tip appears:
`0` is `0.6` seconds, and a negative duration shows tips immediately. The warm
window where the next tip appears immediately scales with it (two thirds of
the delay):

```go
c := ui.Current()
t := *c.Theme()
t.TooltipDelay = 300 * time.Millisecond
c.SetTheme(&t)
```

## Not yet in MyGo 1.0

`ui.TooltipBase` (custom tooltip elements), `ui.Themed` (per-subtree theme
overrides), `AccessDisabled`, and `Truncated` are not yet in MyGo 1.0. For a
custom floating panel attached to an element, use [`ui.Popover`](popover.md)
or [`ui.Overlay`](overlays.md).

## Accessibility

`Tooltip` sets the element's accessible description, which assistive
technology reads after its name, and renders the floating tip with
`RoleTooltip`.
