package ui

import (
	"testing"

	sty "github.com/egoist/mygo/style"
)

// Across a column, Baseline lines up the left edges of the children, right
// to left too (the boxes are Chrome's).
func TestBaselineColumn(t *testing.T) {
	b, _ := boxesOf(t, func() {
		Column().Style(Style{Width: 300, Height: 100, Align: sty.Baseline}).Direction(RightToLeft).Children(func() {
			cellBox("a", Style{Width: 50, Height: 10})
			cellBox("b", Style{Width: 100, Height: 10, Margin: sty.Pad(0, 10, 0, 0)})
		})
	}, 400, 300, "a", "b")
	checkBoxes(t, b, map[string]Rect{
		"a": {190, 0, 50, 10},
		"b": {190, 10, 100, 10},
	})
}
