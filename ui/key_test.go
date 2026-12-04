package ui

import (
	"math"
	"testing"
)

type keyItem struct{ title string }

// keyedRows makes a row of For for each of items, keyed by key, and
// counts the rows made.
func keyedRows[T any, K comparable](items *Signal[[]T], key func(T) K, made *int) func() {
	return func() {
		Column().Children(func() {
			For(items, key, func(T) {
				*made++
				Box().Style(Style{Width: 10, Height: 10})
			})
		})
	}
}

// A pointer keys the object it points to: its row stays as the object
// changes, and two objects alike keep a row each.
func TestPointerKeysFollowTheirObjects(t *testing.T) {
	a, b := &keyItem{"a"}, &keyItem{"b"}
	items := NewSignalFunc([]*keyItem{a, b}, nil)
	made := 0
	tt := NewTester(keyedRows[*keyItem, *keyItem](items, func(p *keyItem) *keyItem { return p }, &made), 50, 50)
	a.title = "renamed"
	items.Set([]*keyItem{b, a})
	tt.Frame()
	if made != 2 {
		t.Fatalf("renaming the object and moving it made %d rows, want the 2 first", made)
	}
	b.title = "renamed" // alike, and still another object
	items.Set([]*keyItem{a, b})
	tt.Frame()
	if made != 2 || rowsIn(tt) != 2 {
		t.Fatalf("two objects alike: %d rows made", made)
	}
}

// Keys equal in value but of different types are different keys, as in a
// map.
func TestKeysOfDifferentTypesDiffer(t *testing.T) {
	type id int32
	keys := []any{int(1), int64(1), uint64(1), int32(1), uint32(1), id(1), [1]int32{1}, keyItem{"a"}}
	made := 0
	NewTester(keyedRows[any, any](NewSignalFunc(keys, nil), func(k any) any { return k }, &made), 50, 50)
	if made != len(keys) {
		t.Fatalf("%d keys of different types made %d rows", len(keys), made)
	}
}

// A key not equal to itself, as a NaN, keeps its row as the items
// change, though a map finds no entry by it, and its rows go with their
// items.
func TestNaNKeys(t *testing.T) {
	a, b, c := &keyItem{"a"}, &keyItem{"b"}, &keyItem{"c"}
	weight := map[*keyItem]float64{a: math.NaN(), b: 1, c: math.NaN()}
	items := NewSignalFunc([]*keyItem{a, b, c}, nil)
	made := 0
	tt := NewTester(keyedRows[*keyItem, float64](items, func(p *keyItem) float64 { return weight[p] }, &made), 50, 50)
	for range 3 {
		items.Set([]*keyItem{a, b, c})
		tt.Frame()
	}
	if made != 3 {
		t.Errorf("NaN keys made %d rows, want the 3 first", made)
	}
	if n := rowsIn(tt); n != 3 {
		t.Errorf("the column holds %d rows, want 3", n)
	}
	items.Set([]*keyItem{b})
	tt.Frame()
	if n := rowsIn(tt); n != 1 {
		t.Errorf("the rows of NaN keys gone, the column holds %d", n)
	}
	items.Set([]*keyItem{a, b})
	tt.Frame()
	if n := rowsIn(tt); n != 2 || made != 4 {
		t.Errorf("a NaN key back: %d rows shown, %d made", n, made)
	}
}

// rowsIn counts the rows of the column of keyedRows, those on their way
// out left out.
func rowsIn(tt *Tester) int {
	n := 0
	col := tt.e.n(tt.e.root).first
	var walk func(id nodeID)
	walk = func(id nodeID) {
		for c := tt.e.n(id).first; c != 0; c = tt.e.n(c).next {
			if tt.e.n(c).flags&(flagRemoved|flagExiting) != 0 {
				continue
			}
			if tt.e.n(c).kind == kindGroup {
				walk(c)
				continue
			}
			n++
		}
	}
	walk(col)
	return n
}
