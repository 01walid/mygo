package reactive

import (
	"slices"
	"testing"
)

func depsOf(n *node) int {
	c := 0
	for l := n.deps; l != nil; l = l.nextDep {
		c++
	}
	return c
}

func TestMemoPanicOnFirstReadSubscribes(t *testing.T) {
	a := NewSignal(1)
	var b boundary
	var seen []int
	o := NewOwner()
	t.Cleanup(o.Dispose)
	b.set(o)
	o.Run(func() {
		m := NewMemo(func() int {
			if a.Get() == 1 {
				panic("one")
			}
			return a.Get() * 10
		})
		NewEffect(func() { seen = append(seen, m.Get()) })
	})
	if len(b.fails) != 1 {
		t.Fatalf("%d failures, want 1", len(b.fails))
	}
	a.Set(2)
	if want := []int{20}; !slices.Equal(seen, want) || b.recovers != 1 {
		t.Errorf("seen %v, recovers %d; want %v and 1", seen, b.recovers, want)
	}
}

func TestStoppedRunDropsStaleDeps(t *testing.T) {
	a := NewAsync[int]()
	flip := NewSignal(false)
	x, y, z := NewSignal(0), NewSignal(0), NewSignal(0)
	var m *Memo[int]
	root(t, func() {
		m = NewMemo(func() int {
			if flip.Get() {
				y.Get()
				x.Get()
			} else {
				x.Get()
				y.Get()
				z.Get()
			}
			return a.Get()
		})
		NewEffect(func() { m.Get() })
	})
	for range 11 {
		flip.Set(!flip.Peek())
	}
	// flip, y, x and a.
	if n := depsOf(&m.n); n != 4 {
		t.Errorf("the memo has %d links after its reads changed order, want 4", n)
	}
	if n := subscribers(&z.n); n != 0 {
		t.Errorf("z, no longer read, has %d subscribers", n)
	}
	before := rt.stats.Memos
	z.Set(1)
	m.Peek()
	if rt.stats.Memos != before {
		t.Error("a write to a signal the memo no longer reads computed it")
	}
}
