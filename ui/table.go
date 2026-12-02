package ui

import (
	"github.com/egoist/mygo/internal/platform"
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
	// sort is the order Sort gave, which the headers follow.
	sort *Signal[*Signal[SortOrder]]
	// widths are the columns' widths, 0 for those sharing the room left.
	widths []*Signal[float32]
	// heads are the nodes of the columns' headers.
	heads []nodeID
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
//	ui.Table(c, files, func(f File) int { return f.ID }, cols, func(c *ui.Context, f File, col int) {
//		switch col {
//		case 0:
//			ui.Text(c, f.Name)
//		case 1:
//			ui.Text(c, f.Size())
//		}
//	}).Sort(app.sort).Select(app.chosen)
func Table[T any, K comparable, V ListValue[T]](c *Context, items V, key func(T) K, columns []TableColumn, cell func(c *Context, item T, col int)) *TableElement[T, K] {
	e := c.e
	t := &TableElement[T, K]{sort: NewSignalFunc[*Signal[SortOrder]](nil, func(a, b *Signal[SortOrder]) bool { return a == b })}
	t.Element = Column(c).baseStyle(tableStyle).Role(RoleTable)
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
		Row(c).baseStyle(tableHeaderStyle).Role(RoleRow).Children(func() {
			for j := range columns {
				t.header(c, columns, j, widths[j], styles[j])
			}
		})
		t.Rows = newList(c, key, tableBodyStyle, tableRowStyle)
		t.Rows.Role(RoleGroup)
		t.Rows.v.fixed = 28
		t.Rows.v.role = RoleRow
		t.Rows.v.mount = func(c *Context, r *vrow[T, K]) {
			t.Rows.mountRow(r)
			for j := range columns {
				el := c.add(kindBox).baseStyle(cellStyles[j]).Style(styles[j]).Role(RoleCell)
				el.Children(func() { cell(c, r.item, j) })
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
	t.heads = append(t.heads, h.id)
	h.Children(func() {
		Text(c, col.Title)
		if col.Sortable {
			Text(c, func() string {
				order := t.sort.Get()
				if order == nil {
					return ""
				}
				switch s := order.Get(); {
				case s.Column != id:
					return ""
				case s.Descending:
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
						t.widths[k].Set(e.n(t.heads[k]).w)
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
		order := t.sort.Peek()
		if order == nil {
			return
		}
		s := order.Peek()
		if s.Column == id {
			s.Descending = !s.Descending
		} else {
			s = SortOrder{Column: id}
		}
		order.Set(s)
	})
	Effect(func() {
		order := t.sort.Get()
		if order == nil {
			return
		}
		s := order.Get()
		x := e.x(h.id)
		x.states &^= platform.AccessSortAscending | platform.AccessSortDescending
		switch {
		case s.Column != id:
		case s.Descending:
			x.states |= platform.AccessSortDescending
		default:
			x.states |= platform.AccessSortAscending
		}
		e.mark(h.id, dirtyAccess)
	})
}

// Sort sets the order the rows are sorted in, which a click on a Sortable
// column's header changes: sort the items as it says.
func (t *TableElement[T, K]) Sort(order *Signal[SortOrder]) *TableElement[T, K] {
	t.sort.Set(order)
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
