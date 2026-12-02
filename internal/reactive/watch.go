package reactive

// Watch is an effect in two phases: compute reads, tracked, and apply
// acts on what it read, untracked, as a binding writes a node, a branch
// of a Show is made, or code outside the graph follows a value. apply
// runs at once and whenever compute's value changes (as equal says; with
// a nil equal, whenever compute runs), with the value before.
//
// What apply makes (memos, effects, owners, cleanups) belongs to the
// watch, and goes before apply runs again and when the watch is
// disposed; a run of compute whose value equal says is the last keeps
// it. compute only reads: what it made would go before apply runs.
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
	v := w.read()
	if w.n.flags&disposed != 0 || w.ran && w.equal != nil && w.equal(w.last, v) {
		return true
	}
	prev := w.last
	w.ran, w.last = true, v
	if w.n.inner != nil {
		w.n.inner.disposeOwned()
	}
	// apply runs as part of the watch, untracked: what it makes is the
	// watch's, and what it writes runs once it is done.
	prevObs, prevOwner, prevNode, prevUntracked := rt.observer, rt.owner, rt.ownerNode, rt.untracked
	rt.observer, rt.owner, rt.ownerNode, rt.untracked = nil, w.n.inner, &w.n, true
	rt.computing++
	defer func() {
		rt.computing--
		rt.observer, rt.owner, rt.ownerNode, rt.untracked = prevObs, prevOwner, prevNode, prevUntracked
		if rt.computing == 0 && rt.batch == 0 && !rt.flushing && rt.count > 0 {
			flush()
		}
	}()
	w.apply(v, prev)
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

// Dispose stops the watch, and disposes what apply made.
func (w *Watch[T]) Dispose() { disposeNode(&w.n) }

// watchComputer adapts a Watch to computer, whose method is compute.
type watchComputer[T any] struct{ w *Watch[T] }

func (c watchComputer[T]) compute() bool { return c.w.computeNode() }
