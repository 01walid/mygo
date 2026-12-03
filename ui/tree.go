package ui

import (
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// treeEntry is an item of a tree that shows, as a row of its list: its
// depth, its place among its siblings and how many they are, and whether it
// has children.
type treeEntry[T any] struct {
	item             T
	depth, pos, size int32
	kids             bool
}

// The look of trees.
var (
	treeRowStyle   = listRowStyle.With(Style{Gap: 4, Padding: style.Pad(3, 6)})
	treeArrowStyle = Style{Width: 14, NoShrink: true, FontSize: 10, TextColor: style.Palette.TextMuted, TextAlign: style.Center}
)

// treeIndent is how far each level of a tree is indented.
const treeIndent = 16

// TreeRow is an item of a Tree, as its row function makes it.
type TreeRow struct {
	ListRow
	t treeHandle
}

type treeHandle interface {
	depth() int
	open() bool
	hasChildren() bool
	toggle()
}

// Depth returns how deep the item is, 0 for the roots.
func (r TreeRow) Depth() int { return r.t.depth() }

// Expanded reports whether the item shows its children, and a binding
// reading it follows it.
func (r TreeRow) Expanded() bool { return r.t.open() }

// HasChildren reports whether the item has children.
func (r TreeRow) HasChildren() bool { return r.t.hasChildren() }

// Toggle shows the item's children, or hides them.
func (r TreeRow) Toggle() { r.t.toggle() }

// treeRow is what a TreeRow reads.
type treeRow[T any, K comparable] struct {
	t *TreeElement[T, K]
	r *vrow[treeEntry[T], K]
}

func (h treeRow[T, K]) depth() int        { return int(h.r.item.depth) }
func (h treeRow[T, K]) hasChildren() bool { return h.r.item.kids }
func (h treeRow[T, K]) open() bool        { return h.t.expanded.Get().Has(h.r.key) }
func (h treeRow[T, K]) toggle()           { h.t.expanded.Peek().Toggle(h.r.key) }
func (h treeRow[T, K]) index() int        { return h.r.index() }
func (h treeRow[T, K]) selected() bool    { return h.r.selected() }
func (h treeRow[T, K]) element() Element  { return h.r.element() }

// TreeElement is a Tree.
type TreeElement[T any, K comparable] struct {
	*ListElement[treeEntry[T], K]
	expanded *Signal[*Set[K]]
}

// Tree returns a tree of items: roots, and the children children gives
// of an item, those of an item expanded showing under it, indented. It is
// a List of the items that show, keyed by key, so only those in view are
// made: trees of a million items are as fast as small ones. row makes the
// content of an item's row, after the arrow that expands it.
//
// While the tree has the focus, Up and Down choose the items around, Home
// and End the first and the last, Right expands the item chosen or goes
// to its first child, and Left collapses it or goes to its parent. Which
// items are expanded is a Set of their keys, the tree's own unless
// Expanded gives one.
//
//	ui.Tree(app.roots, func(n *Node) string { return n.Path }, func(n *Node) []*Node { return n.Kids },
//		func(n *Node, r ui.TreeRow) { ui.Text(n.Name) }).Select(app.chosen)
func Tree[T any, K comparable, V ListValue[T]](roots V, key func(T) K, children func(T) []T, row func(item T, r TreeRow)) *TreeElement[T, K] {
	return tree(cur(), roots, key, children, row, true)
}

// TreeBase returns a tree without a look, as Tree does: the same rows,
// keys, choice and assistive technology's tree, without the list's and
// the rows' look, the indentation and the arrow. row makes the whole
// content of an item's row, indenting it by Depth and drawing an arrow
// that calls Toggle, from Expanded and HasChildren:
//
//	ui.TreeBase(roots, key, kids, func(n *Node, r ui.TreeRow) {
//		ui.Row().Style(ui.Style{Padding: s.Pad(2, 0, 2, float32(r.Depth())*20)}).Children(func() {
//			if r.HasChildren() {
//				ui.ButtonBase().OnClick(r.Toggle).Children(func() { app.arrow(r) })
//			}
//			ui.Text(n.Name)
//		})
//	})
func TreeBase[T any, K comparable, V ListValue[T]](roots V, key func(T) K, children func(T) []T, row func(item T, r TreeRow)) *TreeElement[T, K] {
	return tree(cur(), roots, key, children, row, false)
}

func tree[T any, K comparable, V ListValue[T]](c *Context, roots V, key func(T) K, children func(T) []T, row func(item T, r TreeRow), look bool) *TreeElement[T, K] {
	e := c.e
	t := &TreeElement[T, K]{expanded: NewSignalFunc(NewSet[K](), func(a, b *Set[K]) bool { return a == b })}
	ls, rs := Style{}, Style{}
	if look {
		ls, rs = listStyle, treeRowStyle
	}
	t.ListElement = newList(c, func(en treeEntry[T]) K { return key(en.item) }, ls, rs)
	l := t.ListElement
	l.Role(RoleTree)
	l.v.role = RoleTreeItem
	l.v.placed = func(r *vrow[treeEntry[T], K]) {
		x := e.x(r.node)
		x.posInSet, x.setSize, x.level = int(r.item.pos)+1, int(r.item.size), int(r.item.depth)+1
		if r.item.kids {
			x.states |= platform.AccessExpandable
		}
		if l.label != nil {
			x.label = l.label(r.item)
		}
		e.mark(r.node, dirtyAccess)
	}
	l.v.mount = func(r *vrow[treeEntry[T], K]) {
		l.mountRow(r)
		h := treeRow[T, K]{t, r}
		if !look {
			row(r.item.item, TreeRow{ListRow{h}, h})
			return
		}
		// The indentation and the arrow, apart from the row's gap.
		Row().Style(Style{NoShrink: true}).Children(func() {
			if d := r.item.depth; d > 0 {
				Box().Style(Style{Width: style.Px(float32(d) * treeIndent)})
			}
			treeArrow(c, t, r)
		})
		row(r.item.item, TreeRow{ListRow{h}, h})
	}
	read := listReader[T](roots)
	WatchFunc(func() []treeEntry[T] {
		open := t.expanded.Get()
		var out []treeEntry[T]
		var walk func(items []T, depth int32)
		walk = func(items []T, depth int32) {
			for p, it := range items {
				kids := children(it)
				out = append(out, treeEntry[T]{item: it, depth: depth, pos: int32(p), size: int32(len(items)), kids: len(kids) > 0})
				if len(kids) > 0 && open.Has(key(it)) {
					walk(kids, depth+1)
				}
			}
		}
		walk(read(), 0)
		return out
	}, func(out, _ []treeEntry[T]) { l.setItems(out) }, nil)
	keys := e.x(l.id).onKey
	l.OnKey(func(k KeyEvent) bool { return t.keyDown(k) || keys(k) })
	return t
}

// treeArrow makes the arrow of a tree's row, which expands its item.
func treeArrow[T any, K comparable](c *Context, t *TreeElement[T, K], r *vrow[treeEntry[T], K]) Element {
	e := c.e
	h := treeRow[T, K]{t, r}
	arrow := Text(func() string {
		switch {
		case !r.item.kids:
			return ""
		case t.expanded.Get().Has(r.key):
			return "▾"
		}
		return "▸"
	}).Style(treeArrowStyle)
	if r.item.kids {
		arrow.OnClick(h.toggle)
		id := r.node
		Effect(func() {
			x := e.x(id)
			if t.expanded.Get().Has(r.key) {
				x.states |= platform.AccessExpanded
			} else {
				x.states &^= platform.AccessExpanded
			}
			e.mark(id, dirtyAccess)
		})
	}
	return arrow
}

// listReader returns a function reading a ListValue, following it when
// it changes.
func listReader[T any, V ListValue[T]](v V) func() []T {
	switch x := any(v).(type) {
	case []T:
		return func() []T { return x }
	case func() []T:
		return x
	case *Signal[[]T]:
		return x.Get
	case *Memo[[]T]:
		return x.Get
	}
	return func() []T { return nil }
}

// keyDown expands and collapses with Right and Left.
func (t *TreeElement[T, K]) keyDown(k KeyEvent) bool {
	if k.Mods != 0 || k.Key != KeyLeft && k.Key != KeyRight {
		return false
	}
	l := t.ListElement
	i, ok := l.ch.cursor()
	if !ok || l.ch.sel == nil {
		return false
	}
	en := l.items[i]
	open := t.expanded.Peek()
	k0 := l.ch.key(i)
	switch {
	case k.Key == KeyRight && en.kids && !open.PeekHas(k0):
		open.Add(k0)
	case k.Key == KeyRight && en.kids:
		l.ch.choose(i + 1)
	case k.Key == KeyLeft && en.kids && open.PeekHas(k0):
		open.Delete(k0)
	case k.Key == KeyLeft:
		for j := i - 1; j >= 0; j-- {
			if l.items[j].depth < en.depth {
				l.ch.choose(j)
				break
			}
		}
	}
	return true
}

// Expanded makes set the keys of the items expanded, which the user
// changes and the app may too.
func (t *TreeElement[T, K]) Expanded(set *Set[K]) *TreeElement[T, K] {
	t.expanded.Set(set)
	return t
}

// Select lets the user choose an item, as a List's Select does.
func (t *TreeElement[T, K]) Select(sel *Signal[K]) *TreeElement[T, K] {
	t.ListElement.Select(sel)
	return t
}

// SelectMany lets the user choose several items, as a List's SelectMany
// does.
func (t *TreeElement[T, K]) SelectMany(set *Set[K]) *TreeElement[T, K] {
	t.ListElement.SelectMany(set)
	return t
}

// OnActivate runs fn with an item double clicked, or chosen when Enter
// is pressed.
func (t *TreeElement[T, K]) OnActivate(fn func(item T)) *TreeElement[T, K] {
	t.ListElement.OnActivate(func(en treeEntry[T]) { fn(en.item) })
	return t
}

// RowLabel names the items, as a List's RowLabel does.
func (t *TreeElement[T, K]) RowLabel(fn func(T) string) *TreeElement[T, K] {
	t.ListElement.RowLabel(func(en treeEntry[T]) string { return fn(en.item) })
	return t
}

// RowHeight gives every row the height h, which spares measuring them.
func (t *TreeElement[T, K]) RowHeight(h float32) *TreeElement[T, K] {
	t.ListElement.RowHeight(h)
	return t
}

// Style sets the element's style, as Element.Style does.
func (t *TreeElement[T, K]) Style[V StyleValue](v V) *TreeElement[T, K] {
	t.ListElement.Style(v)
	return t
}

// Label names the element for assistive technology, as Element.Label
// does.
func (t *TreeElement[T, K]) Label[V StringValue](v V) *TreeElement[T, K] {
	t.ListElement.Label(v)
	return t
}
