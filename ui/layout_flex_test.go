package ui

import (
	"math"
	"testing"

	sty "github.com/egoist/mygo/style"
)

// The tests below, from before 1.0, lay out what Chrome lays out alike:
// the sizes they want are Chrome's.

// flexIn lays out what view makes in a 600×500 column.
func flexIn(view func()) *Tester {
	return NewTester(func() {
		Column().Style(Style{Width: 600, Height: 500}).Children(view)
	}, 600, 500)
}

// wantSize checks the size of the element labeled name, to a twentieth.
func wantSize(t *testing.T, tt *Tester, name string, w, h float32) {
	t.Helper()
	r := box(t, tt, name)
	if math.Abs(float64(r.W-w)) > 0.05 || math.Abs(float64(r.H-h)) > 0.05 {
		t.Errorf("%s is %v×%v, want %v×%v", name, r.W, r.H, w, h)
	}
}

// A box is never smaller than its padding, whatever its size says.
func TestSizeNoSmallerThanPadding(t *testing.T) {
	tt := flexIn(func() {
		cellBox("in a column", Style{Width: 8, Padding: sty.Pad(0, 3, 0, 11)})
		Row().Children(func() {
			cellBox("in a row", Style{Width: 8, Padding: sty.Pad(0, 3, 0, 11)})
		})
	})
	wantSize(t, tt, "in a column", 14, 0)
	wantSize(t, tt, "in a row", 14, 0)
}

// Items shrink by their flex base sizes less their padding.
func TestShrinkByInnerBaseSize(t *testing.T) {
	tt := flexIn(func() {
		Row().Style(Style{Align: sty.Stretch, Width: 300}).Children(func() {
			cellBox("first", Style{Width: 200, MinWidth: sty.Px(0)})
			cellBox("second", Style{Width: 200, MinWidth: sty.Px(0), Padding: sty.Pad(0, 0, 0, 100)})
		})
	})
	wantSize(t, tt, "first", 133.33, 0)
	wantSize(t, tt, "second", 166.67, 0)
}

// A flex base size smaller than the padding is the padding's.
func TestBaseSizeNoSmallerThanPadding(t *testing.T) {
	tt := flexIn(func() {
		cellBox("padded", Style{Grow: 1, Height: 9, Padding: sty.Pad(14, 0, 0, 0)})
		cellBox("other", Style{Grow: 2})
	})
	wantSize(t, tt, "padded", 600, 176)
	wantSize(t, tt, "other", 600, 324)
}

// A box with nothing in it is as high as its padding at every width.
func TestLeafHeightIsItsPadding(t *testing.T) {
	width := NewSignal[float32](1)
	tt := NewTester(func() {
		Column().Style(Style{Align: sty.Start}).Children(func() {
			Box().Label("leaf").Style(func() Style { return Style{Width: sty.Px(width.Get()), Padding: sty.Pad(7)} })
		})
	}, 1200, 100)
	for _, w := range []float32{1, 10, 100, 1000} {
		width.Set(w)
		tt.Frame()
		if r := box(t, tt, "leaf"); r.H != 14 || r.W != max(w, 14) {
			t.Errorf("a box with nothing in it and a padding of 7 is %v×%v at width %v, want %v×14", r.W, r.H, w, max(w, 14))
		}
	}
}

// A row of no set height takes the height its children lay out at: a
// child's percentage height, of a height not known, is as high as its
// content.
func TestPercentHeightInRowOfContentHeight(t *testing.T) {
	tt := NewTester(func() {
		Column().Style(Style{Align: sty.Start}).Children(func() {
			Row().Label("row").Style(Style{Width: 100}).Children(func() {
				Box().Style(Style{Height: sty.Percent(50)})
			})
		})
	}, 100, 100)
	wantSize(t, tt, "row", 100, 0)
}
