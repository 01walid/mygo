package ui

import "testing"

// A read in the body of a Show's branch or a For's row never updates,
// as one in a component's: the Tester reports both.
func TestUntrackedReadInsideFlow(t *testing.T) {
	n := NewSignal(1)
	on := NewSignal(true)
	items := NewSignalFunc([]int{1}, nil)
	tt := NewTester(func() {
		Show(on, func() { n.Get() })
		For(items, func(int) int { return 0 }, func(int) { n.Get() })
	}, 200, 100)
	if u := tt.Untracked(); len(u) != 2 {
		t.Errorf("untracked reads: %v, want the Show's and the For's", u)
	}
}
