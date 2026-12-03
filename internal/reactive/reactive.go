// Package reactive is the signal graph under package ui: signals hold
// state, memos derive values from them, and effects run when what they
// read changes. It is fine-grained, as Solid and Leptos are: a write runs
// exactly the effects that read what changed, after the memos between them
// have been brought up to date, and each at most once per flush.
//
// A write marks the direct readers of a signal dirty and queues them. The
// flush takes the queue in order of depth in the tree of owners, an
// owner's effects before what they own, which they may dispose of. A memo
// read by others is queued too: when its turn comes it computes, and only
// if its value changed are its readers marked, so that a memo whose value
// did not change stops the change there, however many read it. A memo
// that nothing reads is lazy: it computes when read. Each link from a
// reader to a source records the version of the source it saw, and a
// counter of writes (epoch) tells a memo read again whether anything
// could have changed since it last made sure. Links are reused in order
// when a reader runs again and reads the same sources, so a steady graph
// allocates nothing.
//
// Everything runs on one goroutine, the UI's: the graph is not safe for
// concurrent use. ui posts writes from other goroutines to it.
package reactive

import "fmt"

type flags uint8

const (
	// dirty says a source the node read has changed, or that a memo has
	// not computed since its computation stopped short.
	dirty flags = 1 << iota
	// queued says the node waits in the flush's queue.
	queued
	// running says the node is computing, to catch cycles.
	running
	// disposed says the node is gone: nothing marks, runs or links it.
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
// and subscribers; as a reader, its dependencies.
type node struct {
	kind  kind
	flags flags
	// version changes whenever the value a source gives changes.
	version uint64

	// subs and subsTail list the links of readers of the node.
	subs, subsTail *link
	// deps lists the links to the sources the node read in its last run,
	// in the order it read them; depsTail is the last one it has read so
	// far in this run, while it runs.
	deps, depsTail *link

	// self computes a memo, reporting whether its value changed, or runs
	// an effect. Nil for signals. An interface rather than a method
	// value, which would allocate.
	self computer
	// owner is what a memo or effect belongs to; depth is its depth in the
	// tree of owners, which orders a flush (-1 runs before all).
	owner *Owner
	depth int32
	// inner owns what a memo or effect makes while it runs, made as it
	// first makes something: most never do.
	inner *Owner
	// run identifies the node's current or last run, which the links it
	// read through record.
	run uint64

	// nextQ links the queue the node waits in, and queuedVersion is the
	// version a memo had as it was queued: its readers are told if it
	// differs when its turn comes.
	nextQ         *node
	queuedVersion uint64
	// checked is the epoch a memo last made sure it was up to date at.
	checked uint64
	// flushID and reruns count the runs of an effect in one flush, to
	// stop effects that keep waking each other.
	flushID uint32
	reruns  uint32

	// unwatched runs as the last reader of a signal stops reading it, as
	// a selector's entry then goes.
	unwatched func()
}

// computer is a memo or an effect.
type computer interface{ compute() bool }

// link is one edge from a reader to a source it read.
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
	observer *node // the memo or effect running, which reads subscribe
	// owner is what new memos, effects and owners belong to; ownerNode,
	// when owner is nil, is the memo or effect running, whose own owner
	// is made as something belongs to it (currentOwner).
	owner     *Owner
	ownerNode *node
	// untracked is set by Untrack: reads there are meant to be untracked.
	untracked bool

	batch int // depth of Batch calls
	// computing counts the memos and effects running, which writes do
	// not flush in the middle of: the last to end does.
	computing int
	flushing  bool
	runs      uint64 // a counter for link.run
	// epoch counts writes, which memos read again check against.
	epoch   uint64
	flushes uint32

	// The queue: a list of nodes for each depth+1, low the lowest that
	// may hold one, count how many wait.
	heads, tails []*node
	low, count   int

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

// track subscribes the running reader to src.
func track(src *node) {
	obs := rt.observer
	if obs == nil {
		if (rt.owner != nil || rt.ownerNode != nil) && !rt.untracked && UntrackedRead != nil {
			UntrackedRead()
		}
		return
	}
	if obs.flags&disposed != 0 {
		// Gone while it ran: what it reads after holds nothing.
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
	l.nextDep = next
	if obs.depsTail == nil {
		obs.deps = l
	} else {
		obs.depsTail.nextDep = l
	}
	obs.depsTail = l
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
	if src.subs == nil && src.unwatched != nil {
		src.unwatched()
	}
}

// saved is what a run of a node puts back as it ends.
type saved struct {
	observer  *node
	owner     *Owner
	ownerNode *node
}

// begin starts a run of obs: the reads that follow are tracked to it, and
// what it makes belongs to it.
func begin(obs *node) saved {
	s := saved{rt.observer, rt.owner, rt.ownerNode}
	rt.observer, rt.owner, rt.ownerNode = obs, obs.inner, obs
	rt.runs++
	obs.run = rt.runs
	obs.depsTail = nil
	obs.flags |= running
	obs.flags &^= dirty
	rt.computing++
	return s
}

// end finishes a run of obs: the dependencies it did not read again go,
// unless the run stopped short (ok false), when it keeps them all and
// stays dirty, to run again.
func end(obs *node, s saved, ok bool) {
	if ok {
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
	} else if obs.flags&disposed == 0 {
		obs.flags |= dirty
	}
	obs.depsTail = nil
	obs.flags &^= running
	rt.computing--
	rt.observer, rt.owner, rt.ownerNode = s.observer, s.owner, s.ownerNode
	if obs.flags&disposed != 0 {
		// Disposed as it ran: what it read since holds it no longer.
		unlinkDeps(obs)
	}
	if rt.computing == 0 && rt.batch == 0 && !rt.flushing && rt.count > 0 {
		// Writes made while it ran, as an effect made at mount writes.
		flush()
	}
}

// enqueue puts n in the queue at its depth.
func enqueue(n *node) {
	if n.flags&queued != 0 {
		return
	}
	n.flags |= queued
	i := int(n.depth) + 1
	if i < 0 {
		i = 0
	}
	for len(rt.heads) <= i {
		rt.heads = append(rt.heads, nil)
		rt.tails = append(rt.tails, nil)
	}
	n.nextQ = nil
	if rt.tails[i] == nil {
		rt.heads[i] = n
	} else {
		rt.tails[i].nextQ = n
	}
	rt.tails[i] = n
	if i < rt.low || rt.count == 0 {
		rt.low = i
	}
	rt.count++
}

// dequeue takes the first node of the lowest depth waiting.
func dequeue() *node {
	for rt.heads[rt.low] == nil {
		rt.low++
	}
	n := rt.heads[rt.low]
	rt.heads[rt.low] = n.nextQ
	if n.nextQ == nil {
		rt.tails[rt.low] = nil
	}
	n.nextQ = nil
	n.flags &^= queued
	rt.count--
	return n
}

// mark marks a reader of something that changed.
func mark(obs *node) {
	if obs.flags&disposed != 0 {
		return
	}
	switch obs.kind {
	case kindEffect:
		obs.flags |= dirty
		enqueue(obs)
	case kindMemo:
		// A memo dirty already and not queued is lazy, or one whose
		// computation panicked in its turn (an error boundary took it):
		// with readers, its turn comes again, as an effect's would.
		obs.flags |= dirty
		if obs.subs != nil && obs.flags&queued == 0 {
			// Its turn computes it, and tells its readers only if its
			// value changed.
			obs.queuedVersion = obs.version
			enqueue(obs)
		}
	}
}

// notify marks the readers of memo m that have not seen its value.
func notify(m *node) {
	for l := m.subs; l != nil; l = l.nextSub {
		if l.version != m.version {
			mark(l.obs)
		}
	}
}

// refresh brings a memo up to date: it computes when a source of it
// changed since it last did, and only then.
func refresh(m *node) {
	if m.flags&disposed != 0 {
		return
	}
	if m.flags&running != 0 {
		panic("reactive: a memo reads itself")
	}
	if m.flags&dirty == 0 {
		if m.checked == rt.epoch {
			return
		}
		changed := false
		for l := m.deps; l != nil; l = l.nextDep {
			if l.src.kind == kindMemo {
				refresh(l.src)
			}
			if l.version != l.src.version {
				changed = true
				break
			}
		}
		if !changed {
			m.checked = rt.epoch
			return
		}
	}
	old := m.version
	if m.self.compute() {
		m.version++
	}
	m.checked = rt.epoch
	if m.version != old && m.subs != nil && m.flags&queued == 0 {
		// Its readers that have not read it since learn of it in its
		// turn.
		m.queuedVersion = old
		enqueue(m)
	}
}

// refreshCaught refreshes a memo in its turn of a flush, giving a panic of
// its computation to the owners that take errors (Owner.OnError), as an
// effect's.
func refreshCaught(m *node) {
	defer catch(m)
	refresh(m)
}

// changed is called after a signal's value changed.
func changed(src *node) {
	src.version++
	rt.epoch++
	for l := src.subs; l != nil; l = l.nextSub {
		mark(l.obs)
	}
	if rt.batch == 0 && rt.computing == 0 && !rt.flushing {
		flush()
	}
}

// Batch runs fn and then the effects its writes woke, once each.
func Batch(fn func()) {
	rt.batch++
	defer func() {
		rt.batch--
		if rt.batch == 0 && rt.computing == 0 {
			flush()
		}
	}()
	fn()
}

// maxReruns bounds the runs of one effect in one flush: more are effects
// that keep waking each other.
const maxReruns = 10_000

// flush runs what waits, owners before what they own, until nothing does.
// A panic in an effect leaves what still waits queued, for the next
// flush.
func flush() {
	if rt.flushing || rt.count == 0 {
		return
	}
	rt.flushing = true
	rt.flushes++
	defer func() { rt.flushing = false }()
	for rt.count > 0 {
		n := dequeue()
		if n.flags&disposed != 0 {
			continue
		}
		switch n.kind {
		case kindMemo:
			before := n.queuedVersion
			refreshCaught(n)
			if n.version != before {
				notify(n)
			}
		case kindEffect:
			if n.flags&dirty == 0 {
				continue
			}
			if n.flushID != rt.flushes {
				n.flushID, n.reruns = rt.flushes, 0
			}
			if n.reruns++; n.reruns > maxReruns {
				clearQueue()
				panic("reactive: effects keep waking each other")
			}
			n.self.compute()
		}
	}
}

// clearQueue drops what waits.
func clearQueue() {
	for rt.count > 0 {
		n := dequeue()
		n.flags &^= dirty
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
