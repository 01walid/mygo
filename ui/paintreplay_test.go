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

// What is inside a posed element paints anew as the element changes size
// without moving, as its pose turns around its middle.
func TestPosedResizePaintsInsideAnew(t *testing.T) {
	w := NewSignal[float32](60)
	tt := NewTester(func() {
		Column().Style(Style{Width: style.Fill, Height: style.Fill, Background: gWhite, Padding: style.Pad(40), Align: style.Start}).Children(func() {
			Box().Style(func() Style {
				return Style{Width: style.Px(w.Get()), Height: 60, Background: style.RGB(30, 60, 200), Pose: style.Pose{Rotate: 30}}
			}).Children(func() {
				Box().Style(Style{Width: 20, Height: 20, Background: gRed})
			})
		})
	}, 300, 200)
	w.Set(140)
	tt.Frame()
	if d := repaintedSame(tt); d != "" {
		t.Errorf("the posed element resized, what is inside kept its old pose: %s", d)
	}
}
