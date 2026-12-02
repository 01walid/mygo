package reactive

// Selector tells many readers whether a source equals their key, waking
// only the readers whose answer changed: when the selection of a list of
// 3,000 rows moves, two rows run, not 3,000.
type Selector[K comparable] struct {
	src     Reader[K]
	current K
	entries map[K]*selectorEntry
	effect  *Effect
}

type selectorEntry struct {
	sig  *Signal[bool]
	refs int
}

// NewSelector returns a selector of src, belonging to the current owner.
func NewSelector[K comparable](src Reader[K]) *Selector[K] {
	s := &Selector[K]{src: src, entries: map[K]*selectorEntry{}}
	s.effect = NewEffect(func() {
		k := src.Get()
		if k == s.current {
			return
		}
		prev := s.current
		s.current = k
		if e := s.entries[prev]; e != nil {
			e.sig.Set(false)
		}
		if e := s.entries[k]; e != nil {
			e.sig.Set(true)
		}
	})
	s.current = src.Peek()
	return s
}

// Is reports whether the source equals k, and subscribes the running memo
// or effect to that answer alone.
func (s *Selector[K]) Is(k K) bool {
	if rt.observer == nil {
		track(nil) // reports an untracked read, as any read
		return k == s.current
	}
	e := s.entries[k]
	if e == nil {
		e = &selectorEntry{sig: NewSignal(k == s.current)}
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
