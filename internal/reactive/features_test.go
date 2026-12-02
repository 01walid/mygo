package reactive

import (
	"slices"
	"testing"
)

// An owner that takes errors takes the panics of what it owns, deep
// inside, and the graph goes on.
func TestOnErrorCatches(t *testing.T) {
	s := NewSignal(0)
	var caught []any
	other := 0
	root(t, func() {
		boundary := NewOwner()
		boundary.OnError(func(err any) { caught = append(caught, err) })
		boundary.Run(func() {
			inner := NewOwner()
			inner.Run(func() {
				m := NewMemo(func() int {
					if s.Get() == 1 {
						panic("boom")
					}
					return s.Get()
				})
				NewEffect(func() { m.Get() })
			})
		})
		NewEffect(func() { other = s.Get() })
	})
	s.Set(1)
	s.Set(2)
	if !slices.Equal(caught, []any{"boom"}) {
		t.Errorf("caught %v, want [boom]", caught)
	}
	if other != 2 {
		t.Errorf("the effect outside the boundary saw %d, want 2", other)
	}
}

// A panic no owner takes goes on.
func TestPanicWithoutHandlerGoesOn(t *testing.T) {
	s := NewSignal(0)
	root(t, func() {
		NewEffect(func() {
			if s.Get() == 1 {
				panic("boom")
			}
		})
	})
	defer func() {
		if recover() == nil {
			t.Error("the panic did not go on")
		}
	}()
	s.Set(1)
}

// A watch applies what its computation gives, with the value before, only
// when it changes.
func TestWatch(t *testing.T) {
	s := NewSignal(1)
	var applied [][2]int
	root(t, func() {
		NewWatch(func() int { return s.Get() / 2 }, func(v, prev int) { applied = append(applied, [2]int{v, prev}) },
			func(a, b int) bool { return a == b })
	})
	s.Set(2)
	s.Set(3) // still 1
	s.Set(4)
	if want := [][2]int{{0, 0}, {1, 0}, {2, 1}}; !slices.Equal(applied, want) {
		t.Errorf("applied %v, want %v", applied, want)
	}
}

// A memo set by hand keeps the value until what it read changes.
func TestWritableMemo(t *testing.T) {
	items := NewSignal(3)
	var seen []int
	var m *Memo[int]
	root(t, func() {
		m = NewMemo(func() int { return items.Get() * 10 })
		NewEffect(func() { seen = append(seen, m.Get()) })
	})
	m.Set(7)
	if m.Get() != 7 {
		t.Errorf("memo = %d after Set(7)", m.Get())
	}
	items.Set(4)
	if m.Get() != 40 {
		t.Errorf("memo = %d after its source changed, want 40", m.Get())
	}
	if want := []int{30, 7, 40}; !slices.Equal(seen, want) {
		t.Errorf("effect saw %v, want %v", seen, want)
	}
}
