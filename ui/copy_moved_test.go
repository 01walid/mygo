package ui

import (
	"testing"

	"github.com/egoist/mygo/style"
)

// TestScrollFractionalDeltaHitsCopyMovedAndGradients verifies that scrolling a
// virtual List or ScrollView by fractional DIP offsets snaps paint coordinates
// to whole device pixels so clean rows — including those with linear/radial
// gradients — hit copyMoved instead of repainting their subtrees every frame.
func TestScrollFractionalDeltaHitsCopyMovedAndGradients(t *testing.T) {
	items := make([]int, 20)
	for i := range items {
		items[i] = i
	}
	grad := LinearGradient{
		Angle: 180,
		Stops: []GradientStop{
			{Color: style.RGBA(0, 0, 0, 0), At: 0},
			{Color: style.RGBA(0, 0, 0, 0.7), At: 1},
		},
	}
	tt := NewTester(func() {
		List(func() []int { return items }, func(i int) int { return i }, func(i int, _ ListRow) {
			Column().Style(style.Width(style.Fill), style.Height(100), style.Padding(8)).Children(func() {
				Box().Style(style.Width(style.Fill), style.Height(80), GradientFill(grad), style.Radius(16)).Children(func() {
					Text("Card")
				})
			})
		}).Style(style.Width(style.Fill), style.Height(style.Fill))
	}, 390, 844)
	tt.SetScale(3)
	tt.Frame()

	before := tt.Stats()
	// Scroll by a non-integer pixel delta (43.7 * 3 = 131.1 px).
	tt.Scroll(Point{X: 195, Y: 400}, 0, 43.7)
	tt.Frame()
	after := tt.Stats()
	if after.Moved <= before.Moved {
		t.Fatalf("expected fractional scroll to hit copyMoved: moved=%d painted=%d", after.Moved-before.Moved, after.Painted-before.Painted)
	}
}

func BenchmarkListScrollFractionalGradient(b *testing.B) {
	items := make([]int, 40)
	for i := range items {
		items[i] = i
	}
	grad := LinearGradient{
		Angle: 180,
		Stops: []GradientStop{
			{Color: style.RGBA(0, 0, 0, 0), At: 0},
			{Color: style.RGBA(0, 0, 0, 0.7), At: 1},
		},
	}
	tt := NewTester(func() {
		List(func() []int { return items }, func(i int) int { return i }, func(i int, _ ListRow) {
			Column().Style(style.Width(style.Fill), style.Height(120), style.Padding(8)).Children(func() {
				Box().Style(style.Width(style.Fill), style.Height(100), GradientFill(grad), style.Radius(16)).Children(func() {
					Text("Card title")
					Text("Subtitle line")
				})
			})
		}).Style(style.Width(style.Fill), style.Height(style.Fill))
	}, 390, 844)
	tt.SetScale(3)
	tt.Frame()

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		dy := float32(23.7)
		if (i/20)%2 == 1 {
			dy = -23.7
		}
		tt.Scroll(Point{X: 195, Y: 400}, 0, dy)
		tt.Frame()
	}
}
