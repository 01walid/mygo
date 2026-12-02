package reactive

// Watch is an effect in two phases: compute reads, tracked, and apply
// acts on what it read, untracked, as a binding writes a node, or code
// outside the graph follows a value. apply runs at once and whenever
// compute's value changes (as equal says; with a nil equal, whenever
// compute runs), with the value before.
type Watch[T any] struct {
	n       node
	compute func() T
	apply   func(v, prev T)
	equal   func(a, b T) bool
	last    T
	ran     bool
}

// NewWatch runs compute and apply now, and again whenever what compute
// read changes. It belongs to the current owner.
func NewWatch[T any](compute func() T, apply func(v, prev T), equal func(a, b T) bool) *Watch[T] {
	w := &Watch[T]{compute: compute, apply: apply, equal: equal}
	w.n = node{kind: kindEffect}
	w.n.self = watchComputer[T]{w}
	if adopt(&w.n) {
		w.computeNode()
	}
	return w
}

// computeNode is compute, which computer calls.
func (w *Watch[T]) computeNode() bool {
	defer catch(&w.n)
	rt.stats.Effects++
	if w.n.inner != nil {
		w.n.inner.disposeOwned()
	}
	v := w.read()
	if w.n.flags&disposed != 0 || w.ran && w.equal != nil && w.equal(w.last, v) {
		return true
	}
	prev := w.last
	w.ran, w.last = true, v
	untracked(func(v T) { w.apply(v, prev) }, v)
	return true
}

func (w *Watch[T]) read() T {
	s := begin(&w.n)
	ok := false
	defer func() { end(&w.n, s, ok) }()
	v := w.compute()
	ok = true
	return v
}

// Dispose stops the watch.
func (w *Watch[T]) Dispose() { disposeNode(&w.n) }

// watchComputer adapts a Watch to computer, whose method is compute.
type watchComputer[T any] struct{ w *Watch[T] }

func (c watchComputer[T]) compute() bool { return c.w.computeNode() }
