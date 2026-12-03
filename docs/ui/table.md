# Table

<!-- preview table 310 -->

`ui.Table` puts a [list](list.md)'s virtualized rows in columns under a header
of `ui.TableColumn`s. Only the rows in view are made, and each column can be
resized by dragging the right edge of its header or sorted by clicking it.

```go
cols := []ui.TableColumn{
	{Title: "Name", Sortable: true, MinWidth: 140},
	{Title: "Kind", Width: 140, Sortable: true},
	{Title: "Size", Width: 90, Align: s.End, Sortable: true},
}

order := ui.NewSignal(ui.SortOrder{Column: "Name"})
chosen := ui.NewSignal(0)
sorted := ui.NewMemoFunc(func() []File {
	return sortFiles(files.Get(), order.Get())
}, nil)

ui.Table(sorted, func(f File) int { return f.ID }, cols, func(f File, col int) {
	switch col {
	case 0:
		ui.Text(f.Name).Style(ui.Style{NoWrap: true})
	case 1:
		ui.Text(f.Kind).Style(ui.Style{NoWrap: true})
	case 2:
		ui.Text(f.Size)
	}
}).Sort(order).Select(chosen).RowLabel(func(f File) string { return f.Name }).
	OnActivate(openFile).Label("Files")
```

`items` is a slice, or a signal, memo, or function returning one. `key` returns
a unique comparable key for each item, and `cell(item, col)` builds the content
of column `col` for that row.

## Columns

Each `ui.TableColumn` sets:

- `Title` — the header text;
- `ID` — the identifier written to `ui.SortOrder.Column` (`Title` when empty);
- `Width` — fixed width in DIPs, or `0` to share the remaining width with
  other zero-width columns;
- `MinWidth` — minimum width in DIPs when resizing or flexing (resized columns
  stay at least `16` DIPs wide);
- `Align` — cell and header alignment: `s.Start` (default), `s.Center`, or
  `s.End`;
- `Sortable` — allows clicking the header to sort by this column.

Dragging the right edge of a header resizes that column. Flexible columns to
its left lock to their current widths so the edge follows the pointer.

## Sorting

Pass a `*ui.Signal[ui.SortOrder]` to `Sort(order)`. Clicking a `Sortable`
column header sets `order` to that column's `ID` ascending (`Descending:
false`); clicking it again flips `Descending`. The header shows `▲` or `▼` and
reports the sort state to assistive technology.

The table renders items in the order given: derive the sorted slice in a
`ui.NewMemoFunc` that reads `order`, as shown above. Because rows are keyed,
selection follows items as their order changes.

To sort by several columns, pass a `*ui.Signal[[]ui.SortOrder]` to
`SortBy(by)`, the first column first. A click sorts by a column alone, or
reverses it; a Cmd-click (Finder's way) or a Shift-click (web grids') adds
the column after the others, ascending, then reverses it, then takes it
out. The headers number their arrows when several columns sort. With
`Sort` set too, it holds the first of them.

```go
by := ui.NewSignalFunc([]ui.SortOrder{{Column: "Kind"}, {Column: "Name"}}, nil)
sorted := ui.NewMemoFunc(func() []File {
	out := slices.Clone(files.Get())
	slices.SortStableFunc(out, func(a, b File) int {
		for _, o := range by.Get() {
			if d := compareBy(a, b, o.Column); d != 0 {
				if o.Descending {
					return -d
				}
				return d
			}
		}
		return 0
	})
	return out
}, nil)

ui.Table(sorted, File.Key, cols, fileCell).SortBy(by)
```

For a table of your own, `Element.Sort(dir)` tells assistive technology
how a column header's column sorts the rows: `ui.SortAscending`,
`ui.SortDescending`, `ui.SortOther` or `ui.SortNone`.

## Menus

`HeaderMenu(fill)` gives the headers a context menu, which `fill(m, col)`
fills as it opens; `CellMenu(fill)` gives the cells one, filled by
`fill(m, item, col)`. A right-click on a row that is not chosen chooses it,
alone, in a table choosing several rows (`SelectMany`), for the menu to act
on the rows chosen, as Finder does; `MenuKeepsSelection()` leaves the rows
chosen as they are. Choosing one row (`Select`), a right-click chooses
nothing.

```go
ui.Table(files, File.Key, cols, fileCell).SelectMany(chosen).
	HeaderMenu(func(m *ui.Menu, col int) {
		m.Item("Hide " + cols[col].Title).OnClick(func() { hide(col) })
	}).
	CellMenu(func(m *ui.Menu, f File, col int) {
		m.Item("Move to Trash").OnClick(func() { trash(chosen.PeekKeys()) })
	})
```

## Rows, selection, and scrolling

Rows are `28` DIPs high by default. `RowHeight(h)` sets another fixed height,
or `0` to measure each row to its tallest cell.

- `Select(sel)` chooses one row by key (`*ui.Signal[K]`).
- `SelectMany(set)` chooses several rows by key (`*ui.Set[K]`).
- `OnActivate(fn)` runs `fn(item)` on a double click or Enter.
- `RowLabel(fn)` names rows for type-ahead selection and assistive technology.
- `table.Rows` is the underlying `*ui.ListElement[T, K]`, for `ScrollTo`,
  `ScrollBy`, and `Visible`.

## Not yet in MyGo 1.0

The following table features from pre-1.0 are not yet in MyGo 1.0: cell block
selection (`CellSelect`, `CellsStyle`, `RowHeader`), dragging headers to
reorder columns, persisting and restoring column layout (`Columns`), horizontal
scrolling, `Fixed`, `Frozen`, and `VirtualColumns`, `HeaderCell`, `RoundRows`, sticky
section headers, inline renaming (`EditableText`), and outlines in columns
(`OutlineTable`).

## Accessibility

Assistive technology sees a table (`RoleTable`) named by `Label`, with column
headers (`RoleColumnHeader`) reporting ascending or descending sort state,
rows (`RoleRow`) named by `RowLabel` or their text with position and count,
and cells (`RoleCell`).
