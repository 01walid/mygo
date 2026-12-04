package ui

import (
	"math"
	"testing"

	sty "github.com/egoist/mygo/style"
)

// flexBoxes lays out view in a window w×h and returns the boxes of the
// labeled elements.
func flexBoxes(t *testing.T, view func(), w, h float32, labels ...string) map[string]Rect {
	t.Helper()
	tt := NewTester(view, w, h)
	out := map[string]Rect{}
	for _, l := range labels {
		out[l] = box(t, tt, l)
	}
	return out
}

func TestFlexOptions(t *testing.T) {
	t.Run("gaps and align content", func(t *testing.T) {
		b := flexBoxes(t, func() {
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
		b := flexBoxes(t, func() {
			Row().Style(Style{Wrap: true, Width: 100, Height: 100, AlignContent: sty.Stretch, Align: sty.Stretch}).Children(func() {
				cellBox("a", Style{Width: 60})
				cellBox("b", Style{Width: 60})
			})
		}, 200, 200, "a", "b")
		if b["a"].H != 50 || b["b"].Y != 50 {
			t.Errorf("lines did not stretch: %v %v", b["a"], b["b"])
		}
	})
	t.Run("reverse", func(t *testing.T) {
		b := flexBoxes(t, func() {
			Column().Style(Style{Align: sty.Start}).Children(func() {
				Row().Style(Style{Reverse: true, Width: 100, Gap: 10}).Children(func() {
					cellBox("a", Style{Width: 20, Height: 10, Margin: sty.Pad(0, 5, 0, 0)})
					cellBox("b", Style{Width: 20, Height: 10})
				})
				Column().Style(Style{Reverse: true, Height: 100}).Children(func() {
					cellBox("c", Style{Width: 20, Height: 10})
					cellBox("d", Style{Width: 20, Height: 10})
				})
				Row().Style(Style{WrapReverse: true, Width: 50, Height: 40, Align: sty.Start}).Children(func() {
					cellBox("e", Style{Width: 30, Height: 10})
					cellBox("f", Style{Width: 30, Height: 10})
				})
			})
		}, 200, 300, "a", "b", "c", "d", "e", "f")
		checkBoxes(t, b, map[string]Rect{
			"a": {75, 0, 20, 10}, "b": {45, 0, 20, 10}, // from the right, a's right margin first
			"c": {0, 100, 20, 10}, "d": {0, 90, 20, 10},
			"e": {0, 140, 30, 10}, "f": {0, 130, 30, 10}, // lines from the bottom
		})
	})
	t.Run("auto margins", func(t *testing.T) {
		b := flexBoxes(t, func() {
			Column().Style(Style{Width: 200, Align: sty.Start}).Children(func() {
				cellBox("centered", Style{Width: 50, Height: 10, Margin: sty.Pad(0, sty.AutoMargin)})
				Row().Style(Style{Width: sty.Fill, Height: 40}).Children(func() {
					cellBox("left", Style{Width: 20, Height: 10})
					cellBox("right", Style{Width: 20, Height: 10, Margin: sty.Pad(sty.AutoMargin, 0, sty.AutoMargin, sty.AutoMargin)})
				})
			})
			cellBox("abs", Style{Position: sty.Absolute, Left: sty.Px(0), Right: sty.Px(0), Top: sty.Px(100), Width: 40, Height: 40,
				Margin: sty.Pad(0, sty.AutoMargin)})
		}, 200, 200, "centered", "left", "right", "abs")
		checkBoxes(t, b, map[string]Rect{"centered": {75, 0, 50, 10}, "left": {0, 25, 20, 10}, "right": {180, 25, 20, 10}, "abs": {80, 100, 40, 40}})
	})
	t.Run("relative offsets and percentages", func(t *testing.T) {
		b := flexBoxes(t, func() {
			Column().Style(Style{Align: sty.Start}).Children(func() {
				Row().Style(Style{Width: 200}).Children(func() {
					cellBox("moved", Style{Width: 20, Height: 20, Top: sty.Px(5), Left: sty.Px(3)})
					cellBox("next", Style{Width: 20, Height: 20})
					cellBox("quarter", Style{Width: sty.Percent(25), Height: 20})
					cellBox("tenth", Style{Grow: 1, MaxWidth: sty.Percent(10), Height: 20})
				})
			})
			cellBox("half", Style{Position: sty.Absolute, Left: sty.Percent(50), Top: sty.Percent(50), Width: 10, Height: 10})
		}, 200, 200, "moved", "next", "quarter", "tenth", "half")
		checkBoxes(t, b, map[string]Rect{"moved": {3, 5, 20, 20}, "next": {20, 0, 20, 20}, "quarter": {40, 0, 50, 20}, "tenth": {90, 0, 20, 20}, "half": {100, 100, 10, 10}})
	})
	t.Run("percentage limits on the main axis", func(t *testing.T) {
		// A maximum that is a percentage of the parent binds as one in
		// DIPs does.
		row := flexBoxes(t, func() {
			Row().Style(Style{Width: 400, Height: 100}).Children(func() {
				Text("supercalifragilisticexpialidocious").Label("pct").Style(Style{MaxWidth: sty.Percent(10), NoShrink: true})
				Text("supercalifragilisticexpialidocious").Label("px").Style(Style{MaxWidth: 40, NoShrink: true})
			})
		}, 400, 400, "pct", "px")
		if row["pct"].W > 40.5 {
			t.Errorf("a text limited to 10%% of a 400-wide row is %g wide, want 40 (MaxWidth 40 gives %g)", row["pct"].W, row["px"].W)
		}
		column := flexBoxes(t, func() {
			Column().Style(Style{Width: 200, Height: 400}).Children(func() {
				cellBox("pct", Style{Height: 300, MaxHeight: sty.Percent(50), NoShrink: true})
			})
		}, 200, 400, "pct")
		if column["pct"].H > 200.5 {
			t.Errorf("a box limited to 50%% of a 400-high column is %g high, want 200", column["pct"].H)
		}
	})
	t.Run("absolute in the padding box", func(t *testing.T) {
		// As in CSS, insets are measured from inside the border, whatever
		// the padding, and percentages from the padding box's size.
		b := flexBoxes(t, func() {
			Box().Style(Style{Width: 36, Height: 20, BorderWidth: 1, BorderColor: sty.RGB(0, 0, 0), Padding: sty.Pad(5)}).Children(func() {
				cellBox("start", Style{Position: sty.Absolute, Left: sty.Px(3), Top: sty.Px(3), Width: 14, Height: 14})
				cellBox("end", Style{Position: sty.Absolute, Right: sty.Px(3), Bottom: sty.Px(3), Width: 4, Height: 4})
				cellBox("half", Style{Position: sty.Absolute, Left: sty.Percent(50), Top: sty.Percent(50), Width: 2, Height: 2})
			})
		}, 200, 200, "start", "end", "half")
		checkBoxes(t, b, map[string]Rect{"start": {4, 4, 14, 14}, "end": {28, 12, 4, 4}, "half": {18, 10, 2, 2}})
	})
}

// Buttons sharing a row by Grow keep their labels on one line, whole,
// in a row wide enough for the widest of them.
func TestButtonLabelsAtIntrinsicWidth(t *testing.T) {
	labels := []string{"1911", "2011", "2111", "2211", "2012", "2011-04-17", "11", "11:30"}
	for _, family := range []string{"sans-serif", "monospace"} {
		t.Run(family, func(t *testing.T) {
			tt := NewTester(func() {
				Row().Style(Style{Gap: 2}).Children(func() {
					for _, label := range labels {
						Button(label).Style(Style{Font: family, FontSize: 12, Grow: 1, Height: 28})
					}
				})
			}, 1000, 100)
			check := func() {
				t.Helper()
				for _, label := range labels {
					id := tt.find(label)
					var tid nodeID
					for c := tt.e.n(id).first; c != 0 && tid == 0; c = tt.e.n(c).next {
						if tt.e.n(c).kind == kindText {
							tid = c
						}
					}
					if tid == 0 {
						t.Fatalf("button %q has no text", label)
					}
					l := tt.e.tcache[tid].l
					if l == nil || len(l.Lines) != 1 || l.Truncated || l.Lines[0].End != len(l.Runes) {
						t.Errorf("button label %q: %v", label, l)
					}
				}
			}
			var widest float32
			for _, label := range labels {
				widest = max(widest, box(t, tt, label).W)
			}
			width := float32(math.Ceil(float64(widest)*float64(len(labels))+2*float64(len(labels)-1))) + 1
			tt.Resize(width, 100)
			check()
			tt.Resize(width+160, 100)
			check()
		})
	}
}

func TestTextOptions(t *testing.T) {
	b := flexBoxes(t, func() {
		Column().Style(Style{Width: 60, Align: sty.Start}).Children(func() {
			Text("one\ntwo").Label("fixed").Style(Style{FixedLineHeight: 30})
			Text("a long line of words").Label("nowrap").Style(Style{NoWrap: true})
			Text("a long line of words").Label("wraps")
		})
	}, 300, 300, "fixed", "nowrap", "wraps")
	if b["fixed"].H != 60 {
		t.Errorf("two lines 30 high take %v", b["fixed"].H)
	}
	if b["nowrap"].W <= 60 || b["nowrap"].H >= b["wraps"].H {
		t.Errorf("text that does not wrap: %v, text that does: %v", b["nowrap"], b["wraps"])
	}
}
