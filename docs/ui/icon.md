# Icon

<!-- preview icon 180 -->

`ui.Icon` shows an `*ui.SVG` as an icon: in the color of the text, which it
inherits from its ancestors as text does, whatever colors the SVG has, and
as high as the surrounding font size, keeping the SVG's aspect ratio. Icon
sets such as Lucide, Heroicons, Tabler or Material Symbols work as they
are:

```go
//go:embed icons/save.svg
var saveSVG []byte

var save = ui.MustParseSVG(saveSVG)

ui.Row().Style(ui.Style{Gap: 6, Align: s.Center}).Children(func() {
	ui.Icon(save)
	ui.Text("Save")
})
ui.Icon(save).Style(ui.Style{Width: 24, Height: 24, TextColor: s.Palette.Danger})
```

Parse SVGs once, outside the view. Set `Width` and `Height` in `Style` for
another size, and `TextColor` for another color. An icon centers itself
across its parent and does not stretch.

## In buttons

Inside a [button](button.md), which lays out its children in a row and
gives them its text color, an icon goes before the label:

```go
ui.PrimaryButton("").Label("Save").Children(func() {
	ui.Icon(save)
	ui.Text("Save").Style(ui.Style{NoWrap: true})
})
```

`Style.Pose` turns an icon, as a disclosure arrow that opens:

```go
ui.Icon(chevron).Style(func() ui.Style {
	if open.Get() {
		return ui.Style{Pose: s.Pose{Rotate: 90}}
	}
	return ui.Style{}
})
```

How MyGo draws SVGs, and what of them it draws, is on the
[Image](image.md#svgs) page. In `Draw` callbacks, `Painter.Icon` draws an
icon.

## Accessibility

Icons are decorations that assistive technology does not see, unless
`Label` names them: name a button showing only an icon instead.
