package reactive

import "fmt"

// Signal holds a value that memos and effects read and are run again for
// when it changes.
type Signal[T any] struct {
	n     node
	value T
	equal func(a, b T) bool
}

// NewSignal returns a signal holding v. A write of an equal value (==)
// wakes nothing.
func NewSignal[T comparable](v T) *Signal[T] {
	return &Signal[T]{n: node{kind: kindSignal}, value: v, equal: func(a, b T) bool { return a == b }}
}

// NewSignalFunc returns a signal holding v, whose writes wake nothing when
// equal says the values are equal. With a nil equal every write wakes what
// reads it, as for slices and maps changed in place.
func NewSignalFunc[T any](v T, equal func(a, b T) bool) *Signal[T] {
	return &Signal[T]{n: node{kind: kindSignal}, value: v, equal: equal}
}

// Get returns the value, and subscribes the memo or effect running to it.
func (s *Signal[T]) Get() T {
	track(&s.n)
	return s.value
}

// Peek returns the value without subscribing anything to it.
func (s *Signal[T]) Peek() T { return s.value }

// Set changes the value, and runs what reads it unless in a Batch.
func (s *Signal[T]) Set(v T) {
	if s.equal != nil && s.equal(s.value, v) {
		return
	}
	s.value = v
	changed(&s.n)
}

// Update sets the value to what fn returns of it.
func (s *Signal[T]) Update(fn func(T) T) { s.Set(fn(s.value)) }

// Any returns the value as an any, tracked as Get is: for code that takes
// values of any type, as ui.Textf's arguments.
func (s *Signal[T]) Any() any { return s.Get() }

// Format formats the value, read as Get reads it, so that a signal
// prints as its value: fmt.Sprintf("%d", count).
func (s *Signal[T]) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), s.Get())
}

// Notify wakes what reads the signal, for a value changed in place.
func (s *Signal[T]) Notify() { changed(&s.n) }

// Memo is a value derived from signals and other memos, computed when read
// after what it read changed, and only then. What reads a memo runs again
// only when its value changes.
type Memo[T any] struct {
	n     node
	value T
	fn    func() T
	equal func(a, b T) bool
	owner Owner // what fn makes, disposed before it computes again
}

// NewMemo returns a memo of fn, belonging to the current owner.
func NewMemo[T comparable](fn func() T) *Memo[T] {
	return newMemo(fn, func(a, b T) bool { return a == b })
}

// NewMemoFunc returns a memo of fn whose value counts as unchanged when
// equal says so; with a nil equal, every computation changes it.
func NewMemoFunc[T any](fn func() T, equal func(a, b T) bool) *Memo[T] {
	return newMemo(fn, equal)
}

func newMemo[T any](fn func() T, equal func(a, b T) bool) *Memo[T] {
	m := &Memo[T]{fn: fn, equal: equal}
	m.n = node{kind: kindMemo, flags: dirty}
	m.n.self = m
	m.n.inner = &m.owner
	adopt(&m.n, &m.owner)
	return m
}

func (m *Memo[T]) compute() bool {
	rt.stats.Memos++
	m.owner.disposeOwned()
	prevObs, prevOwner := begin(&m.n)
	rt.owner = &m.owner
	first := m.n.version == 0
	var v T
	func() {
		defer end(&m.n, prevObs, prevOwner)
		v = m.fn()
	}()
	if !first && m.equal != nil && m.equal(m.value, v) {
		return false
	}
	m.value = v
	return true
}

// Get returns the value, computing it if what it read changed, and
// subscribes the memo or effect running to it.
func (m *Memo[T]) Get() T {
	// Up to date first, so that the link records the version read.
	if m.n.flags&disposed == 0 {
		refresh(&m.n)
	}
	track(&m.n)
	return m.value
}

// Peek returns the value, computing it if needed, without subscribing.
func (m *Memo[T]) Peek() T {
	if m.n.flags&disposed == 0 {
		refresh(&m.n)
	}
	return m.value
}

// Any returns the value as an any, tracked as Get is.
func (m *Memo[T]) Any() any { return m.Get() }

// Format formats the value, read as Get reads it.
func (m *Memo[T]) Format(f fmt.State, verb rune) {
	fmt.Fprintf(f, fmt.FormatString(f, verb), m.Get())
}

// Reader is a value that can be read and tracked: a signal or a memo.
type Reader[T any] interface {
	Get() T
	Peek() T
}
