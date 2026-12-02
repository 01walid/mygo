package main

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// mode is what the window does, boxes how many boxes heavy draws, and
// offset where drag moved its box.
var (
	mode   string
	boxes  int
	offset = ui.NewSignal(ui.Point{})
)

var (
	fill    = ui.Style{Width: style.Fill, Height: style.Fill}
	padded  = ui.Style{Width: style.Fill, Height: style.Fill, Padding: style.Pad(16)}
	area    = ui.Style{Grow: 1, Height: style.Px(0)}
	row     = ui.Style{Direction: style.Horizontal, Gap: 8, Padding: style.Pad(4)}
	grow    = ui.Style{Grow: 1}
	muted   = ui.Style{TextColor: style.Palette.TextMuted}
	box     = ui.Style{Position: style.Absolute, Width: 80, Height: 80, Background: style.Palette.Accent, Cursor: style.CursorGrab}
	heights = [3]ui.Style{row.With(ui.Style{Height: 28}), row.With(ui.Style{Height: 36}), row.With(ui.Style{Height: 44})}
)

// rows are the list's items, a million of them.
var rows = func() []int {
	r := make([]int, 1_000_000)
	for i := range r {
		r[i] = i
	}
	return r
}()

func view(c *ui.Context) {
	switch mode {
	case "type":
		text := ui.NewSignal(strings.Repeat("The quick brown fox jumps over the lazy dog. ", 40))
		ui.Column(c).Style(padded).Children(func() {
			ui.TextArea(c, text).Label("Text").Style(area).Focus()
		})
	case "scroll":
		ui.List(c, rows, func(i int) int { return i }, func(c *ui.Context, i int, _ ui.ListRow) {
			ui.Row(c).Style(heights[i%3]).Children(func() {
				ui.Textf(c, "Row %d", i).Style(grow)
				ui.Text(c, "detail").Style(muted)
			})
		}).Label("Rows").Style(grow)
	case "anim":
		ui.Box(c).Style(fill).Draw(func(p *ui.Painter, r ui.Rect) {
			// A box crossing the window every second, a frame each refresh.
			x := float32(p.Now().UnixNano()%1e9) / 1e9 * (r.W - 80)
			p.Fill(ui.Rect{X: r.X + x, Y: r.Y + 100, W: 80, H: 80}, p.Theme().Accent, 8)
			p.AnimationFrame()
		})
	case "heavy":
		ui.Box(c).Style(fill).Draw(func(p *ui.Painter, r ui.Rect) {
			// The same with large boxes casting wide shadows, which keep
			// the GPU busy several milliseconds a frame.
			t := float32(p.Now().UnixNano()%1e9) / 1e9
			for i := range boxes {
				x := float32(i%20)*36 + t*80
				y := float32(i/20)*50 + 20
				p.Shadow(ui.Rect{X: r.X + x, Y: r.Y + y, W: 160, H: 120}, 16, 0, 8, 48, 0, style.RGBA(0, 0, 0, 0.3))
				p.Fill(ui.Rect{X: r.X + x, Y: r.Y + y, W: 160, H: 120}, p.Theme().Accent, 16)
			}
			p.AnimationFrame()
		})
	case "drag":
		// The box follows the pointer that presses it by its pose, which
		// moves what it paints without laying anything out.
		var from, at ui.Point
		ui.Box(c).Style(fill).Children(func() {
			ui.Column(c).Style(fill).Children(func() {
				for i := range 30 {
					ui.Textf(c, "Row %d of the content under the box", i)
				}
			})
			ui.Box(c).Label("Box").Style(func() ui.Style {
				o := offset.Get()
				return box.With(ui.Style{Pose: style.Pose{X: o.X, Y: o.Y}})
			}).OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					from, at = ev.Window, offset.Peek()
				case ui.PointerMove:
					offset.Set(ui.Point{X: at.X + ev.Window.X - from.X, Y: at.Y + ev.Window.Y - from.Y})
				}
			})
		})
	}
}
