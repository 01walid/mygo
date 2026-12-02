package ui

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/style"
)

// Rows that scroll by whole device pixels replay what they painted,
// translated, and the frame shows the same pixels as one painted anew.
func TestScrollReplaysMovedRows(t *testing.T) {
	items := ints(10000)
	view := func(c *Context) {
		List(c, items, self, textRow).RowHeight(20)
	}
	tt := NewTester(view, 300, 400)
	tt.SetScale(2)
	before := tt.Stats()
	tt.Scroll(Point{100, 100}, 0, 30)
	d := diff(tt.Stats(), before)
	d.Moved = tt.Stats().Moved - before.Moved
	if d.Moved < 15 {
		t.Errorf("scrolling moved %d rows' paint, want the rows that stayed in view", d.Moved)
	}
	// The rows coming into view, and the ancestors.
	if d.Painted > 12 {
		t.Errorf("scrolling painted %d nodes anew", d.Painted)
	}
	got := tt.Image()

	// The same view painted anew.
	fresh := NewTester(view, 300, 400)
	fresh.SetScale(2)
	fresh.Scroll(Point{100, 100}, 0, 30)
	fresh.e.markAll(dirtyPaint)
	fresh.Frame()
	want := fresh.Image()
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Errorf("a frame replaying moved rows differs from one painted anew")
	}
}

// A row painted while partly out of view paints anew as it comes into
// it: what was left out of it is not replayed.
func TestCulledRowsPaintAnew(t *testing.T) {
	view := func(c *Context) {
		ScrollView(c).Style(Style{Height: style.Px(100)}).Children(func() {
			Box(c).Style(Style{Height: style.Px(400)}).Children(func() {
				Text(c, "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\neleven\ntwelve\nthirteen\nfourteen\nfifteen\nsixteen\nseventeen\neighteen")
			})
		})
	}
	tt := NewTester(view, 300, 400)
	tt.SetScale(2)
	tt.Scroll(Point{50, 50}, 0, 100)
	got := tt.Image()
	fresh := NewTester(view, 300, 400)
	fresh.SetScale(2)
	fresh.Scroll(Point{50, 50}, 0, 100)
	fresh.e.markAll(dirtyPaint)
	fresh.Frame()
	if !bytes.Equal(got.Pix, fresh.Image().Pix) {
		t.Errorf("a text left out of view in part was replayed")
	}
}
