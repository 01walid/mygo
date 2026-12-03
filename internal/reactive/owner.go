package reactive

// Owner is what memos, effects and other owners belong to: a component, a
// branch of a Show, a row of a For. Disposing it disposes what it owns,
// innermost and last made first, and runs its cleanups.
type Owner struct {
	parent *Owner
	depth  int32
	// up is the owner it was made under, which errors go up to; catch,
	// if set, takes the errors of what it owns (OnError).
	up    *Owner
	catch func(err any)

	owned    []ownedThing
	cleanups []func()
	// dead counts what it owns that went on its own, which owned still
	// holds until it is compacted.
	dead      int32
	disposed  bool
	disposing bool
}

// ownedThing is a memo or effect, or an owner made with NewOwner.
type ownedThing struct {
	n     *node
	owner *Owner
}

func (t ownedThing) gone() bool {
	if t.owner != nil {
		return t.owner.disposed
	}
	return t.n.flags&disposed != 0
}

// currentOwner returns what new memos, effects and owners belong to:
// the current owner, or that of the memo or effect running, made now.
func currentOwner() *Owner {
	if rt.owner != nil {
		return rt.owner
	}
	n := rt.ownerNode
	if n == nil {
		return nil
	}
	if n.inner == nil {
		n.inner = &Owner{depth: n.depth, up: n.owner, disposed: n.flags&disposed != 0}
	}
	rt.owner = n.inner
	return n.inner
}

// own makes t belong to p.
func (p *Owner) own(t ownedThing) {
	if p.dead > 16 && int(p.dead)*2 > len(p.owned) {
		// More gone than not: drop them, so that a long-lived owner of
		// short-lived things does not hold them all.
		live := p.owned[:0]
		for _, o := range p.owned {
			if !o.gone() {
				live = append(live, o)
			}
		}
		clear(p.owned[len(live):])
		p.owned, p.dead = live, 0
	}
	p.owned = append(p.owned, t)
}

// NewOwner returns an owner belonging to the current one, or a root when
// there is none.
func NewOwner() *Owner {
	o := &Owner{}
	if p := currentOwner(); p != nil {
		o.parent, o.up, o.depth = p, p, p.depth+1
		if p.disposed {
			o.disposed = true
			return o
		}
		p.own(ownedThing{owner: o})
	}
	return o
}

// NewRoot returns an owner belonging to none: its maker disposes it.
func NewRoot() *Owner {
	o := &Owner{}
	if p := currentOwner(); p != nil {
		o.up, o.depth = p, p.depth+1
	}
	return o
}

// OnError has o take the panics of the memos and effects it owns, and of
// what they own in turn, with fn, rather than letting them unwind: an
// error boundary shows a fallback in place of what failed. The innermost
// owner with a handler takes a panic; one no owner takes goes on. fn runs
// untracked, outside the computation that failed, which stays as it was
// and runs again when what it read changes.
func (o *Owner) OnError(fn func(err any)) { o.catch = fn }

// Throw gives err to the innermost owner from o up that takes errors
// (OnError), as a panic of a memo or effect o owns, and panics with it
// when none does: for a panic caught elsewhere, as in the body of a
// component, that belongs to o's error boundary.
func (o *Owner) Throw(err any) {
	if !handleError(o, err) {
		panic(err)
	}
}

// handleError gives err to the innermost owner from o up that takes
// errors, and reports whether one did.
func handleError(o *Owner, err any) bool {
	for ; o != nil; o = o.up {
		if o.catch != nil && !o.disposed {
			fn := o.catch
			Untrack(func() struct{} { fn(err); return struct{}{} })
			return true
		}
	}
	return false
}

// Run runs fn with o as the current owner, and without tracking: what fn
// makes belongs to o, and what it reads subscribes nothing. What fn makes
// with a disposed o is disposed at once. fn is a component's body, even
// made by a watch's apply or in Untrack: a read there is reported
// (UntrackedRead), as it would never update.
func (o *Owner) Run(fn func()) {
	prevObs, prevOwner, prevNode, prevUntracked := rt.observer, rt.owner, rt.ownerNode, rt.untracked
	rt.observer, rt.owner, rt.ownerNode, rt.untracked = nil, o, nil, false
	defer func() {
		rt.observer, rt.owner, rt.ownerNode, rt.untracked = prevObs, prevOwner, prevNode, prevUntracked
	}()
	fn()
}

// EnterBody marks what runs from now as a component's body, which makes
// elements once: a read there is reported (UntrackedRead) even where
// Untrack or a watch's apply runs it, as a Show's branch is made. It
// returns what ExitBody puts back.
func EnterBody() (prev bool) {
	prev, rt.untracked = rt.untracked, false
	return prev
}

// ExitBody ends what EnterBody began.
func ExitBody(prev bool) { rt.untracked = prev }

// Dispose disposes what o owns and runs its cleanups. It is safe to call
// more than once. A cleanup that panics, of o or of what it owns, keeps
// nothing else from going: the first panic goes on once all has.
func (o *Owner) Dispose() {
	if o.disposed {
		return
	}
	defer func() {
		o.disposed = true
		if p := o.parent; p != nil && !p.disposing {
			p.dead++
		}
	}()
	o.disposeOwned()
}

// disposeOwned disposes what o owns and runs its cleanups, keeping o.
// They run untracked, belonging to no owner, whatever runs as o goes. A
// cleanup that panics does not keep the others from running, nor what o
// owns from going; the first panic goes on once they have.
func (o *Owner) disposeOwned() {
	if len(o.owned) == 0 && len(o.cleanups) == 0 {
		return
	}
	o.disposing = true
	prevObs, prevOwner, prevNode, prevUntracked := rt.observer, rt.owner, rt.ownerNode, rt.untracked
	rt.observer, rt.owner, rt.ownerNode, rt.untracked = nil, nil, nil, true
	defer func() {
		o.disposing = false
		rt.observer, rt.owner, rt.ownerNode, rt.untracked = prevObs, prevOwner, prevNode, prevUntracked
	}()
	var first any
	for i := len(o.owned) - 1; i >= 0; i-- {
		o.owned[i].dispose(&first)
	}
	clear(o.owned)
	o.owned, o.dead = o.owned[:0], 0
	if len(o.cleanups) > 0 {
		cleanups := o.cleanups
		o.cleanups = nil
		for i := len(cleanups) - 1; i >= 0; i-- {
			runCleanup(cleanups[i], &first)
		}
		clear(cleanups)
		if o.cleanups == nil {
			o.cleanups = cleanups[:0]
		}
	}
	if first != nil {
		panic(first)
	}
}

// dispose disposes t, keeping in first the first panic of a cleanup.
func (t ownedThing) dispose(first *any) {
	defer recoverInto(first)
	if t.owner != nil {
		t.owner.Dispose()
	} else {
		disposeNode(t.n)
	}
}

// runCleanup runs fn, keeping in first the first panic.
func runCleanup(fn func(), first *any) {
	defer recoverInto(first)
	fn()
}

func recoverInto(first *any) {
	if r := recover(); r != nil && *first == nil {
		*first = r
	}
}

// adopt makes n, a memo or effect, belong to the current owner, and
// reports false when that owner is disposed: n is then disposed at once,
// and does not run.
func adopt(n *node) bool {
	p := currentOwner()
	if p == nil {
		return true
	}
	n.owner, n.depth = p, p.depth+1
	if p.disposed {
		n.flags |= disposed
		return false
	}
	p.own(ownedThing{n: n})
	return true
}

// disposeNode disposes a memo or effect.
func disposeNode(n *node) {
	if n.flags&disposed != 0 {
		return
	}
	n.flags |= disposed
	n.flags &^= dirty
	if n.flags&running == 0 {
		unlinkDeps(n)
	}
	if p := n.owner; p != nil && !p.disposing {
		p.dead++
	}
	// What it made while running goes with it.
	if n.inner != nil {
		n.inner.Dispose()
	}
}

// OnCleanup runs fn when the current owner is disposed, or before the
// effect or memo it is part of runs again.
func OnCleanup(fn func()) {
	if o := currentOwner(); o != nil {
		o.cleanups = append(o.cleanups, fn)
	}
}

// CurrentOwner returns the current owner, or nil.
func CurrentOwner() *Owner { return currentOwner() }
