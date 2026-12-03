package ui

import (
	"slices"
	"strconv"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/style"
)

// TableColumn describes a column of a Table.
type TableColumn struct {
	// Title heads the column. ID tells it apart for the sort
	// (SortOrder.Column): the Title when empty.
	Title, ID string
	// Width is the column's width in DIPs, or 0 to share the room the
	// others leave with the other columns of no width. The user resizes a
	// column by dragging the right edge of its header, down to MinWidth.
	Width, MinWidth float32
	// Align places the content of its cells: Start (the default), Center
	// or End.
	Align style.Align
	// Sortable lets a click on the column's header sort the rows by it
	// (Table's Sort).
	Sortable bool
}

func (col *TableColumn) id() string {
	if col.ID != "" {
		return col.ID
	}
	return col.Title
}

// SortOrder is how a table's rows are sorted: by the column whose ID is
// Column, in ascending order unless Descending.
type SortOrder struct {
	Column     string
	Descending bool
}

// The look of tables.
var (
	tableStyle       = Style{Grow: 1, Overflow: style.Clip, BorderWidth: 1, BorderColor: style.Palette.Border, Radius: 6}
	tableHeaderStyle = Style{Direction: style.Horizontal, Align: style.Stretch, Height: 28, NoShrink: true,
		Background: style.Palette.Surface, FontWeight: style.Medium}
	tableBodyStyle = Style{Overflow: style.Scroll, Grow: 1}
	tableRowStyle  = Style{Direction: style.Horizontal, Align: style.Stretch}
	tableCellStyle = Style{Justify: style.Center, Padding: style.Pad(0, 8), Overflow: style.Clip, NoWrap: true}
	tableHeadStyle = tableCellStyle.With(Style{Direction: style.Horizontal, Align: style.Center, Gap: 4, Justify: style.Start,
		Hover: &Style{Background: style.Palette.SurfaceHover}})
	tableEdgeStyle = Style{Position: style.Absolute, Top: style.Px(0), Bottom: style.Px(0), Right: style.Px(0), Width: 6, Cursor: style.CursorResizeColumn}
)

// TableElement is a Table.
type TableElement[T any, K comparable] struct {
	Element
	// Rows is the list of the table's rows, to scroll it or ask what shows.
	Rows *ListElement[T, K]
	// sort is the order Sort gave, and by SortBy's, which the headers
	// follow.
	sort *Signal[*Signal[SortOrder]]
	by   *Signal[*Signal[[]SortOrder]]
	// widths are the columns' widths, 0 for those sharing the room left.
	widths []*Signal[float32]
	// heads are the columns' headers.
	heads []Element
	// cellMenu fills the context menu of a cell (CellMenu).
	cellMenu func(m *Menu, item T, col int)
}

// Table returns a table of items under a header of columns, a row for
// each item keyed by key, made only while it shows, as a List's rows are:
// cell makes the content of an item's column, usually a Text. Rows are 28
// DIPs high unless RowHeight says otherwise.
//
// The user resizes a column by dragging the edge of its header. With Sort,
// a click on the header of a Sortable column sorts by it, ascending, and
// another click reverses it, which the header shows: sort the items as the
// order says. Select, SelectMany and OnActivate choose rows as a List's.
//
//	cols := []ui.TableColumn{{Title: "Name", Sortable: true}, {Title: "Size", Width: 90, Align: s.End}}
//	ui.Table(files, func(f File) int { return f.ID }, cols, func(f File, col int) {
//		switch col {
//		case 0:
//			ui.Text(f.Name)
//		case 1:
//			ui.Text(f.Size())
//		}
//	}).Sort(app.sort).Select(app.chosen)
func Table[T any, K comparable, V ListValue[T]](items V, key func(T) K, columns []TableColumn, cell func(item T, col int)) *TableElement[T, K] {
	c := cur()
	e := c.e
	t := &TableElement[T, K]{
		sort: NewSignalFunc[*Signal[SortOrder]](nil, func(a, b *Signal[SortOrder]) bool { return a == b }),
		by:   NewSignalFunc[*Signal[[]SortOrder]](nil, func(a, b *Signal[[]SortOrder]) bool { return a == b }),
	}
	t.Element = Column().baseStyle(tableStyle).Role(RoleTable)
	x := e.x(t.id)
	x.setSize = len(columns)
	// The columns' widths, which the user changes, and the styles of
	// their cells, shared by the header's and the rows'.
	widths := make([]*Signal[float32], len(columns))
	t.widths = widths
	styles := make([]*Memo[Style], len(columns))
	for j := range columns {
		col := &columns[j]
		w := NewSignal(col.Width)
		widths[j] = w
		styles[j] = NewMemo(func() Style {
			var s Style
			if v := w.Get(); v > 0 {
				s.Width, s.NoShrink = style.Px(max(v, col.MinWidth)), true
			} else {
				s.Width, s.Grow, s.MinWidth = style.Px(0), 1, style.Length(col.MinWidth)
			}
			return s
		})
	}
	// The cells' own styles, placing their content as their column says.
	cellStyles := make([]Style, len(columns))
	for j, col := range columns {
		cellStyles[j] = tableCellStyle.With(Style{Align: col.Align})
	}
	t.Children(func() {
		Row().baseStyle(tableHeaderStyle).Role(RoleRow).Children(func() {
			for j := range columns {
				t.header(c, columns, j, widths[j], styles[j])
			}
		})
		t.Rows = newList(c, key, tableBodyStyle, tableRowStyle)
		t.Rows.Role(RoleGroup)
		t.Rows.v.fixed = 28
		t.Rows.v.role = RoleRow
		t.Rows.v.mount = func(r *vrow[T, K]) {
			t.Rows.mountRow(r)
			for j := range columns {
				el := c.add(kindBox).baseStyle(cellStyles[j]).Style(styles[j]).Role(RoleCell)
				if t.cellMenu != nil {
					item := r.item
					el.ContextMenu(func(m *Menu) { t.cellMenu(m, item, j) })
				}
				el.Children(func() { cell(r.item, j) })
			}
		}
		bindItems(items, t.Rows.setItems)
	})
	return t
}

// header makes the header of column j.
func (t *TableElement[T, K]) header(c *Context, columns []TableColumn, j int, width *Signal[float32], st *Memo[Style]) {
	e := c.e
	col := &columns[j]
	id := col.id()
	var justify style.Align
	switch col.Align {
	case style.Center:
		justify = style.Center
	case style.End:
		justify = style.End
	}
	h := c.add(kindBox).baseStyle(tableHeadStyle.With(Style{Justify: justify})).Style(st).Role(RoleColumnHeader).Label(col.Title)
	t.heads = append(t.heads, h)
	h.Children(func() {
		Text(col.Title)
		if col.Sortable {
			// The arrow, after the column's place among those sorting the
			// rows when there are several.
			Text(func() string {
				place, n, desc := t.sortPlace(id)
				switch {
				case place < 0:
					return ""
				case n > 1 && desc:
					return strconv.Itoa(place+1) + " ▼"
				case n > 1:
					return strconv.Itoa(place+1) + " ▲"
				case desc:
					return "▼"
				}
				return "▲"
			}).Style(Style{FontSize: 9, TextColor: style.Palette.TextMuted})
		}
		// The edge, which resizes the column.
		var from, at float32
		edge := c.add(kindBox).baseStyle(tableEdgeStyle)
		edge.OnPointer(func(ev PointerEvent) {
			switch ev.Kind {
			case PointerPress:
				from, at = e.n(h.id).w, ev.Window.X
				// The columns before it sharing the room left keep the
				// widths they have, for the edge to follow the pointer.
				for k := range j {
					if t.widths[k].Peek() <= 0 {
						t.widths[k].Set(e.n(t.heads[k].id).w)
					}
				}
			case PointerMove:
				width.Set(max(from+ev.Window.X-at, col.MinWidth, 16))
			}
		})
	})
	if !col.Sortable {
		return
	}
	h.OnClick(func() {
		if by := t.by.Peek(); by != nil {
			// Cmd-click as Finder, Shift-click as web grids, adds the
			// column to those sorting the rows.
			next := sortClicked(by.Peek(), id, e.mods&(Cmd|Shift) != 0)
			reactive.Batch(func() {
				by.Set(next)
				if order := t.sort.Peek(); order != nil {
					var first SortOrder
					if len(next) > 0 {
						first = next[0]
					}
					order.Set(first)
				}
			})
			return
		}
		if order := t.sort.Peek(); order != nil {
			order.Set(sortClicked([]SortOrder{order.Peek()}, id, false)[0])
		}
	})
	Effect(func() {
		dir := SortNone
		if place, _, desc := t.sortPlace(id); place >= 0 {
			dir = SortAscending
			if desc {
				dir = SortDescending
			}
		}
		h.Sort(dir)
	})
}

// sortPlace returns the place of the column whose ID is id among those the
// rows are sorted by, from 0, or -1, how many there are, and whether it
// sorts them descending, following them.
func (t *TableElement[T, K]) sortPlace(id string) (place, n int, desc bool) {
	if by := t.by.Get(); by != nil {
		orders := by.Get()
		for i, o := range orders {
			if o.Column == id {
				return i, len(orders), o.Descending
			}
		}
		return -1, len(orders), false
	}
	if order := t.sort.Get(); order != nil {
		if o := order.Get(); o.Column == id {
			return 0, 1, o.Descending
		}
	}
	return -1, 0, false
}

// sortClicked returns, as a new slice, the columns sorted by after a click
// on the header of the column whose ID is id, a Cmd- or Shift-click when
// add: a click sorts by it alone, ascending, or reverses it when it alone
// or first sorted; add puts it after those sorting, ascending, reverses
// it, then takes it out.
func sortClicked(by []SortOrder, id string, add bool) []SortOrder {
	i := slices.IndexFunc(by, func(o SortOrder) bool { return o.Column == id })
	if !add {
		if i == 0 {
			return []SortOrder{{Column: id, Descending: !by[0].Descending}}
		}
		return []SortOrder{{Column: id}}
	}
	by = slices.Clone(by)
	switch {
	case i < 0:
		return append(by, SortOrder{Column: id})
	case !by[i].Descending:
		by[i].Descending = true
		return by
	default:
		return slices.Delete(by, i, i+1)
	}
}

// SortDirection is the order a table's rows are sorted in by a column
// (Element.Sort), as ARIA's aria-sort says.
type SortDirection uint8

const (
	// SortNone is not sorted by the column.
	SortNone SortDirection = iota
	// SortAscending and SortDescending sort the rows up or down the
	// column's values.
	SortAscending
	SortDescending
	// SortOther sorts them in an order of another kind.
	SortOther
)

// Sort tells assistive technology the order a table's rows are sorted in
// by the column whose header the element is (RoleColumnHeader), as ARIA's
// aria-sort: for a table of your own, whose headers show it. Table's
// headers tell it from Sort and SortBy.
func (el Element) Sort(dir SortDirection) Element {
	id := el.node()
	if id == 0 {
		return el
	}
	e := el.c.e
	x := e.x(id)
	const all = platform.AccessSortAscending | platform.AccessSortDescending | platform.AccessSortOther
	was := x.states
	x.states &^= all
	switch dir {
	case SortAscending:
		x.states |= platform.AccessSortAscending
	case SortDescending:
		x.states |= platform.AccessSortDescending
	case SortOther:
		x.states |= platform.AccessSortOther
	}
	if x.states != was {
		e.mark(id, dirtyAccess)
	}
	return el
}

// HeaderMenu gives the columns' headers a context menu, which fill fills
// for column col as it opens: to hide columns, or fit them to their
// content.
func (t *TableElement[T, K]) HeaderMenu(fill func(m *Menu, col int)) *TableElement[T, K] {
	for j, h := range t.heads {
		h.ContextMenu(func(m *Menu) { fill(m, j) })
	}
	return t
}

// CellMenu gives the cells a context menu, which fill fills for the item
// of the cell's row and its column as it opens. A right-click on a row
// not chosen chooses it first, in a table choosing several rows, unless
// MenuKeepsSelection. Give it before the rows show, in the chain that
// makes the table.
func (t *TableElement[T, K]) CellMenu(fill func(m *Menu, item T, col int)) *TableElement[T, K] {
	t.cellMenu = fill
	return t
}

// Sort sets the order the rows are sorted in, which a click on a Sortable
// column's header changes: sort the items as it says.
func (t *TableElement[T, K]) Sort(order *Signal[SortOrder]) *TableElement[T, K] {
	t.sort.Set(order)
	return t
}

// SortBy sets the columns the rows are sorted by, the first first, which
// clicks on Sortable columns' headers change: a click sorts by the column
// alone, or reverses it; a Cmd-click (Finder's way) or a Shift-click (web
// grids') adds it after the others, reverses it, then takes it out. The
// headers show the order, numbered when there are several. Sort the
// items as it says. With Sort too, Sort holds the first.
func (t *TableElement[T, K]) SortBy(by *Signal[[]SortOrder]) *TableElement[T, K] {
	t.by.Set(by)
	return t
}

// Select lets the user choose a row, as a List's Select does.
func (t *TableElement[T, K]) Select(sel *Signal[K]) *TableElement[T, K] {
	t.Rows.Select(sel)
	return t
}

// SelectMany lets the user choose several rows, as a List's SelectMany
// does.
func (t *TableElement[T, K]) SelectMany(set *Set[K]) *TableElement[T, K] {
	t.Rows.SelectMany(set)
	return t
}

// DragSelect lets a drag over the rows choose them, as a List's
// DragSelect does.
func (t *TableElement[T, K]) DragSelect() *TableElement[T, K] {
	t.Rows.DragSelect()
	return t
}

// MenuKeepsSelection leaves the rows chosen as they are for a
// right-click, as a List's MenuKeepsSelection does.
func (t *TableElement[T, K]) MenuKeepsSelection() *TableElement[T, K] {
	t.Rows.MenuKeepsSelection()
	return t
}

// OnActivate runs fn with the item of a row double clicked, or chosen
// when Enter is pressed.
func (t *TableElement[T, K]) OnActivate(fn func(item T)) *TableElement[T, K] {
	t.Rows.OnActivate(fn)
	return t
}

// RowHeight gives every row the height h, 28 by default; 0 measures them.
func (t *TableElement[T, K]) RowHeight(h float32) *TableElement[T, K] {
	t.Rows.RowHeight(h)
	return t
}

// RowLabel names the items, as a List's RowLabel does.
func (t *TableElement[T, K]) RowLabel(fn func(T) string) *TableElement[T, K] {
	t.Rows.RowLabel(fn)
	return t
}

// Style sets the element's style, as Element.Style does.
func (t *TableElement[T, K]) Style[V StyleValue](v V) *TableElement[T, K] {
	t.Element.Style(v)
	return t
}

// Label names the element for assistive technology, as Element.Label
// does.
func (t *TableElement[T, K]) Label[V StringValue](v V) *TableElement[T, K] {
	t.Element.Label(v)
	return t
}
