# List

<!-- preview list 290 -->

`ui.List` shows rows of a collection of any length: it makes only the rows in
view, and a couple beyond each edge, so a list of millions of rows costs as
much as one of a hundred.

```go
chosen := ui.NewSignal(0)

ui.List(files, func(f File) int { return f.ID }, func(f File, r ui.ListRow) {
	ui.Text(f.Name).Style(ui.Style{NoWrap: true, Grow: 1})
	ui.Text(f.Size).Style(ui.Style{FontSize: 12, TextColor: s.Palette.TextMuted})
}).Select(chosen).RowLabel(func(f File) string { return f.Name }).
	OnActivate(openFile).Label("Files")
```

`items` is a slice, or a `*ui.Signal[[]T]`, `*ui.Memo[[]T]`, or `func() []T`
that the list follows. `key` returns a unique comparable key for each item,
and `row` makes the content of a row once while it shows. When the items
change, rows for keys that stay are kept; a row whose item changed under its
key is made anew (as [`ui.For`](views.md#structure-that-changes) does). Keep
fields of an item that change independently in signals of their own.

Each row receives a `ui.ListRow` with:

- `r.Index()` — the item's current index (a binding reading it follows it as
  items come and go above it);
- `r.Selected()` — whether the row is chosen (a binding reading it follows
  only that row);
- `r.Element()` — the row's element, to attach handlers such as `ContextMenu`
  or a `Label`.

## Sizing and layout

A list grows to fill the room its parent leaves (`Grow: 1` by default) and
scrolls vertically. Give it a parent that bounds its height (or set `Height`
in `Style`), not a `ScrollView`, where it would expand to all its rows up to
4,096.

- `RowHeight(h)` gives every row a fixed height `h` in DIPs, skipping
  measurement — the cheapest option for lists of millions of rows.
- `EstimatedRowHeight(h)` hints the height of unmeasured variable-height rows
  until some are measured.
- `Overscan(n)` sets how many rows to keep built beyond each edge of the view
  (`2` by default).
- `RowStyle(st)` merges a `ui.Style` over the list's default row style. Set it
  before the list shows; chosen rows merge the selection style over it.

To show an empty state when there are no items, switch with `ui.Show`:

```go
ui.Show(func() bool { return len(results.Get()) == 0 }, func() {
	ui.Text("No results").Style(ui.Style{TextColor: s.Palette.TextMuted, Padding: s.Pad(12)})
}, func() {
	ui.List(results, func(r Result) int { return r.ID }, func(r Result, _ ui.ListRow) {
		ui.Text(r.Title)
	})
})
```

## Selection and keyboard

A list is one stop of Tab.

- `Select(sel)` lets a click, or Up, Down, Home, and End (plus Page Up and
  Page Down off macOS, where they scroll) while focused, choose a row. `sel`
  is a `*ui.Signal[K]` holding the chosen key; setting a key that no item has
  chooses none.
- `SelectMany(set)` lets the user choose several rows, stored by key in a
  `*ui.Set[K]` (made with `ui.NewSet`). A click chooses one, Cmd-click
  (Ctrl-click on Linux and Windows) toggles a row, Shift-click or Shift with
  the arrows extends the selection, and Cmd+A chooses all. On Linux and
  Windows, Ctrl with the arrows moves without choosing and Ctrl+Space toggles
  the row there. With `Select` set too, `sel` holds the anchor/lead key.
- `OnActivate(fn)` runs `fn(item)` on a double click or when Enter is pressed
  on the chosen row.
- `RowLabel(fn)` names items for assistive technology and enables type-ahead
  selection while the list has the focus.
- `DragSelect()` lets a drag over the rows choose them, with `SelectMany`:
  those from the row pressed to the one under the pointer, besides the rows
  chosen when Cmd (Ctrl on Linux and Windows) was held as it began. Held
  near the list's top or bottom, or past them, the drag scrolls the list.
  `list.DragSelecting()` reports whether one goes on, to put off work that
  follows the choice until it ends.
- A right-click opening a row's context menu (`r.Element().ContextMenu`)
  chooses the row, alone, when several may be chosen and it is not among
  them, for the menu to act on the rows chosen; `MenuKeepsSelection()`
  leaves them as they are. Choosing one row (`Select` alone), a right-click
  chooses nothing.

Files chosen by ID and deleted:

```go
files := ui.NewSignalFunc(initialFiles, nil)
chosen := ui.NewSet[int]()

ui.List(files, func(f File) int { return f.ID }, func(f File, _ ui.ListRow) {
	ui.Text(f.Name).Style(ui.Style{NoWrap: true})
}).SelectMany(chosen).RowLabel(func(f File) string { return f.Name }).Label("Files")

ui.Button(func() string { return fmt.Sprintf("Delete %d", chosen.Len()) }).
	Disabled(func() bool { return chosen.Len() == 0 }).
	OnClick(func() {
		files.Set(slices.DeleteFunc(slices.Clone(files.Peek()), func(f File) bool {
			return chosen.PeekHas(f.ID)
		}))
		chosen.Clear()
	})
```

Chosen rows show in `s.Palette.Accent` with `s.Palette.AccentText` while the
list has the keyboard focus, and in `s.Palette.SurfacePressed` otherwise.

## Scrolling

`ui.List` returns `*ui.ListElement[T, K]`. Keep it in a variable to scroll or
inspect what is in view:

- `list.ScrollTo(i, align)` scrolls to show row `i` at `s.Start` (top),
  `s.Center` (middle), `s.End` (bottom), or `0` (as little as shows it whole).
- `list.Reveal(i, y, h)` scrolls as little as shows the band `[y, y+h]` inside
  row `i` (such as a caret in a tall row).
- `list.ScrollBy(dy)` scrolls by `dy` DIPs (positive down) and reports whether
  the list moved.
- `list.Visible()` returns `(first, last)`, the half-open range `[first, last)`
  of rows shown in the last frame.

## Following the end

`FollowEnd()` starts the list at its end and keeps the end in view as rows
come or grow while it shows it, as a chat or a log does. Scrolling away
from the end stops following it, and scrolling back to it follows again.
`FollowAnimation(a)` glides to the end as rows come instead of jumping
there, as `a` says (`ui.Smooth`, a spring or a curve): a glide on its way
goes on from where it is as more comes, the user scrolling stops it, and
rows loading above (older messages) neither move the rows in view nor
start one. Where the desktop asks for less motion the end shows at once.

- `list.AtEnd()` reports whether the list showed its end in its last
  frame; a binding reading it follows it.
- `list.ScrollToEnd()` scrolls to the end, which a list with `FollowEnd`
  follows again.

```go
var list *ui.ListElement[Message, int]
list = ui.List(messages, func(m Message) int { return m.ID }, messageRow).
	FollowEnd().FollowAnimation(ui.Smooth)

ui.Button("Jump to latest").Disabled(list.AtEnd).OnClick(list.ScrollToEnd)
```

## Section headers

`Header(fn)` says which items head sections: the header of the section at
the top of the list stays there while the rows of its section scroll under
it, until the next header pushes it away, as the days of a chat or the
letters of contacts. Give header rows a background, as they paint over
the rows under them. Headers are not chosen: clicks pass them, and the
keys move over them.

```go
ui.List(items, Item.Key, itemRow).
	Header(func(it Item) bool { return it.IsDay })
```

## Moving rows

`MoveAnimation(a)` makes the rows in view glide to their places as the items
change, rather than jump there: a row whose place changed, as rows came, went
or moved above it, shows where it showed and goes on from there. Scrolling is
not animated.

`Reorder(move)` lets the user drag rows to another place: the rows chosen
when the row dragged is one of them, else that row. A line shows where they
would go, a badge counts several, and the list scrolls while the pointer is
near its top or bottom. `move` gets the rows' indexes, in order, and the index
of the row they go before (the number of items for the end); `ui.MoveItems`
moves the items so. With `SelectMany`, a press on a row chosen among several
chooses it alone as it is released, so that dragging them keeps them:

```go
ui.List(tasks, Task.Key, taskRow).
	SelectMany(chosen).
	MoveAnimation(ui.Snappy).
	Reorder(func(rows []int, to int) {
		tasks.Set(ui.MoveItems(tasks.Peek(), rows, to))
	})
```

## Not yet in MyGo 1.0

The following list features from pre-1.0 are not yet in MyGo 1.0: horizontal
row scrolling (`RowWidth`, `ScrollWith`), dragging rows out (`DragRows`,
`DragLabel`), scroll-end callbacks (`EndReached`, `NearEnd`), and custom
selection colors (`SelectionColor`).

## Accessibility

Assistive technology sees a list (`RoleList`), named by `Label`, of list items
(`RoleListItem`) named by `RowLabel` or their text, each reporting its
position and the total count (`posInSet`, `setSize`) even though only the
visible rows are built. With `SelectMany`, the list reports multiselectable
state.

For rows in columns, see [Table](table.md); for a tree, [Tree](tree.md).
