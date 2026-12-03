package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// repaintedSame reports where the frame tt shows differs from the same
// state painted anew, "" for nowhere.
func repaintedSame(tt *Tester) string {
	got := tt.Image()
	tt.e.markAll(dirtyPaint)
	tt.Frame()
	return sameImage(got, tt.Image())
}

const replayLines = "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten"

// A text that a clip cut in part paints anew as the clip grows, though it
// did not move: what was left out of it is not replayed.
func TestCulledTextPaintsAnewAsItsClipGrows(t *testing.T) {
	h := NewSignal[float32](30)
	tt := NewTester(func() {
		Column().Style(Style{Width: style.Fill, Height: style.Fill, Background: gWhite, Align: style.Start}).Children(func() {
			Box().Style(func() Style { return Style{Width: style.Px(120), Height: style.Px(h.Get()), Overflow: style.Clip} }).Children(func() {
				// As high as the text, whatever the clip's height.
				Box().Style(Style{Height: style.Px(400), NoShrink: true}).Children(func() {
					Text(replayLines)
				})
			})
		})
	}, 200, 300)
	h.Set(250)
	tt.Frame()
	if d := repaintedSame(tt); d != "" {
		t.Errorf("the clip grown, the text was replayed as it was cut: %s", d)
	}
}
