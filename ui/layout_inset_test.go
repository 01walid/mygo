package ui

import (
	"testing"

	sty "github.com/egoist/mygo/style"
)

// An element in its parent's layout moves from where the layout put it
// with its insets, as CSS's relative positioning does, and its siblings
// stay where they are.
func TestLayoutInsetChild(t *testing.T) {
	tt := NewTester(func() {
		Column().Style(Style{Width: 200, Height: 100}).Children(func() {
			cellBox("moved", Style{Width: 40, Height: 20, NoShrink: true, Left: sty.Px(10), Top: sty.Px(5)})
			cellBox("sibling", Style{Width: 40, Height: 20, NoShrink: true})
		})
	}, 200, 100)
	checkBoxes(t, map[string]Rect{"moved": box(t, tt, "moved"), "sibling": box(t, tt, "sibling")},
		map[string]Rect{"moved": {10, 5, 40, 20}, "sibling": {0, 20, 40, 20}})

	// In a grid too, and right to left Right wins over Left.
	tt = NewTester(func() {
		Box().Style(Style{Width: 200, Columns: sty.Repeat(2, sty.Fr(1))}).Children(func() {
			cellBox("cell", Style{Height: 20, Left: sty.Px(10), Right: sty.Px(4), Bottom: sty.Percent(50)})
			cellBox("next", Style{Height: 20})
		})
	}, 200, 100)
	checkBoxes(t, map[string]Rect{"cell": box(t, tt, "cell"), "next": box(t, tt, "next")},
		map[string]Rect{"cell": {10, -10, 100, 20}, "next": {100, 0, 100, 20}})
	tt.SetDirection(RightToLeft)
	checkBoxes(t, map[string]Rect{"cell": box(t, tt, "cell"), "next": box(t, tt, "next")},
		map[string]Rect{"cell": {96, -10, 100, 20}, "next": {0, 0, 100, 20}})
}
