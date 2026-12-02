package reactive

// Effect runs a function now and again whenever what it read changes, for
// as long as its owner lasts. What it makes while it runs, and the
// cleanups it registers, go before it runs again.
type Effect struct {
	n     node
	fn    func()
	owner Owner
}

// NewEffect runs fn and returns the effect that runs it again when what
// it read changes. It belongs to the current owner.
func NewEffect(fn func()) *Effect {
	e := &Effect{fn: fn}
	e.n = node{kind: kindEffect}
	e.n.self = e
	e.n.inner = &e.owner
	adopt(&e.n, &e.owner)
	e.compute()
	return e
}

func (e *Effect) compute() bool {
	rt.stats.Effects++
	e.owner.disposeOwned()
	prevObs, prevOwner := begin(&e.n)
	rt.owner = &e.owner
	defer end(&e.n, prevObs, prevOwner)
	e.fn()
	return true
}

// Dispose stops the effect and disposes what it made.
func (e *Effect) Dispose() { disposeNode(&e.n) }

// Binding is an effect that writes one value where it changes: one
// property of one node.
type Binding[T comparable] struct {
	n     node
	owner Owner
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
	b.n = node{kind: kindEffect, self: b, inner: &b.owner}
	adopt(&b.n, &b.owner)
	b.compute()
	return b
}

func (b *Binding[T]) compute() bool {
	rt.stats.Effects++
	b.owner.disposeOwned()
	prevObs, prevOwner := begin(&b.n)
	rt.owner = &b.owner
	v := func() T {
		defer end(&b.n, prevObs, prevOwner)
		return b.read()
	}()
	if b.wrote && v == b.last {
		return true
	}
	b.wrote, b.last = true, v
	untracked(b.write, v)
	return true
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
