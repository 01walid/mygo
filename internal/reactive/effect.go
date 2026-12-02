package reactive

// Effect runs a function now and again whenever what it read changes, for
// as long as its owner lasts. What it makes while it runs, and the
// cleanups it registers, go before it runs again.
type Effect struct {
	n  node
	fn func()
}

// NewEffect runs fn and returns the effect that runs it again when what
// it read changes. It belongs to the current owner; made with a disposed
// owner, it does not run.
func NewEffect(fn func()) *Effect {
	e := &Effect{fn: fn}
	e.n = node{kind: kindEffect}
	e.n.self = e
	if adopt(&e.n) {
		e.compute()
	}
	return e
}

// newPreEffect is NewEffect for an effect that runs before every other in
// a flush, as a selector's, whose readers must see what it sets.
func newPreEffect(fn func()) *Effect {
	e := &Effect{fn: fn}
	e.n = node{kind: kindEffect}
	e.n.self = e
	if adopt(&e.n) {
		e.n.depth = -1
		e.compute()
	}
	return e
}

func (e *Effect) compute() bool {
	rt.stats.Effects++
	if e.n.inner != nil {
		e.n.inner.disposeOwned()
	}
	defer catch(&e.n)
	s := begin(&e.n)
	ok := false
	defer func() { end(&e.n, s, ok) }()
	e.fn()
	ok = true
	return true
}

// catch gives a panic of n's run to the owners that take errors
// (Owner.OnError), and lets it go on when none does. Deferred first, it
// runs once the run has ended.
func catch(n *node) {
	if r := recover(); r != nil {
		if !handleError(n.owner, r) {
			panic(r)
		}
	}
}

// Dispose stops the effect and disposes what it made.
func (e *Effect) Dispose() { disposeNode(&e.n) }

// Binding is an effect that writes one value where it changes: one
// property of one node. It reads tracked, and writes untracked.
type Binding[T comparable] struct {
	n     node
	read  func() T
	write func(T)
	last  T
	wrote bool
}

// Bind runs read now and whenever what it reads changes, and calls write
// with its value when that value differs from the last one written. A
// binding of a constant is better not made at all.
func Bind[T comparable](read func() T, write func(T)) *Binding[T] {
	b := &Binding[T]{read: read, write: write}
	b.n = node{kind: kindEffect, self: b}
	if adopt(&b.n) {
		b.compute()
	}
	return b
}

func (b *Binding[T]) compute() bool {
	defer catch(&b.n)
	rt.stats.Effects++
	if b.n.inner != nil {
		b.n.inner.disposeOwned()
	}
	v := b.get()
	if b.n.flags&disposed != 0 || b.wrote && v == b.last {
		return true
	}
	b.wrote, b.last = true, v
	untracked(b.write, v)
	return true
}

// get reads, tracked.
func (b *Binding[T]) get() T {
	s := begin(&b.n)
	ok := false
	defer func() { end(&b.n, s, ok) }()
	v := b.read()
	ok = true
	return v
}

// Dispose stops the binding.
func (b *Binding[T]) Dispose() { disposeNode(&b.n) }

// untracked calls write(v) without tracking what it reads.
func untracked[T any](write func(T), v T) {
	prevObs, prevUntracked := rt.observer, rt.untracked
	rt.observer, rt.untracked = nil, true
	defer func() { rt.observer, rt.untracked = prevObs, prevUntracked }()
	write(v)
}
