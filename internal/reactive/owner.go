package reactive

// Owner is what memos, effects and other owners belong to: a component, a
// branch of a Show, a row of a For. Disposing it disposes what it owns,
// innermost and last made first, and runs its cleanups.
type Owner struct {
	parent *Owner
	depth  int32

	owned    []ownedThing
	cleanups []func()
	disposed bool
}

// ownedThing is a memo or effect, or an owner made with NewOwner.
type ownedThing struct {
	n     *node
	owner *Owner
}

// NewOwner returns an owner belonging to the current one, or a root when
// there is none.
func NewOwner() *Owner {
	o := &Owner{}
	if p := rt.owner; p != nil {
		o.parent, o.depth = p, p.depth+1
		p.owned = append(p.owned, ownedThing{owner: o})
	}
	return o
}

// NewRoot returns an owner belonging to none: its maker disposes it.
func NewRoot() *Owner {
	o := &Owner{}
	if p := rt.owner; p != nil {
		o.depth = p.depth + 1
	}
	return o
}

// Run runs fn with o as the current owner, and without tracking: what fn
// makes belongs to o, and what it reads subscribes nothing.
func (o *Owner) Run(fn func()) {
	prevObs, prevOwner := rt.observer, rt.owner
	rt.observer, rt.owner = nil, o
	defer func() { rt.observer, rt.owner = prevObs, prevOwner }()
	fn()
}

// Dispose disposes what o owns and runs its cleanups. It is safe to call
// more than once.
func (o *Owner) Dispose() {
	if o.disposed {
		return
	}
	o.disposeOwned()
	o.disposed = true
}

// disposeOwned disposes what o owns and runs its cleanups, keeping o.
func (o *Owner) disposeOwned() {
	for i := len(o.owned) - 1; i >= 0; i-- {
		t := o.owned[i]
		if t.owner != nil {
			t.owner.Dispose()
		} else {
			disposeNode(t.n)
		}
	}
	clear(o.owned)
	o.owned = o.owned[:0]
	for i := len(o.cleanups) - 1; i >= 0; i-- {
		o.cleanups[i]()
	}
	clear(o.cleanups)
	o.cleanups = o.cleanups[:0]
}

// adopt makes n, a memo or effect with its own owner inner, belong to the
// current owner.
func adopt(n *node, inner *Owner) {
	p := rt.owner
	if p == nil {
		return
	}
	n.owner, n.depth = p, p.depth+1
	inner.parent, inner.depth = p, p.depth+1
	p.owned = append(p.owned, ownedThing{n: n})
}

// disposeNode disposes a memo or effect.
func disposeNode(n *node) {
	if n.flags&disposed != 0 {
		return
	}
	n.flags |= disposed
	unlinkDeps(n)
	// What it made while running goes with it.
	if n.inner != nil {
		n.inner.Dispose()
	}
}

// OnCleanup runs fn when the current owner is disposed, or before the
// effect or memo it is part of runs again.
func OnCleanup(fn func()) {
	if o := rt.owner; o != nil {
		o.cleanups = append(o.cleanups, fn)
	}
}

// CurrentOwner returns the current owner, or nil.
func CurrentOwner() *Owner { return rt.owner }
