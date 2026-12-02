package ui

import (
	"reflect"

	"github.com/egoist/mygo/internal/reactive"
)

// group makes a group node: what Show, For and Dynamic make goes in it,
// laid out in its place in its parent.
func (c *Context) group() nodeID { return c.add(kindGroup).id }

// clearGroup removes what a group holds: at once, or, for what has an
// Exit, once it went there.
func (e *engine) clearGroup(id nodeID) {
	for k := e.n(id).first; k != 0; {
		next := e.n(k).next
		if e.n(k).flags&flagExiting == 0 {
			e.depart(k)
		}
		k = next
	}
}

// depart takes id out of the view: at once, or, where it has an Exit,
// once it went there.
func (e *engine) depart(id nodeID) {
	if e.motion != nil {
		e.motion.leave(e, id)
	} else {
		e.remove(id)
	}
}

// nextLive returns the sibling after id that is not leaving.
func (e *engine) nextLive(id nodeID) nodeID {
	c := e.n(id).next
	for c != 0 && e.n(c).flags&flagExiting != 0 {
		c = e.n(c).next
	}
	return c
}

// boolReader returns a function reading a BoolValue, and whether it
// changes at all.
func boolReader[V BoolValue](v V) (func() bool, bool) {
	switch x := any(v).(type) {
	case bool:
		return func() bool { return x }, false
	case func() bool:
		m := reactive.NewMemo(x)
		return m.Get, true
	case *Signal[bool]:
		return x.Get, true
	case *Memo[bool]:
		return x.Get, true
	}
	b := anyBool(v)
	return func() bool { return b }, false
}

// Show makes the elements then makes while cond is true, and those of
// otherwise, if given, while it is false. When cond changes, what the
// other branch made goes, and the branch's elements are made anew.
func Show[V BoolValue](c *Context, cond V, then func(), otherwise ...func()) {
	id := c.group()
	e := c.e
	read, changes := boolReader(cond)
	build := func(on bool) {
		fn := then
		if !on {
			fn = nil
			if len(otherwise) > 0 {
				fn = otherwise[0]
			}
		}
		if fn != nil {
			c.in(id, 0, fn)
		}
	}
	if !changes {
		build(read())
		return
	}
	first := true
	reactive.NewEffect(func() {
		on := read()
		reactive.Untrack(func() struct{} {
			if !first {
				e.clearGroup(id)
			}
			first = false
			build(on)
			return struct{}{}
		})
	})
}

// Dynamic makes elements with fn, and makes them anew whenever what fn
// read as it made them changes: for a part of a view easier written with
// plain if and for over signals than with Show and For.
func Dynamic(c *Context, fn func()) {
	id := c.group()
	e := c.e
	first := true
	reactive.NewEffect(func() {
		if !first {
			reactive.Untrack(func() struct{} { e.clearGroup(id); return struct{}{} })
		}
		first = false
		c.in(id, 0, fn)
	})
}

// ListValue is what For takes: a slice, or a function, signal or memo
// giving one.
type ListValue[T any] interface {
	[]T | func() []T | *Signal[[]T] | *Memo[[]T]
}

// forRow is a row of a For: its group, its owner and the item it shows.
type forRow[T any] struct {
	group nodeID
	owner *reactive.Owner
	item  T
}

// For makes a row of elements for each item, with row, keyed by key: when
// the items change, the rows of the keys that stay are kept, moved where
// their items went, those of keys that went go, and rows are made for the
// new ones. A row whose item changed under the same key is made anew; keep
// what changes of an item in signals of its own to change only what shows
// it.
func For[T any, K comparable, V ListValue[T]](c *Context, items V, key func(T) K, row func(c *Context, item T)) {
	id := c.group()
	e := c.e
	rows := map[K]*forRow[T]{}
	comparable := reflect.TypeFor[T]().Comparable()
	same := func(a, b T) bool { return comparable && any(a) == any(b) }
	reactive.OnCleanup(func() {
		for _, r := range rows {
			r.owner.Dispose()
		}
	})
	seen := map[K]bool{}
	update := func(list []T) {
		clear(seen)
		// Made or kept, in order.
		order := make([]*forRow[T], 0, len(list))
		for _, item := range list {
			k := key(item)
			if seen[k] {
				continue // the first of a key wins
			}
			seen[k] = true
			r := rows[k]
			if r != nil && !same(r.item, item) {
				r.owner.Dispose()
				e.remove(r.group)
				r = nil
			}
			if r == nil {
				r = &forRow[T]{owner: reactive.NewRoot(), item: item}
				r.group = e.alloc(kindGroup)
				e.insert(id, r.group, 0)
				e.x(r.group).key = k
				r.owner.Run(func() { c.in(r.group, 0, func() { row(c, item) }) })
				rows[k] = r
			}
			order = append(order, r)
		}
		for k, r := range rows {
			if !seen[k] {
				r.owner.Dispose()
				// It goes, after its Exit if it has one.
				e.depart(r.group)
				delete(rows, k)
			}
		}
		// Into place from the end, so that rows already in place stay;
		// rows leaving stay where they are among them.
		var before nodeID
		for i := len(order) - 1; i >= 0; i-- {
			g := order[i].group
			if e.nextLive(g) != before || e.n(g).parent != id {
				e.unlink(g)
				e.insert(id, g, before)
			}
			before = g
		}
	}
	switch x := any(items).(type) {
	case []T:
		update(x)
	case func() []T:
		reactive.NewEffect(func() {
			list := x()
			reactive.Untrack(func() struct{} { update(list); return struct{}{} })
		})
	case *Signal[[]T]:
		reactive.NewEffect(func() {
			list := x.Get()
			reactive.Untrack(func() struct{} { update(list); return struct{}{} })
		})
	case *Memo[[]T]:
		reactive.NewEffect(func() {
			list := x.Get()
			reactive.Untrack(func() struct{} { update(list); return struct{}{} })
		})
	}
}
