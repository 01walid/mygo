# Find bar

<!-- preview find-bar 200 -->

A standalone `ui.FindBar` widget is not yet in MyGo 1.0.

The [code editor](code-editor.md) and [diff viewer](diff-viewer.md) in
package `ui/editor` have their own built-in find and replace bar, opened
with Cmd+F (Ctrl+F elsewhere), which you can customize through
`State.RenderFindBar` and `editor.DefaultFindBar`.

For search in your own views, build a bar with `ui.Show`, `ui.TextInput`,
and `ui.Shortcut`:

```go
finding := ui.NewSignal(false)
query := ui.NewSignal("")
match := ui.NewSignal(0)
matches := ui.NewMemoFunc(func() []int { return findMatches(query.Get()) }, nil)

step := func(d int) {
	n := len(matches.Peek())
	if n > 0 {
		match.Set((match.Peek() + d + n) % n)
	}
}

ui.Shortcut(ui.Cmd, ui.KeyF, func() { finding.Set(true) })
ui.Show(finding, func() {
	ui.Row().Role(ui.RoleToolbar).Label("Find").Style(ui.Style{Gap: 6, Align: s.Center}).Children(func() {
		ui.TextInput(query).Placeholder("Find").Label("Find").
			OnSubmit(func() { step(1) }).
			OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyEscape && k.Mods == 0 {
					finding.Set(false)
					return true
				}
				return false
			}).Focus()
		ui.Text(func() string {
			n := len(matches.Get())
			if n == 0 {
				return "No matches"
			}
			return fmt.Sprintf("%d of %d", match.Get()+1, n)
		}).Style(ui.Style{TextColor: s.Palette.TextMuted, NoWrap: true})
		ui.Button("Previous").OnClick(func() { step(-1) })
		ui.Button("Next").OnClick(func() { step(1) })
		ui.Button("Done").OnClick(func() { finding.Set(false) })
	})
})
```
