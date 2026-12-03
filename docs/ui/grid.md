# Grid

<!-- preview grid 260 -->

An element whose `ui.Style` sets `Columns` (or `Rows`) lays its children
out in a grid, as CSS grid does: they fill its cells row by row, and it adds
rows as they need them. `s.Repeat(3, s.Fr(1))` makes three columns of equal
width; `s.Tracks` sets them one by one, as `s.Fixed(220)` DIPs, `s.Fr(1)`,
a share of the room the others leave, or `s.FitContent()`, as wide as their
content:

```go
var (
	photos = ui.Style{Columns: s.Repeat(3, s.Fr(1)), Gap: 12}
	form   = ui.Style{Columns: s.Tracks(s.FitContent(), s.Fr(1)), GapX: 16, GapY: 8}
	title  = ui.Style{FontWeight: s.Bold, ColumnSpan: -1} // across every column
	bioBox = ui.Style{RowSpan: 2}
)

ui.Box().Style(photos).Children(func() {
	ui.For(app.photos, func(p Photo) int { return p.ID }, func(p Photo) {
		ui.Image(p.Thumb).Style(ui.Style{Height: 96, Radius: 8})
	})
})

ui.Box().Style(form).Children(func() {
	ui.Text("Profile").Style(title)
	ui.Text("Email")
	ui.TextInput(app.email).Label("Email")
	ui.Text("Bio")
	ui.TextArea(app.bio).Label("Bio").Style(bioBox)
})
```

The tracks are values: the same tracks make the same `s.TrackList`, so a
style that returns `s.Repeat(n, s.Fr(1))` from a binding lays the grid out
again only when `n` changes.

## Minimums

An `Fr` track shares the room even where its content is wider, as CSS's
`minmax(0, 1fr)`. `Min` gives a track a least size, as CSS's
`minmax(240px, 1fr)`: a main pane beside a side column that keeps a
readable width, the grid overflowing its box (and a scroll around it
scrolling) rather than squeezing the pane. An `Fr` track whose share would
be less keeps its minimum, and the other `Fr` tracks share what is left.
`MinContent` makes an `Fr` track no smaller than its children's content,
their min-content widths and `MinWidth`s (heights, for rows), as CSS's
plain `1fr`, which is `minmax(auto, 1fr)`: a toolbar's label column that
takes the room left but never gets narrower than its label's longest word,
or its `MinWidth`.

```go
var (
	panes   = ui.Style{Columns: s.Tracks(s.Fr(1).Min(240), s.Fixed(320))}
	toolbar = ui.Style{Columns: s.Tracks(s.Fr(1).MinContent(), s.FitContent()), GapX: 8}
)
```

A child spanning several `MinContent` tracks widens them in proportion
to their factors, as CSS does; a track that is `Fr` without `MinContent`,
or `Fixed`, takes none of it.

## Placing children

`ColumnSpan` and `RowSpan` make a child span tracks, a negative span every
track to the last, and `ColumnStart` and `RowStart` put it in a given
column and row, counting from 1. `Rows` sets the first rows, which `Fr`
makes share the grid's height; the rows the grid adds fit their content.
Children with `Position: s.Absolute` are placed from the grid's edges, as
in any element.

## Sizing children

A child's percentages, as `Width: s.Fill` and `s.Percent(50)`, are of its
cell, the tracks it spans, not of the grid, as in CSS. A
`s.FitContent()` track sizes to such a child's content as if it had no
size set, and the child then takes its share of the track.

## Aligning

Children stretch to fill their cells unless `JustifyItems` (horizontally)
and `Align` (vertically) say otherwise, or `JustifySelf` and `AlignSelf`
for one child. Tracks that fit their content share the room left over
unless `Justify` (the columns) or `AlignContent` (the rows) place them
instead: `s.Start`, `s.Center`, `s.End`, `s.SpaceBetween`…

`s.Baseline`, as `Align` or `AlignSelf`, lines up the first lines of
text of the children in a row, as in a flex row: the row is as high as
that takes, and a child spanning several rows is placed at its start.

A child's `Margin` keeps it clear of its cell's edges, and counts in the
tracks that fit their content. Automatic margins (`s.AutoMargin`) take
the room left in the cell before it is aligned, as CSS's: on both sides
they center the child, on one they push it to the other.

```go
ui.Box().Style(ui.Style{Columns: s.Repeat(2, s.FitContent()), Align: s.Baseline, GapX: 8}).Children(func() {
	ui.Text("42").Style(ui.Style{FontSize: 40})
	ui.Text("points").Style(ui.Style{Margin: s.Pad(0, 0, 0, 4)})
})
```

## The grid's own size

A grid whose `Height` is not set is as high as its rows, which fit their
content, and `Fr` rows as their content asks. Measured in a row or a
column, a grid takes the width it is given when it has `Fr` columns, as a
child of `Width: s.Fill` does, and its columns' width when they all fit
their content or are `Fixed`.

A change in a grid lays out what it must: the grid and the child that
changed, which alone is measured again, unless the change moves the
tracks (a column fitting its content grows, and the children beside it
are measured at their new widths). The [inspector](inspector.md)'s
layout overlay shows a grid's tracks, numbered, and its gaps.

A grid makes all its children. For a grid of many items, made only as
they show, use a [grid view](grid-view.md); for labels beside controls, a
[form](form.md).
