package ui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
)

// liveRows is the frame-cost fixture: n rows, none virtualized, each a
// label bound to a signal of its own and a button, in a scroll view under
// a text input.
type liveRows struct {
	labels []*Signal[string]
	query  *Signal[string]
}

func newLiveRows(n int) *liveRows {
	v := &liveRows{query: NewSignal("")}
	for i := range n {
		v.labels = append(v.labels, NewSignal(fmt.Sprintf("Row %d", i)))
	}
	return v
}

func (v *liveRows) view(c *Context) {
	Column(c).Style(Style{Width: style.Fill, Height: style.Fill}).Children(func() {
		TextInput(c, v.query).Placeholder("Search")
		ScrollView(c).Children(func() {
			for _, l := range v.labels {
				Row(c).Style(Style{Gap: 8, Padding: style.Pad(4, 8)}).Children(func() {
					Text(c, l).Style(Style{Grow: 1})
					Button(c, "Open")
				})
			}
		})
	})
}

func benchRows(b *testing.B, n int, step func(t *Tester, v *liveRows, i int)) {
	v := newLiveRows(n)
	t := NewTester(v.view, 800, 600)
	before := t.Stats()
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		step(t, v, i)
	}
	d := diff(t.Stats(), before)
	per := func(n int) float64 { return float64(n) / float64(b.N) }
	b.ReportMetric(per(d.Bindings), "bindings/op")
	b.ReportMetric(per(d.Measured), "measured/op")
	b.ReportMetric(per(d.Shaped), "shaped/op")
	b.ReportMetric(per(d.Painted), "painted/op")
}

// One label of the rows changes.
func changeLabel(t *Tester, v *liveRows, i int) {
	v.labels[len(v.labels)/2].Set(fmt.Sprint("Changed ", i%2))
	t.Frame()
}

// The pointer moves from one button to another.
func crossRows(t *Tester, v *liveRows, i int) {
	t.MoveTo(Point{760, float32(46 + 36*(i%5))})
}

// A key is typed into the input.
func typeKey(t *Tester, v *liveRows, i int) {
	if i == 0 {
		t.Focus("Search")
	}
	if i%2 == 0 {
		t.Type("a")
	} else {
		t.Key(0, KeyBackspace)
	}
}

func BenchmarkRows1000Change(b *testing.B) { benchRows(b, 1000, changeLabel) }
func BenchmarkRows3000Change(b *testing.B) { benchRows(b, 3000, changeLabel) }
func BenchmarkRows3000Hover(b *testing.B)  { benchRows(b, 3000, crossRows) }
func BenchmarkRows3000Type(b *testing.B)   { benchRows(b, 3000, typeKey) }

// Making the 3,000 rows and laying out and painting their first frame.
func BenchmarkRows3000Mount(b *testing.B) {
	v := newLiveRows(3000)
	b.ReportAllocs()
	for b.Loop() {
		t := NewTester(v.view, 800, 600)
		t.e.close()
	}
}
