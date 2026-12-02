// Package reactive is the signal graph under package ui: signals hold
// state, memos derive values from them, and effects run when what they
// read changes. It is fine-grained, as Solid and Leptos are: a write runs
// exactly the effects that read what changed, after the memos between them
// have been brought up to date, and each at most once per flush.
//
// The algorithm is push-pull. A write pushes marks: the direct observers
// of a signal become dirty, and the observers of those that are memos
// become pending, as they may or may not change. A flush then pulls: a
// pending observer brings its memos up to date in order and runs only if
// one of them changed. Each link from an observer to a source remembers
// the version of the source it saw, which is what "changed" means. Links
// are reused in order when an observer runs again and reads the same
// sources, so a steady graph allocates nothing.
//
// Everything runs on one goroutine, the UI's: the graph is not safe for
// concurrent use. ui posts writes from other goroutines to it.
package reactive

import "fmt"

type flags uint8

const (
	// dirty says a source the observer read has changed.
	dirty flags = 1 << iota
	// pending says a memo the observer read may have changed.
	pending
	// queued says an effect waits in the flush queue.
	queued
	// running says the observer is computing, to catch cycles.
	running
	// disposed says the observer is gone: nothing marks or runs it.
	disposed
)

// kind tells what a node is.
type kind uint8

const (
	kindSignal kind = iota
	kindMemo
	kindEffect
)

// node is what every signal, memo and effect has: as a source, its version
// and subscribers; as an observer, its dependencies.
type node struct {
	kind  kind
	flags flags
	// version changes whenever the value a source gives changes.
	version uint64

	// subs and subsTail list the links of observers that read the node.
	subs, subsTail *link
	// deps lists the links to the sources the node read in its last run,
	// in the order it read them; depsTail is the last one it has read so
	// far in this run, while it runs.
	deps, depsTail *link

	// self brings a memo up to date and reports whether its value
	// changed, or runs an effect. Nil for signals. An interface rather
	// than a method value, which would allocate.
	self computer
	// owner is what a memo or effect belongs to; depth is its depth in the
	// tree of owners, which orders a flush so that an owner's effects run
	// before what it owns, which they may dispose of.
	owner *Owner
	depth int32
	// inner owns what a memo or effect makes while it runs.
	inner *Owner
	// run identifies the observer's current or last run, which the links
	// it read through record.
	run uint64
}

// computer is a memo or an effect.
type computer interface{ compute() bool }

// link is one edge from an observer to a source it read.
type link struct {
	src, obs *node
	// version is the version of src that obs last saw.
	version uint64
	// run is the run of obs that last read src through this link.
	run uint64

	prevSub, nextSub *link // in src.subs
	nextDep          *link // in obs.deps
}

// runtime is the graph's state. There is one, used from the UI's
// goroutine.
type runtime struct {
	observer *node  // the memo or effect running, which reads subscribe
	owner    *Owner // what new memos, effects and owners belong to
	// untracked is set by Untrack: reads there are meant to be untracked.
	untracked bool

	batch    int     // depth of Batch calls
	queue    []*node // effects to run
	flushing bool
	runs     uint64 // a counter for link.run

	freeLinks *link
	stats     Stats
}

var rt runtime

// Stats counts the graph's work, for tests and budgets that count work
// instead of timing it.
type Stats struct {
	// Effects is how many times effects ran, and Memos how many times
	// memos computed.
	Effects, Memos int
	// Links is how many links were made (reused ones are not counted).
	Links int
}

// ReadStats returns the counts so far.
func ReadStats() Stats { return rt.stats }

// UntrackedRead, when set, is called when a signal or memo is read with an
// owner but outside any memo or effect: in a component's body, which runs
// once, so the read will never update. Peek and Untrack read without
// calling it. ui sets it in development builds and Tester.
var UntrackedRead func()

// track subscribes the running observer to src.
func track(src *node) {
	obs := rt.observer
	if obs == nil {
		if rt.owner != nil && !rt.untracked && UntrackedRead != nil {
			UntrackedRead()
		}
		return
	}
	// Read again in this run, right after: nothing to do.
	if t := obs.depsTail; t != nil && t.src == src {
		return
	}
	// The link the last run made next is reused when it is to the same
	// source, which is the steady case.
	var next *link
	if obs.depsTail == nil {
		next = obs.deps
	} else {
		next = obs.depsTail.nextDep
	}
	if next != nil && next.src == src {
		next.version = src.version
		next.run = obs.run
		obs.depsTail = next
		return
	}
	// Read already in this run, but not right before.
	if t := src.subsTail; t != nil && t.obs == obs && t.run == obs.run {
		return
	}
	l := rt.newLink()
	l.src, l.obs, l.version, l.run = src, obs, src.version, obs.run
	// Into the observer's dependencies, after the last one read.
	l.nextDep = next
	if obs.depsTail == nil {
		obs.deps = l
	} else {
		obs.depsTail.nextDep = l
	}
	obs.depsTail = l
	// Into the source's subscribers, at the end.
	l.prevSub = src.subsTail
	if src.subsTail == nil {
		src.subs = l
	} else {
		src.subsTail.nextSub = l
	}
	src.subsTail = l
}

func (r *runtime) newLink() *link {
	r.stats.Links++
	if l := r.freeLinks; l != nil {
		r.freeLinks = l.nextDep
		*l = link{}
		return l
	}
	return &link{}
}

// unsubscribe takes l out of its source's subscribers and frees it.
func (r *runtime) unsubscribe(l *link) {
	src := l.src
	if l.prevSub == nil {
		src.subs = l.nextSub
	} else {
		l.prevSub.nextSub = l.nextSub
	}
	if l.nextSub == nil {
		src.subsTail = l.prevSub
	} else {
		l.nextSub.prevSub = l.prevSub
	}
	*l = link{nextDep: r.freeLinks}
	r.freeLinks = l
}

// begin starts a run of obs: the reads that follow are tracked to it.
func begin(obs *node) (prevObs *node, prevOwner *Owner) {
	prevObs, prevOwner = rt.observer, rt.owner
	rt.observer = obs
	rt.runs++
	obs.run = rt.runs
	obs.depsTail = nil
	obs.flags |= running
	obs.flags &^= dirty | pending
	return
}

// end finishes a run of obs: the dependencies it did not read again go.
func end(obs *node, prevObs *node, prevOwner *Owner) {
	var stale *link
	if obs.depsTail == nil {
		stale, obs.deps = obs.deps, nil
	} else {
		stale, obs.depsTail.nextDep = obs.depsTail.nextDep, nil
	}
	for stale != nil {
		next := stale.nextDep
		rt.unsubscribe(stale)
		stale = next
	}
	obs.depsTail = nil
	obs.flags &^= running
	rt.observer, rt.owner = prevObs, prevOwner
}

// propagate marks what read src, which changed.
func propagate(src *node) {
	for l := src.subs; l != nil; l = l.nextSub {
		mark(l.obs, dirty)
	}
}

// mark marks obs dirty or pending, and what reads it pending.
func mark(obs *node, f flags) {
	if obs.flags&disposed != 0 {
		return
	}
	already := obs.flags&(dirty|pending) != 0
	obs.flags |= f
	if already {
		return
	}
	switch obs.kind {
	case kindMemo:
		for l := obs.subs; l != nil; l = l.nextSub {
			mark(l.obs, pending)
		}
	case kindEffect:
		if obs.flags&queued == 0 {
			obs.flags |= queued
			rt.queue = append(rt.queue, obs)
		}
	}
}

// stale brings what obs read up to date and reports whether any of it
// changed since obs last ran.
func stale(obs *node) bool {
	if obs.flags&dirty != 0 {
		return true
	}
	if obs.flags&pending == 0 {
		return false
	}
	for l := obs.deps; l != nil; l = l.nextDep {
		if l.src.kind == kindMemo {
			refresh(l.src)
		}
		if l.version != l.src.version {
			return true
		}
	}
	obs.flags &^= pending
	return false
}

// refresh brings a memo up to date.
func refresh(m *node) {
	if m.flags&running != 0 {
		panic("reactive: a memo reads itself")
	}
	if !stale(m) {
		return
	}
	if m.self.compute() {
		m.version++
	}
}

// changed is called after a signal's value changed.
func changed(src *node) {
	src.version++
	propagate(src)
	if rt.batch == 0 {
		flush()
	}
}

// Batch runs fn and then the effects its writes woke, once each.
func Batch(fn func()) {
	rt.batch++
	defer func() {
		rt.batch--
		if rt.batch == 0 {
			flush()
		}
	}()
	fn()
}

// maxFlushRounds bounds effects that keep waking each other.
const maxFlushRounds = 100_000

// flush runs the queued effects, owners before what they own, until none
// is left.
func flush() {
	if rt.flushing {
		return
	}
	rt.flushing = true
	defer func() { rt.flushing = false }()
	for round := 0; len(rt.queue) > 0; round++ {
		if round == maxFlushRounds {
			rt.queue = rt.queue[:0]
			panic("reactive: effects keep waking each other")
		}
		q := rt.queue
		rt.queue = nil
		sortByDepth(q)
		for _, e := range q {
			e.flags &^= queued
			if e.flags&disposed != 0 {
				continue
			}
			if stale(e) {
				e.self.compute()
			}
		}
		// Reuse the slice when nothing was queued meanwhile.
		if rt.queue == nil {
			rt.queue = q[:0]
		}
	}
}

// sortByDepth orders effects by depth, keeping the order they were woken
// in among equals: an insertion sort, as queues are short and mostly in
// order already.
func sortByDepth(q []*node) {
	for i := 1; i < len(q); i++ {
		e := q[i]
		j := i
		for j > 0 && q[j-1].depth > e.depth {
			q[j] = q[j-1]
			j--
		}
		q[j] = e
	}
}

// Untrack runs fn without tracking what it reads.
func Untrack[T any](fn func() T) T {
	prevObs, prevUntracked := rt.observer, rt.untracked
	rt.observer, rt.untracked = nil, true
	defer func() { rt.observer, rt.untracked = prevObs, prevUntracked }()
	return fn()
}

// unlinkDeps drops every dependency of obs.
func unlinkDeps(obs *node) {
	for l := obs.deps; l != nil; {
		next := l.nextDep
		rt.unsubscribe(l)
		l = next
	}
	obs.deps, obs.depsTail = nil, nil
}

func (k kind) String() string {
	switch k {
	case kindSignal:
		return "signal"
	case kindMemo:
		return "memo"
	case kindEffect:
		return "effect"
	}
	return fmt.Sprintf("kind(%d)", uint8(k))
}
