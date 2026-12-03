# Layout

Elements lay out their children with flexbox in device-independent pixels
(DIPs). Layout properties are fields of `ui.Style`, with value types from
package `style` (imported as `s`):

```go
ui.Row().Style(ui.Style{Gap: 8, Padding: s.Pad(12)}).Children(func() {
	ui.Icon(folder)
	ui.Text("Documents").Style(ui.Style{Grow: 1})
	ui.Text("12 items").Style(ui.Style{TextColor: s.Palette.TextMuted})
})
```

## Containers

- `ui.Column()` stacks its children from top to bottom and stretches them
  across its width (`Direction: s.Vertical`, `Align: s.Stretch`).
  `ui.Box()` is a column too.
- `ui.Row()` lays its children out side by side and centers them
  vertically (`Direction: s.Horizontal`, `Align: s.Center`).
- `ui.Spacer()` takes the free space along its parent's direction
  (`Grow: 1`), pushing siblings apart.
- `ui.Divider()` draws a 1 DIP line across its parent's direction.
- `ui.ScrollView()` scrolls its children vertically (`Overflow: s.Scroll`,
  `Grow: 1`). For long collections, [`List`](list.md), [`Table`](table.md),
  [`Tree`](tree.md) and [`GridView`](grid-view.md) mount only the rows in
  view.

Any element can set `Direction: s.Horizontal` or `Direction: s.Vertical`
in its `ui.Style`.

## Sizes

Size fields (`Width`, `Height`, `MinWidth`, `MaxWidth`, `MinHeight`,
`MaxHeight`) take a `s.Length`:

- A positive number is DIPs: `Width: 240`.
- `s.Px(0)` sets 0 DIPs explicitly (because the zero value `0` means "not
  set" so `Style.With` can merge styles).
- `s.Percent(p)` takes a percentage of the parent's content box (when
  bounded).
- `s.Fill` takes 100% of the parent's content box.
- `s.Auto` sizes to the element's content (the default).

```go
var card = ui.Style{
	Width:    s.Fill,
	MaxWidth: 540,
	MinWidth: s.Px(0), // allows shrinking inside a flex row
}
```

- `Grow` (`float32`) gives the element a share of remaining space along
  its parent's direction, like CSS's `flex-grow`.
- `NoShrink: true` prevents the element from shrinking below its size when
  space is tight (like `flex-shrink: 0`).

Borders and padding are included within an element's `Width` and `Height`
(`box-sizing: border-box`).

## Spacing

- `Padding` (`s.Edges`) sets the room inside the element's border around
  its children, built with `s.Pad`: one value for all four sides
  (`s.Pad(12)`), two for vertical and horizontal (`s.Pad(8, 16)`), or four
  for top, right, bottom and left (`s.Pad(8, 12, 8, 16)`). `s.Pad(0)`
  clears padding explicitly.
- `Gap` (`float32`) sets the space between children along the container's
  direction, between the lines of a wrapping container, and between the
  columns and rows of a [grid](grid.md). `GapX` and `GapY` set the room
  horizontally and vertically over it: a row's `GapX` is between its
  children, its `GapY` between its lines.

## Wrapping

`Wrap: true` breaks the children onto more lines where they do not fit
along the direction, as tags and chips do. Each line is as high as its
highest child, children grow (`Grow`) into the room left on their own
line, and `AlignContent` places the lines across the direction: `s.Start`
(the default), `s.Center`, `s.End`, `s.Stretch` (the lines share the room
left) or the spaces. A [token field](token-field.md)'s chips wrap so.

```go
var tags = ui.Style{Direction: s.Horizontal, Wrap: true, GapX: 6, GapY: 4}

ui.Row().Style(tags).Children(func() {
	ui.For(app.tags, func(t string) string { return t }, func(t string) {
		ui.Badge(t)
	})
})
```

## Alignment

One alignment type, `s.Align`, serves `Align`, `Justify` and `AlignSelf`:

- **`Justify`** places children along the container's direction:
  `s.Start` (default), `s.Center`, `s.End`, `s.SpaceBetween`,
  `s.SpaceAround` and `s.SpaceEvenly`.
- **`Align`** places children across the container's direction:
  `s.Stretch` (default for columns), `s.Start`, `s.Center` (default for
  rows) and `s.End`.
- **`AlignSelf`** overrides the parent's `Align` for a single child.

```go
ui.Column().Style(ui.Style{
	Width:   s.Fill,
	Height:  s.Fill,
	Align:   s.Center,
	Justify: s.Center,
	Gap:     12,
}).Children(func() {
	ui.Text("Welcome")
	ui.PrimaryButton("Continue").OnClick(next)
})
```

## Positioning

`Position: s.Absolute` takes an element out of its parent's flow and
places it by `Top`, `Right`, `Bottom` and `Left` (`s.Length`, measured
from the parent's edges):

```go
ui.Box().Style(ui.Style{Width: 44, Height: 44, Align: s.Center, Justify: s.Center}).Children(func() {
	ui.Icon(bell).Style(ui.Style{FontSize: 24})
	ui.Badge("3").Style(ui.Style{Position: s.Absolute, Top: s.Px(0), Right: s.Px(0)})
})
```

Siblings paint in the order they were made, and later ones take the
pointer first where they overlap.

## Overflow and visibility

- **`Overflow`** controls children that extend past the box: `s.Visible`
  (default), `s.Clip` (clips to the box's rounded corners), `s.Scroll`
  (vertical scrolling), `s.ScrollX` (horizontal scrolling) and
  `s.ScrollBoth`.
- **`Element.Hidden(v)`** hides an element and its children while `v`
  (a `bool`, signal, memo or function) is true: it takes no room, paints
  nothing, takes no input, and is hidden from assistive technology, while
  preserving its state, scroll position and signals for when it shows
  again. By contrast, `ui.Show` mounts and disposes its branch's elements
  each time the condition flips.

```go
ui.Column().Hidden(func() bool { return !showDetails.Get() }).Children(func() {
	ui.TextArea(notes)
})
```

To inspect layout boxes, padding and gaps live, open the
[inspector](inspector.md#showing-layouts) and toggle a container's layout
overlay. To animate size or position changes, see [Motion](motion.md).

## Grids

`Columns` and `Rows` lay the children out in a grid, as CSS grid does,
with tracks of DIPs, shares of the room and content: see [Grid](grid.md).

```go
var cards = ui.Style{Columns: s.Repeat(3, s.Fr(1)), Gap: 12}
```

## Not yet in 1.0

`Margin` and auto margins, `WrapReverse`, `Reverse` direction, `Baseline`
alignment, `AspectRatio`, `Sticky` positioning, `Attach`, `ZIndex`,
`Dividers`, `Invisible`, `Debug` outlines, and right-to-left logical edges
are not yet in 1.0.
