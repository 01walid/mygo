package reactive

import "testing"

// A branch made by a watch's apply, as a Show's, is a component's body:
// a read there is reported as untracked, as at the top.
func TestUntrackedReadInsideWatchBranch(t *testing.T) {
	s := NewSignal(0)
	show := NewSignal(true)
	reports := 0
	UntrackedRead = func() { reports++ }
	defer func() { UntrackedRead = nil }()
	root(t, func() {
		NewWatch(show.Get, func(on, _ bool) {
			branch := NewOwner()
			branch.Run(func() { s.Get() })
		}, func(a, b bool) bool { return a == b })
	})
	if reports != 1 {
		t.Errorf("reads in a branch reported %d times, want 1", reports)
	}
	// Untrack still keeps it quiet.
	reports = 0
	root(t, func() { Untrack(func() int { return s.Get() }) })
	if reports != 0 {
		t.Errorf("an untracked read reported %d times, want 0", reports)
	}
}
