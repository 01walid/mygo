package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// A list as high as its rows, in a box as high as what it holds, takes
// their height once it measured them, in its first frame, and follows
// them as they grow and shrink.
func TestListAsHighAsItsRows(t *testing.T) {
	last := NewSignal[float32](44)
	var l *ListElement[int, int]
	tt := NewTester(func() {
		Column().Style(Style{Height: style.Fill}).Children(func() {
			Box().Children(func() {
				l = List(ints(3), self, func(i int, r ListRow) {
					Box().Style(func() Style {
						h := float32(44)
						if i == 2 {
							h = last.Get()
						}
						return Style{Height: style.Px(h)}
					}).Children(func() { Textf("Message %d", i) })
				}).Style(laFlat).Style(Style{Gap: 8}).RowStyle(laFlat)
			})
		})
	}, 300, 400)
	for _, h := range []float32{44, 100, 60} {
		last.Set(h)
		tt.Frame()
		if got, want := l.Bounds().H, 44*2+h+16; got != want {
			t.Errorf("the last row %v high: the list is %v high, want %v", h, got, want)
		}
		if first, _ := l.Visible(); first != 0 {
			t.Errorf("the last row %v high: the list shows from row %d", h, first)
		}
	}
}
