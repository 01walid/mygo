package reactive

import (
	"strconv"
	"testing"
)

// rows binds a text property of n rows to each row's own label signal, as
// the frame-cost fixture's rows are.
func rows(n int) (*Owner, []*Signal[string], *[]string) {
	labels := make([]*Signal[string], n)
	texts := make([]string, n)
	o := NewOwner()
	o.Run(func() {
		for i := range labels {
			labels[i] = NewSignal("Row " + strconv.Itoa(i))
			Bind(labels[i].Get, func(s string) { texts[i] = s })
		}
	})
	return o, labels, &texts
}

// One label of 3,000 rows changes: one binding runs.
func BenchmarkChangeOneOf3000(b *testing.B) {
	o, labels, _ := rows(3000)
	defer o.Dispose()
	words := [2]string{"a", "b"}
	start := ReadStats()
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		labels[1500].Set(words[i%2])
	}
	b.ReportMetric(float64(ReadStats().Effects-start.Effects)/float64(b.N), "effects/op")
}

// Mounting 3,000 rows, each a binding with its own owner, and disposing
// them.
func BenchmarkMountAndDispose3000(b *testing.B) {
	labels := make([]*Signal[string], 3000)
	for i := range labels {
		labels[i] = NewSignal("Row " + strconv.Itoa(i))
	}
	texts := make([]string, len(labels))
	b.ReportAllocs()
	for b.Loop() {
		o := NewOwner()
		o.Run(func() {
			for i := range labels {
				row := NewOwner()
				row.Run(func() { Bind(labels[i].Get, func(s string) { texts[i] = s }) })
			}
		})
		o.Dispose()
	}
}

// Selection read through a selector: changing it runs two rows' bindings.
func BenchmarkSelect3000(b *testing.B) {
	selected := NewSignal(0)
	marks := make([]bool, 3000)
	o := NewOwner()
	o.Run(func() {
		sel := NewSelector[int](selected)
		for i := range marks {
			Bind(func() bool { return sel.Is(i) }, func(v bool) { marks[i] = v })
		}
	})
	defer o.Dispose()
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		selected.Set(i % 3000)
	}
}
