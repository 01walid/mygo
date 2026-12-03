# Scroll view

<!-- preview scroll 280 -->

`ui.ScrollView` makes a container that scrolls its children vertically
(its base style is `ui.Style{Overflow: s.Scroll, Grow: 1}` with role
`ui.RoleScroll`):

```go
ui.ScrollView().Style(ui.Style{Padding: s.Pad(16), Gap: 12}).Children(func() {
	ui.For(posts, func(p Post) int { return p.ID }, func(p Post) {
		post(p)
	})
})
```

To scroll horizontally or in both directions, set `Overflow: s.ScrollX`
or `Overflow: s.ScrollBoth` on a `ui.Row`, `ui.Column` or `ui.Box`:

```go
ui.Row().Style(ui.Style{Overflow: s.ScrollX, Gap: 12, Padding: s.Pad(16)}).Children(func() {
	ui.For(cards, func(c Card) int { return c.ID }, func(c Card) {
		cardView(c)
	})
})

ui.Box().Style(ui.Style{Width: s.Fill, Height: s.Fill, Overflow: s.ScrollBoth}).Children(canvasContent)
```

Scroll containers respond to the mouse wheel (40 DIPs per notch; holding
Shift scrolls horizontally), touchpads (exact DIP deltas), and touch
screens (axis-locked panning, fling deceleration, and overscroll bounce
on iOS / yield on Android). Unchanged children that move by whole device
pixels during scrolling replay their painted ops translated rather than
repainting.

Give a scroll container a bounded size or `Grow: 1` (the default on
`ui.ScrollView`). For long collections of rows or items, use a
virtualized [List](list.md), [Table](table.md), [Tree](tree.md) or
[GridView](grid-view.md), which only create elements for the items in
view.

## Scrolling into view

Moving keyboard focus scrolls ancestor scroll containers automatically to
show the focused element (and a focused `TextInput` or `TextInputClient`
reveals its caret).

To scroll an element or a sub-rectangle of it into view from a handler or
effect, call `Element.Reveal(r)`:

```go
var match ui.Element
ui.Text(line).Ref(&match)

// Scroll ancestor scroll containers just enough to show match's box:
b := match.Bounds()
match.Reveal(ui.Rect{W: b.W, H: b.H})
```

`r` is relative to the element's box, so a tall widget (such as a code
editor or document view) can reveal a specific line or caret rectangle.
Virtualized lists also provide `ListElement.ScrollTo`,
`ListElement.ScrollBy` and `ListElement.Reveal`.

`Element.ScrollIntoView` scrolls the containers around an element to show
it where its pose shows it, at `Align` (`s.Start` at their top,
`s.Center` in their middle, `s.End` at their bottom, or as little as
shows it whole), smoothly with an `Animation`:

```go
row.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, Animation: &ui.Smooth})
```

## Scrolling from code

`Element.ScrollTo(x, y)` scrolls a scroll container to `(x, y)` in its
content, at once, or, given an animation, smoothly, in frames that only
paint. The wheel, a finger or another `ScrollTo` takes over from a scroll
on its way; while the desktop asks for less motion, it scrolls at once:

```go
var feed ui.Element
ui.ScrollView().Ref(&feed).Children(posts)

ui.Button("Back to top").OnClick(func() { feed.ScrollTo(0, 0, ui.Smooth) })
```

`Element.InView` follows whether an element shows within the containers
around it, to load what it shows as it nears or bring it in as it
scrolls into view (see [Motion](motion.md#in-view-and-scrolling)).

## Pull to refresh

On touch screens, `Element.PullToRefresh` adds pull-to-refresh to a
vertical scroll container:

```go
refreshing := ui.NewSignal(false)
c := ui.Current()

ui.ScrollView().PullToRefresh(refreshing, func() {
	go func() {
		got := fetchFeed()
		c.Post(func() {
			items.Set(got)
			refreshing.Set(false)
		})
	}()
}).Children(feed)
```

Pulling past the top sets `refreshing` to true, shows a spinning
indicator and runs the callback; setting `refreshing` back to false
dismisses the indicator.

## Custom scroll handling

An element that scrolls its own content — such as a terminal, code editor
or pannable chart — can intercept wheel and touchpad input before
ancestor scroll containers with `Element.OnScroll`:

```go
ui.Box().Style(ui.Style{Grow: 1}).OnScroll(func(ev ui.ScrollEvent) bool {
	dx, dy := ev.Distance() // DIPs (converts wheel lines using 40 DIPs/line)
	pan(dx, dy)
	return true // consumed; return false to pass to ancestor scroll containers
})
```

`ui.ScrollEvent` carries `X`, `Y` (element-relative pointer coordinates),
`DX`, `DY`, `Precise`, `Momentum`, and `Mods`.

For custom virtualized widgets placed inside a `ScrollView` (such as a
full-height editor), `Element.Placer` paired with `Element.Shown()`
re-places only the visible slice whenever an ancestor scroll view moves.

## Scroll bars

When content overflows a scroll container, MyGo paints a 6 DIP rounded
thumb inset 2 DIPs from the edge using `Theme.Scrollbar`
(`s.Palette.Scrollbar`). On touch screens, scroll indicators appear while
scrolling and fade out when idle.

## Accessibility

`ui.ScrollView` has `ui.RoleScroll`; assistive technology sees a scroll
area and can scroll elements inside it into view.

## Not yet in 1.0

- External `ScrollState` / `TrackScroll`, and animated scrolling of
  virtualized lists.
- `Sticky` elements and `ScrollSnap` / `SnapAlign`.
- `ScrollbarStyle`, `ScrollbarInsets`, `Scrollbars(bool)`,
  `ScrollbarAxes`, `KeepScrollbars`, and `ui.Scrollbar` /
  `Painter.Scrollbar` helpers.
