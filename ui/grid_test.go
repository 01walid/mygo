package ui

import (
	"strings"
	"testing"

	sty "github.com/egoist/mygo/style"
)

func nearF(a, b float32) bool { return a-b < 0.01 && b-a < 0.01 }

func nearRect(a, b Rect) bool {
	return nearF(a.X, b.X) && nearF(a.Y, b.Y) && nearF(a.W, b.W) && nearF(a.H, b.H)
}

// boxesOf lays out view in a w×h window and returns the boxes of the
// elements labeled names.
func boxesOf(t *testing.T, view func(), w, h float32, names ...string) (map[string]Rect, *Tester) {
	t.Helper()
	tt := NewTester(view, w, h)
	b := map[string]Rect{}
	for _, n := range names {
		b[n] = box(t, tt, n)
	}
	return b, tt
}

func checkBoxes(t *testing.T, b, want map[string]Rect) {
	t.Helper()
	for k, w := range want {
		if !nearRect(b[k], w) {
			t.Errorf("%s at %v, want %v", k, b[k], w)
		}
	}
}

func cellBox(name string, st Style) { Box().Label(name).Style(st) }

func TestGrid(t *testing.T) {
	t.Run("equal columns and spans", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Style(Style{Columns: sty.Repeat(3, sty.Fr(1)), Gap: 10, Padding: sty.Pad(5), Width: 320}).Children(func() {
				cellBox("a", Style{Height: 20})
				cellBox("b", Style{Height: 40, ColumnSpan: 2})
				cellBox("c", Style{Height: 10, ColumnSpan: -1})
				cellBox("d", Style{Height: 10, ColumnStart: 3, RowStart: 3})
				cellBox("e", Style{Height: 10})
			})
		}, 400, 300, "a", "b", "c", "d", "e")
		// 310 DIPs of content and two gaps: columns of 96.67.
		col := (310 - 20) / float32(3)
		checkBoxes(t, b, map[string]Rect{
			"a": {5, 5, col, 20},
			"b": {5 + col + 10, 5, 2*col + 10, 40},
			"c": {5, 55, 310, 10},
			"d": {5 + 2*col + 20, 75, col, 10},
			"e": {5, 75, col, 10},
		})
	})
	t.Run("tracks", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Style(Style{Columns: sty.Tracks(sty.Fixed(100), sty.FitContent(), sty.Fr(1), sty.Fr(2)), GapX: 10, Width: 500}).Children(func() {
				cellBox("a", Style{Height: 10})
				cellBox("b", Style{Width: 60, Height: 10})
				cellBox("c", Style{Height: 10})
				cellBox("d", Style{Height: 10})
			})
		}, 600, 100, "a", "b", "c", "d")
		// 500 - 100 - 60 - 30 of gaps leaves 310 for 3fr.
		checkBoxes(t, b, map[string]Rect{"a": {0, 0, 100, 10}, "b": {110, 0, 60, 10}, "c": {180, 0, 310.0 / 3, 10}, "d": {190 + 310.0/3, 0, 620.0 / 3, 10}})
	})
	t.Run("alignment in cells", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Style(Style{Columns: sty.Repeat(2, sty.Fr(1)), Rows: sty.Tracks(sty.Fixed(50)), Width: 200, JustifyItems: sty.Center, Align: sty.End}).Children(func() {
				cellBox("a", Style{Width: 20, Height: 10})
				cellBox("b", Style{Width: 20, Height: 10, JustifySelf: sty.Start, AlignSelf: sty.Start})
			})
		}, 300, 200, "a", "b")
		checkBoxes(t, b, map[string]Rect{"a": {40, 40, 20, 10}, "b": {100, 0, 20, 10}})
	})
	t.Run("fit content and stretch", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Row().Style(Style{Align: sty.Start}).Children(func() {
				Box().Label("grid").Style(Style{Columns: sty.Tracks(sty.FitContent(), sty.FitContent())}).Children(func() {
					cellBox("a", Style{Width: 30, Height: 10})
					cellBox("b", Style{Width: 50, Height: 10})
				})
			})
			Box().Style(Style{Columns: sty.Tracks(sty.FitContent(), sty.FitContent()), Width: 200}).Children(func() {
				cellBox("c", Style{Height: 10, MinWidth: 30})
				cellBox("d", Style{Height: 10, MinWidth: 50})
			})
		}, 300, 200, "grid", "a", "b", "c", "d")
		if b["grid"].W != 80 || b["b"].X != 30 {
			t.Errorf("a grid of tracks fitting their content is %v wide, with b at %v", b["grid"], b["b"])
		}
		// The room left stretches the tracks.
		if b["c"].W != 90 || b["d"].W != 110 {
			t.Errorf("tracks did not stretch: %v %v", b["c"], b["d"])
		}
	})
	t.Run("rows grow with content", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Column().Children(func() {
				Box().Label("grid").Style(Style{Columns: sty.Repeat(2, sty.Fr(1)), GapY: 4}).Children(func() {
					Text("one").Label("one")
					Text(strings.Repeat("word ", 30))
					cellBox("x", Style{Height: 25})
				})
			})
		}, 200, 400, "grid", "x", "one")
		if b["x"].Y <= b["one"].Y+b["one"].H || b["grid"].H != b["x"].Y+25-b["grid"].Y {
			t.Errorf("rows did not take the wrapped text's height: grid %v, x %v", b["grid"], b["x"])
		}
	})
	t.Run("justify and align content", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Style(Style{Columns: sty.Repeat(2, sty.Fixed(40)), Rows: sty.Repeat(2, sty.Fixed(20)), Width: 200, Height: 100,
				Justify: sty.SpaceBetween, AlignContent: sty.Center}).Children(func() {
				cellBox("a", Style{})
				cellBox("b", Style{})
				cellBox("c", Style{})
			})
		}, 300, 200, "a", "b", "c")
		checkBoxes(t, b, map[string]Rect{"a": {0, 30, 40, 20}, "b": {160, 30, 40, 20}, "c": {0, 50, 40, 20}})
	})
	t.Run("absolute children and scrolling", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Label("g").Style(Style{Columns: sty.Repeat(2, sty.Fr(1)), Width: 100, Height: 50, Overflow: sty.Scroll}).Children(func() {
				cellBox("a", Style{Height: 40})
				cellBox("b", Style{Height: 40})
				cellBox("c", Style{Height: 40})
				cellBox("abs", Style{Position: sty.Absolute, Right: sty.Px(0), Top: sty.Px(0), Width: 10, Height: 10})
			})
		}, 300, 200, "a", "c", "abs")
		checkBoxes(t, b, map[string]Rect{"a": {0, 0, 50, 40}, "c": {0, 40, 50, 40}, "abs": {90, 0, 10, 10}})
	})
}

// Tracks with a minimum, as CSS's minmax(120px, 1fr) and minmax(auto, 1fr):
// an Fr track whose share would be less than its minimum keeps its
// minimum, the other Fr tracks share the rest, and the grid overflows.
func TestGridTrackMinimums(t *testing.T) {
	t.Run("a floor on an fr", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Label("g").Style(Style{Columns: sty.Tracks(sty.Fr(1).Min(120), sty.Fixed(150)), Width: 200}).Children(func() {
				cellBox("a", Style{Height: 10})
				cellBox("b", Style{Height: 10})
			})
			Box().Style(Style{Columns: sty.Tracks(sty.Fr(1).Min(120), sty.Fixed(150)), Width: 400}).Children(func() {
				cellBox("c", Style{Height: 10})
				cellBox("d", Style{Height: 10})
			})
		}, 500, 100, "g", "a", "b", "c", "d")
		// The grid keeps its width, and its tracks overflow it.
		checkBoxes(t, b, map[string]Rect{"g": {0, 0, 200, 10}, "a": {0, 0, 120, 10}, "b": {120, 0, 150, 10}, "c": {0, 10, 250, 10}, "d": {250, 10, 150, 10}})
	})
	t.Run("the rest redistributed", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Style(Style{Columns: sty.Tracks(sty.Fr(1).Min(150), sty.Fr(1), sty.Fr(2)), Width: 300}).Children(func() {
				cellBox("a", Style{Height: 10})
				cellBox("b", Style{Height: 10})
				cellBox("c", Style{Height: 10})
			})
			// 80 each, then 70 once the first is set aside, which sets
			// the second aside too: 60 for the last.
			Box().Style(Style{Columns: sty.Tracks(sty.Fr(1).Min(100), sty.Fr(1).Min(80), sty.Fr(1)), Width: 240}).Children(func() {
				cellBox("d", Style{Height: 10})
				cellBox("e", Style{Height: 10})
				cellBox("f", Style{Height: 10})
			})
		}, 500, 100, "a", "b", "c", "d", "e", "f")
		checkBoxes(t, b, map[string]Rect{
			"a": {0, 0, 150, 10}, "b": {150, 0, 50, 10}, "c": {200, 0, 100, 10},
			"d": {0, 10, 100, 10}, "e": {100, 10, 80, 10}, "f": {180, 10, 60, 10},
		})
	})
	t.Run("the automatic minimum", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Style(Style{Columns: sty.Tracks(sty.Fr(1).MinContent(), sty.Fr(1).MinContent()), Width: 200}).Children(func() {
				cellBox("a", Style{MinWidth: 160, Height: 10})
				cellBox("b", Style{Height: 10})
			})
			// Fr keeps its minimum of 0.
			Box().Style(Style{Columns: sty.Repeat(2, sty.Fr(1)), Width: 200}).Children(func() {
				cellBox("c", Style{MinWidth: 160, Height: 10})
				cellBox("d", Style{Height: 10})
			})
		}, 500, 100, "a", "b", "c", "d")
		checkBoxes(t, b, map[string]Rect{"a": {0, 0, 160, 10}, "b": {160, 0, 40, 10}, "c": {0, 10, 160, 10}, "d": {100, 10, 100, 10}})
	})
	t.Run("items spanning tracks", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Style(Style{Columns: sty.Tracks(sty.Fr(1).MinContent(), sty.Fr(3).MinContent()), GapX: 20, Width: 100}).Children(func() {
				cellBox("wide", Style{MinWidth: 220, Height: 10, ColumnSpan: 2})
				cellBox("a", Style{Height: 10})
				cellBox("b", Style{Height: 10})
			})
		}, 500, 100, "a", "b")
		// 200 beside the gap, shared 1 to 3.
		checkBoxes(t, b, map[string]Rect{"a": {0, 10, 50, 10}, "b": {70, 10, 150, 10}})
	})
	t.Run("rows", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Row().Style(Style{Align: sty.Start}).Children(func() {
				Box().Style(Style{Columns: sty.Repeat(1, sty.Fr(1)), Rows: sty.Tracks(sty.Fr(1).Min(70), sty.Fr(1)), Height: 100, Width: 50}).Children(func() {
					cellBox("a", Style{})
					cellBox("b", Style{})
				})
				Box().Style(Style{Columns: sty.Repeat(1, sty.Fr(1)), Rows: sty.Tracks(sty.Fr(1).MinContent(), sty.Fr(1).MinContent()), Height: 100, Width: 50, Align: sty.Start}).Children(func() {
					cellBox("c", Style{Height: 80})
					cellBox("d", Style{Height: 10})
				})
			})
		}, 500, 200, "a", "b", "c", "d")
		checkBoxes(t, b, map[string]Rect{"a": {0, 0, 50, 70}, "b": {0, 70, 50, 30}, "c": {50, 0, 50, 80}, "d": {50, 80, 50, 10}})
	})
	t.Run("the room a row gives", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Row().Style(Style{Align: sty.Start, Width: 300}).Children(func() {
				// Fr tracks share the room the row gives the grid, as a
				// child of Width Fill takes it.
				Box().Label("g").Style(Style{Columns: sty.Tracks(sty.Fr(1).Min(100), sty.Fr(1))}).Children(func() {
					cellBox("a", Style{Height: 10})
					cellBox("b", Style{Height: 10})
				})
			})
		}, 500, 100, "g", "a", "b")
		checkBoxes(t, b, map[string]Rect{"g": {0, 0, 300, 10}, "a": {0, 0, 150, 10}, "b": {150, 0, 150, 10}})
	})
}

// Percentages of a grid's children are of their cells, and count as
// automatic sizes while the tracks are sized.
func TestGridPercentages(t *testing.T) {
	t.Run("fill width", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Style(Style{Columns: sty.Repeat(2, sty.Fr(1)), Gap: 12}).Children(func() {
				Box().Label("a").Style(Style{Width: sty.Fill, Padding: sty.Pad(12)}).Children(func() { Text("card-a") })
				Box().Label("b").Style(Style{Padding: sty.Pad(12)}).Children(func() { Text("card-b") })
			})
		}, 600, 400, "a", "b")
		// Two columns of 294 and a gap of 12.
		if a, bb := b["a"], b["b"]; !nearF(a.X, 0) || !nearF(a.W, 294) || !nearF(bb.X, 306) || !nearF(bb.W, 294) {
			t.Errorf("a at %v and b at %v, want both 294 wide, b at 306", a, bb)
		}
	})
	t.Run("fill height in definite rows", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Style(Style{Columns: sty.Repeat(2, sty.Fr(1)), Rows: sty.Repeat(2, sty.Fixed(100)), GapY: 10, Height: 300, Align: sty.Start}).Children(func() {
				cellBox("a", Style{Height: sty.Fill})
				cellBox("b", Style{Height: sty.Percent(50)})
				cellBox("c", Style{Height: 10})
			})
		}, 400, 400, "a", "b", "c")
		checkBoxes(t, b, map[string]Rect{"a": {0, 0, 200, 100}, "b": {200, 0, 200, 50}, "c": {0, 110, 200, 10}})
	})
	t.Run("fill height in rows fitting their content", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Style(Style{Columns: sty.Repeat(1, sty.Fr(1)), Height: 300}).Children(func() {
				Box().Label("a").Style(Style{Height: sty.Fill}).Children(func() { Box().Style(Style{Height: 40}) })
				cellBox("b", Style{Height: 20})
			})
		}, 400, 400, "a", "b")
		// Rows of 40 and 20 share the 240 DIPs left: a fills its row, not
		// the grid.
		checkBoxes(t, b, map[string]Rect{"a": {0, 0, 400, 160}, "b": {0, 160, 400, 20}})
	})
	t.Run("in columns fitting their content", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Box().Style(Style{Columns: sty.Tracks(sty.FitContent(), sty.FitContent(), sty.Fr(1)), Width: 400}).Children(func() {
				Box().Label("a").Style(Style{Width: sty.Fill, Height: 10}).Children(func() { Box().Style(Style{Width: 80}) })
				Box().Label("b").Style(Style{Width: sty.Percent(50), Height: 10}).Children(func() { Box().Style(Style{Width: 60}) })
				cellBox("c", Style{Height: 10})
			})
		}, 500, 100, "a", "b", "c")
		// The columns fit the content, 80 and 60; the percentages are of
		// them.
		checkBoxes(t, b, map[string]Rect{"a": {0, 0, 80, 10}, "b": {80, 0, 30, 10}, "c": {140, 0, 260, 10}})
	})
}

func TestFlexWrap(t *testing.T) {
	t.Run("gaps and align content", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Row().Style(Style{Wrap: true, Width: 100, Height: 100, GapX: 10, GapY: 6, AlignContent: sty.Center, Align: sty.Start}).Children(func() {
				cellBox("a", Style{Width: 40, Height: 10})
				cellBox("b", Style{Width: 40, Height: 10})
				cellBox("c", Style{Width: 40, Height: 10})
			})
		}, 200, 200, "a", "b", "c")
		// Two lines of 10 and a gap of 6: 74 left, 37 above.
		checkBoxes(t, b, map[string]Rect{"a": {0, 37, 40, 10}, "b": {50, 37, 40, 10}, "c": {0, 53, 40, 10}})
	})
	t.Run("stretched lines", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Row().Style(Style{Wrap: true, Width: 100, Height: 100, AlignContent: sty.Stretch, Align: sty.Stretch}).Children(func() {
				cellBox("a", Style{Width: 60})
				cellBox("b", Style{Width: 60})
			})
		}, 200, 200, "a", "b")
		if b["a"].H != 50 || b["b"].Y != 50 {
			t.Errorf("lines did not stretch: %v %v", b["a"], b["b"])
		}
	})
	t.Run("lines as high as their highest, the container as its lines", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Column().Style(Style{Align: sty.Start}).Children(func() {
				Row().Label("r").Style(Style{Wrap: true, Width: 100, Gap: 4, Align: sty.Center}).Children(func() {
					cellBox("a", Style{Width: 40, Height: 10})
					cellBox("b", Style{Width: 40, Height: 20})
					cellBox("c", Style{Width: 70, Height: 10})
					cellBox("d", Style{Grow: 1, Height: 10})
				})
			})
		}, 200, 200, "r", "a", "b", "c", "d")
		// a and b on a line 20 high, c and d (grown to the rest) below.
		checkBoxes(t, b, map[string]Rect{"r": {0, 0, 100, 34}, "a": {0, 5, 40, 10}, "b": {44, 0, 40, 20}, "c": {0, 24, 70, 10}, "d": {74, 24, 26, 10}})
	})
	t.Run("a wrapping column", func(t *testing.T) {
		b, _ := boxesOf(t, func() {
			Column().Style(Style{Wrap: true, Height: 50, Width: 200, GapX: 8, Align: sty.Start}).Children(func() {
				cellBox("a", Style{Width: 30, Height: 30})
				cellBox("b", Style{Width: 40, Height: 30})
			})
		}, 300, 200, "a", "b")
		checkBoxes(t, b, map[string]Rect{"a": {0, 0, 30, 30}, "b": {38, 0, 40, 30}})
	})
}

// A change in a grid lays out what it must: the grid and the cell that
// changed, measuring that cell alone, its siblings keeping what they
// measured, unless the change moves the tracks.
func TestGridRelaysOutOnlyWhatChanged(t *testing.T) {
	label, fit := NewSignal("one"), NewSignal("one")
	tt := NewTester(func() {
		Box().Style(Style{Columns: sty.Repeat(2, sty.Fr(1)), Gap: 8, Width: 300}).Children(func() {
			for i := range 20 {
				if i == 4 {
					Text(label)
				} else {
					Text("cell")
				}
			}
		})
		Box().Style(Style{Columns: sty.Tracks(sty.FitContent(), sty.Fr(1)), Gap: 8, Width: 300}).Children(func() {
			for i := range 20 {
				if i == 4 {
					Text(fit)
				} else {
					Text("cell")
				}
			}
		})
		Text("outside")
	}, 400, 400)
	before := tt.Stats()
	label.Set("two words")
	tt.Frame()
	d := diff(tt.Stats(), before)
	// The text, and the grid and the root around it.
	if d.Measured > 3 || d.Shaped > 1 || d.Bindings != 1 {
		t.Errorf("a cell's change measured %d nodes, shaped %d texts, ran %d bindings", d.Measured, d.Shaped, d.Bindings)
	}
	// A column fitting its content changes width: its cells and those
	// beside them are measured at their new widths, those of the other
	// grid not.
	before = tt.Stats()
	fit.Set("several more words")
	tt.Frame()
	if d := diff(tt.Stats(), before); d.Measured > 23 || d.Shaped > 2 {
		t.Errorf("a column's new width measured %d nodes, shaped %d texts", d.Measured, d.Shaped)
	}
	// Idle: nothing lays out.
	before = tt.Stats()
	tt.Frame()
	if d := diff(tt.Stats(), before); d.Measured != 0 || d.Arranged != 0 {
		t.Errorf("an idle frame measured %d, arranged %d", d.Measured, d.Arranged)
	}
	tt.Untracked()
}

// Chips wrapping in a row lay out anew only the row when one is added.
func TestWrapAddsALine(t *testing.T) {
	n := NewSignal(3)
	tt := NewTester(func() {
		Row().Label("chips").Style(Style{Wrap: true, Width: 100, Gap: 4}).Children(func() {
			For(func() []int {
				out := make([]int, n.Get())
				for i := range out {
					out[i] = i
				}
				return out
			}, func(i int) int { return i }, func(i int) {
				Box().Style(Style{Width: 30, Height: 20})
			})
		})
	}, 300, 300)
	if r := box(t, tt, "chips"); r.H != 20 {
		t.Fatalf("three chips of 30 in 100 take %v", r)
	}
	n.Set(4)
	tt.Frame()
	if r := box(t, tt, "chips"); r.H != 44 {
		t.Errorf("four chips of 30 in 100 take %v, want two lines", r)
	}
}

// The same tracks make the same TrackList, so that a style made again with
// them is the same style.
func TestTrackListsCompare(t *testing.T) {
	if sty.Tracks(sty.Fr(1), sty.Fr(1)) != sty.Repeat(2, sty.Fr(1)) || sty.Tracks(sty.Fixed(10)) == sty.Tracks(sty.Fixed(11)) {
		t.Error("track lists do not compare by their tracks")
	}
	if (Style{Columns: sty.Repeat(3, sty.Fr(1).Min(20))}) != (Style{Columns: sty.Repeat(3, sty.Fr(1).Min(20))}) {
		t.Error("styles with the same tracks differ")
	}
}

// In a grid, the items of a row aligned by their baselines line them up,
// and the row is as high as that takes; elements without text line up
// their bottoms, below their top margins.
func TestGridBaseline(t *testing.T) {
	b, _ := boxesOf(t, func() {
		Column().Style(Style{Align: sty.Start}).Children(func() {
			Box().Label("grid").Style(Style{Columns: sty.Tracks(sty.Fixed(100), sty.Fixed(100)), Align: sty.Baseline}).Children(func() {
				cellBox("a", Style{Height: 20, Margin: sty.Pad(5, 0, 0, 0)})
				cellBox("b", Style{Height: 50})
				cellBox("c", Style{Height: 10})
				cellBox("d", Style{Height: 30, Margin: sty.Pad(0, 0, 4, 0), AlignSelf: sty.Start})
			})
			Box().Label("fixed").Style(Style{Columns: sty.Tracks(sty.Fixed(100), sty.Fixed(100)), Rows: sty.Tracks(sty.Fixed(200)), Align: sty.Baseline}).Children(func() {
				cellBox("e", Style{Height: 20})
				cellBox("f", Style{Height: 50, Margin: sty.Pad(3, 0, 0, 0)})
			})
		})
	}, 400, 600, "grid", "a", "b", "c", "d", "fixed", "e", "f")
	checkBoxes(t, b, map[string]Rect{
		"grid":  {0, 0, 200, 84},
		"a":     {0, 30, 100, 20},
		"b":     {100, 0, 100, 50},
		"c":     {0, 50, 100, 10},
		"d":     {100, 50, 100, 30},
		"fixed": {0, 84, 200, 200},
		"e":     {0, 84 + 33, 100, 20},
		"f":     {100, 84 + 3, 100, 50},
	})
}

// Texts of different sizes in a grid's row line up their first lines.
func TestGridBaselineText(t *testing.T) {
	tt := NewTester(func() {
		Box().Style(Style{Columns: sty.Tracks(sty.FitContent(), sty.FitContent()), Align: sty.Baseline}).Children(func() {
			Text("Big").Style(Style{FontSize: 40})
			Text("small").Style(Style{FontSize: 12, Margin: sty.Pad(2, 0, 0, 0)})
		})
	}, 400, 200)
	big, small := tt.find("Big"), tt.find("small")
	bb, _ := tt.e.baselineOf(big)
	sb, _ := tt.e.baselineOf(small)
	if by, sy := tt.e.absRect(big).Y+bb, tt.e.absRect(small).Y+sb; !nearF(by, sy) {
		t.Errorf("baselines at %v and %v", by, sy)
	}
}

// The margins of a grid's children keep them from their cells' edges,
// count in the tracks fitting their content, and, automatic, take the
// room left in the cell, as CSS's; right to left, they mirror.
func TestGridMargins(t *testing.T) {
	view := func(rtl bool) func() {
		return func() {
			g := Box().Label("grid").Style(Style{Columns: sty.Tracks(sty.Fixed(100), sty.FitContent()), Rows: sty.Repeat(2, sty.Fixed(60)), Width: 300, Justify: sty.Start})
			if rtl {
				g.Direction(RightToLeft)
			}
			g.Children(func() {
				cellBox("stretched", Style{Margin: sty.Pad(5, 10, 15, 20)})
				cellBox("fit", Style{Width: 50, Height: 10, Margin: sty.Pad(0, 7, 0, 3)})
				cellBox("centered", Style{Width: 40, Height: 20, Margin: sty.Pad(sty.AutoMargin)})
				cellBox("end", Style{Width: 40, Height: 20, Margin: sty.Pad(0, 0, 0, sty.AutoMargin)})
			})
		}
	}
	b, _ := boxesOf(t, view(false), 400, 300, "stretched", "fit", "centered", "end")
	checkBoxes(t, b, map[string]Rect{
		// 100 less 20 and 10 across, 60 less 5 and 15 down.
		"stretched": {20, 5, 70, 40},
		// The second column is 60 wide: its box and margins.
		"fit":      {103, 0, 50, 10},
		"centered": {30, 80, 40, 20},
		"end":      {100 + 20, 60, 40, 20},
	})
	// Right to left, the first column is at the right of the 300 DIPs,
	// the second, 60 wide, beside it; the margins stay on their sides.
	b, _ = boxesOf(t, view(true), 400, 300, "stretched", "fit", "centered", "end")
	checkBoxes(t, b, map[string]Rect{
		"stretched": {200 + 20, 5, 70, 40},
		"fit":       {140 + 3, 0, 50, 10},
		"centered":  {200 + 30, 80, 40, 20},
		"end":       {140 + 20, 60, 40, 20},
	})
}
