# Toolbar

<!-- preview toolbar 190 -->

`ui.Toolbar` makes a horizontal row of controls, as along the top of a
window: buttons, [back and forward buttons](history-buttons.md),
[segmented controls](segmented.md) and [menu buttons](menu-button.md).
Plain buttons (`ui.Button`, `ui.BackButton`, `ui.ForwardButton`) drop
their resting background and border until hovered unless you style them
yourself. `ui.Spacer` pushes the controls after it to the end.

```go
bold := ui.NewSignal(false)
italic := ui.NewSignal(false)
toggled := ui.Style{Checked: &ui.Style{Background: s.Palette.Accent.Alpha(0.18)}}

ui.Toolbar(func() {
	ui.BackButton(router)
	ui.ForwardButton(router)
	ui.Button("Bold").Style(toggled).Checked(bold).OnClick(func() { bold.Set(!bold.Peek()) })
	ui.Button("Italic").Style(toggled).Checked(italic).OnClick(func() { italic.Set(!italic.Peek()) })
	ui.Spacer()
	ui.Button("Share").OnClick(share)
}).Label("Format")
```

## Keyboard

A toolbar is one stop of Tab: Left and Right move focus among its
enabled controls, Home and End jump to the first and last, and Tab moves
past the toolbar.

Automatic overflow into a menu when controls do not fit (along with
`Toggle`, `ToggleGroup` and `SplitButton`) is not yet in MyGo 1.0.

## Accessibility

Assistive technology sees a toolbar (`RoleToolbar`), named by `Label`,
holding its controls.
