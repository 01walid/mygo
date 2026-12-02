package reactive

// Set is a set of keys whose readers follow only what they asked about:
// Has(k) follows whether k is in it, so that adding or taking out a key
// wakes the readers of that key alone, as Selector does for one value.
// Len and Keys follow the whole set. It is the selection of a list whose
// user chooses several rows, or the items of a tree that are open.
type Set[K comparable] struct {
	keys    map[K]struct{}
	entries map[K]*selectorEntry
	// all changes whenever the set does, for Len and Keys.
	all Signal[struct{}]
}

// NewSet returns a set holding keys.
func NewSet[K comparable](keys ...K) *Set[K] {
	s := &Set[K]{keys: make(map[K]struct{}, len(keys)), entries: map[K]*selectorEntry{}}
	s.all.n = node{kind: kindSignal}
	for _, k := range keys {
		s.keys[k] = struct{}{}
	}
	return s
}

// Has reports whether k is in the set, and subscribes the running memo or
// effect to that answer alone.
func (s *Set[K]) Has(k K) bool {
	_, in := s.keys[k]
	if rt.observer == nil {
		track(nil) // reports an untracked read, as any read
		return in
	}
	e := s.entries[k]
	if e == nil {
		e = &selectorEntry{sig: NewSignal(in)}
		s.entries[k] = e
	}
	e.refs++
	OnCleanup(func() {
		if e.refs--; e.refs == 0 {
			delete(s.entries, k)
		}
	})
	return e.sig.Get()
}

// PeekHas reports whether k is in the set, subscribing nothing.
func (s *Set[K]) PeekHas(k K) bool {
	_, in := s.keys[k]
	return in
}

// Len returns how many keys the set holds, and follows the whole set.
func (s *Set[K]) Len() int {
	s.all.Get()
	return len(s.keys)
}

// PeekLen returns how many keys the set holds, subscribing nothing.
func (s *Set[K]) PeekLen() int { return len(s.keys) }

// Keys returns the keys of the set, in no order, and follows the whole
// set.
func (s *Set[K]) Keys() []K {
	s.all.Get()
	return s.PeekKeys()
}

// PeekKeys returns the keys of the set, in no order, subscribing nothing.
func (s *Set[K]) PeekKeys() []K {
	out := make([]K, 0, len(s.keys))
	for k := range s.keys {
		out = append(out, k)
	}
	return out
}

// Set puts k in the set, or takes it out, and reports whether that
// changed the set.
func (s *Set[K]) Set(k K, in bool) bool {
	if _, was := s.keys[k]; was == in {
		return false
	}
	if in {
		s.keys[k] = struct{}{}
	} else {
		delete(s.keys, k)
	}
	Batch(func() {
		if e := s.entries[k]; e != nil {
			e.sig.Set(in)
		}
		s.all.Notify()
	})
	return true
}

// Add puts k in the set.
func (s *Set[K]) Add(k K) { s.Set(k, true) }

// Delete takes k out of the set.
func (s *Set[K]) Delete(k K) { s.Set(k, false) }

// Toggle puts k in the set or takes it out.
func (s *Set[K]) Toggle(k K) {
	_, in := s.keys[k]
	s.Set(k, !in)
}

// Clear takes every key out of the set and reports whether it held any.
// It wakes the readers of the keys it held, and of the whole set.
func (s *Set[K]) Clear() bool {
	if len(s.keys) == 0 {
		return false
	}
	Batch(func() {
		for k, e := range s.entries {
			if _, in := s.keys[k]; in {
				e.sig.Set(false)
			}
		}
		clear(s.keys)
		s.all.Notify()
	})
	return true
}

// Replace makes keys the set's only keys.
func (s *Set[K]) Replace(keys ...K) {
	Batch(func() {
		next := make(map[K]struct{}, len(keys))
		for _, k := range keys {
			next[k] = struct{}{}
		}
		changed := len(next) != len(s.keys)
		for k, e := range s.entries {
			_, was := s.keys[k]
			_, in := next[k]
			if was != in {
				e.sig.Set(in)
			}
		}
		if !changed {
			for k := range next {
				if _, in := s.keys[k]; !in {
					changed = true
					break
				}
			}
		}
		s.keys = next
		if changed {
			s.all.Notify()
		}
	})
}
