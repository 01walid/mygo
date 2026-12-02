# Outline

<!-- preview outline 320 -->

In MyGo 1.0, [`ui.Tree`](tree.md) replaces `ui.Outline` and `ui.OutlineState`:
`ui.Tree` is virtualized, making only the rows in view as a [list](list.md)
does, so large hierarchies of thousands of items stay fast without a separate
outline widget.

```go
type Entry struct {
	Path string
	Kids []*Entry
}

chosen := ui.NewSignal("")
open := ui.NewSet("src")

ui.Tree(roots,
	func(e *Entry) string { return e.Path },
	func(e *Entry) []*Entry { return e.Kids },
	func(e *Entry, r ui.TreeRow) {
		ui.Text(path.Base(e.Path)).Style(ui.Style{NoWrap: true})
	},
).RowHeight(26).Select(chosen).Expanded(open).
	RowLabel(func(e *Entry) string { return path.Base(e.Path) }).
	Label("Outline")
```

Set `RowHeight` when every row shares a height to avoid measuring rows as the
user scrolls. Control which branches are open through the `*ui.Set[K]` passed
to `Expanded` (`open.Add`, `open.Delete`, `open.Toggle`, `open.Replace`).

See [Tree](tree.md) for `TreeRow`, selection, keyboard navigation, and
accessibility.

## Not yet in MyGo 1.0

- **Outlines in columns (`ui.OutlineTable`)** — a virtualized tree laid out in
  a [table](table.md)'s resizable, sortable columns — is not yet in MyGo 1.0.
- **Custom row prefixes (`Prefix`, `Indent`)** and recursive Option/Alt-click
  expansion are not yet in MyGo 1.0.
