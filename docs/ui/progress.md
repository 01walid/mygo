# Progress bar

<!-- preview progress 180 -->

`ui.ProgressBar` makes a bar filled to a value between 0 and 1. The value
is a `float64`, or a signal, a memo or a function giving one, which the
bar follows, repainting only itself as it changes:

```go
done := ui.NewSignal(2)
const total = 5
ui.ProgressBar(func() float64 {
	return float64(done.Get()) / float64(total)
}).Label("Uploading")
```

Values below 0 or `NaN` draw empty; values above 1 draw full. The bar
stretches across its column and has a minimum width of 40 DIPs; give it a
`Width` in `Style` inside a row.

It fills in the theme's `Accent` color over a track in `s.Palette.Border`.
Use `Style` to change its track color, height or corner radius:

```go
ui.ProgressBar(progress).Style(ui.Style{
	Height:     8,
	Radius:     4,
	Background: s.Palette.Surface,
}).Label("Syncing")
```

An indeterminate progress bar for work of unknown length is not yet in
1.0. For a level that is not progress, as a disk's use, use a
[meter](meter.md).

## Accessibility

Assistive technology sees a progress indicator of the value from 0 to 1,
named by its `Label`.
