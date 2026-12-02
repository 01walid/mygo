# Grid

<!-- preview grid 260 -->

CSS-grid layout (`ui.Grid`, `ColumnTracks`, `RowTracks`, `Fr`, `ColumnSpan`,
`RowSpan`) is not yet in MyGo 1.0. The 1.0 layout engine lays out flex rows
and columns only (see [Layout](layout.md)).

## Alternatives in 1.0

- **Two-column panes and forms:** use `ui.Row()` and `ui.Column()` with fixed
  widths, `Grow`, and `Gap`:

```go
var (
	form    = ui.Style{Gap: 8}
	formRow = ui.Style{Direction: s.Horizontal, Gap: 12, Align: s.Center}
	label   = ui.Style{Width: 80, NoShrink: true, TextColor: s.Palette.TextMuted}
	field   = ui.Style{Grow: 1}
)

ui.Column().Style(form).Children(func() {
	ui.Row().Style(formRow).Children(func() {
		ui.Text("Email").Style(label)
		ui.TextInput(email).Label("Email").Style(field)
	})
	ui.Row().Style(formRow).Children(func() {
		ui.Text("Bio").Style(label)
		ui.TextArea(bio).Label("Bio").Style(field)
	})
})
```

- **Grids of many items:** use [`ui.GridView`](grid-view.md), which fits as
  many columns as the width allows and makes only the rows in view.
- **Rows aligned in columns:** use [`ui.Table`](table.md).
