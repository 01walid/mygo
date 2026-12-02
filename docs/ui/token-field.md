# Token field

<!-- preview token-field 260 -->

`ui.TokenField` (a field of removable tag/recipient chips with inline
completion suggestions) is not yet in MyGo 1.0.

## Alternatives in 1.0

For picking a value from a filtered list of suggestions, use
[`ui.Combobox`](combobox.md). For an editable list of tags, combine a
`ui.NewSignalFunc` slice with `ui.For`, `ui.Button`, and `ui.TextInput`:

```go
var (
	chipRow = ui.Style{Direction: s.Horizontal, Gap: 6, Align: s.Center}
	chip    = ui.Style{Direction: s.Horizontal, Gap: 4, Align: s.Center,
		Padding: s.Pad(2, 8), Radius: 999, Background: s.Palette.Surface,
		BorderWidth: 1, BorderColor: s.Palette.Border}
	remove  = ui.Style{Padding: s.Pad(0, 4), MinHeight: 18, FontSize: 11}
)

tags := ui.NewSignalFunc([]string{"go", "native"}, slices.Equal)
draft := ui.NewSignal("")

add := func() {
	tag := strings.TrimSpace(draft.Peek())
	if tag == "" || slices.Contains(tags.Peek(), tag) {
		return
	}
	tags.Update(func(ts []string) []string { return append(slices.Clone(ts), tag) })
	draft.Set("")
}

ui.Column().Style(ui.Style{Gap: 8}).Children(func() {
	ui.Row().Style(chipRow).Children(func() {
		ui.For(tags, func(t string) string { return t }, func(t string) {
			ui.Row().Style(chip).Children(func() {
				ui.Text(t).Style(ui.Style{FontSize: 12})
				ui.Button("×").Label("Remove " + t).Style(remove).OnClick(func() {
					tags.Set(slices.DeleteFunc(slices.Clone(tags.Peek()), func(v string) bool { return v == t }))
				})
			})
		})
	})
	ui.TextInput(draft).Placeholder("Add a tag…").Label("Tags").OnSubmit(add)
})
```
