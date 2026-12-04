package ui

import (
	"math"
	"testing"

	sty "github.com/egoist/mygo/style"
)

// baselineAt returns how far below the window's top el's first baseline
// is.
func baselineAt(t *testing.T, tt *Tester, el Element) float32 {
	t.Helper()
	b, ok := tt.e.baselineOf(el.node())
	if !ok {
		t.Fatalf("%v has no baseline", el.node())
	}
	return tt.e.absRect(el.node()).Y + b
}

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

// An invisible child keeps its room and gives its box a baseline, as
// CSS's visibility: hidden does, while a hidden one, as display: none,
// gives none.
func TestBaselineInvisible(t *testing.T) {
	var price, sizer, shown Element
	tt := NewTester(func() {
		Row().Style(Style{Align: sty.Baseline, Gap: 4}).Children(func() {
			price = Text("$42").Style(Style{FontSize: 40})
			Box().Children(func() {
				sizer = Text("88:88").Style(Style{FontSize: 13, Invisible: true})
				Text("12:34").Style(Style{FontSize: 13, Position: sty.Absolute})
			})
			Box().Children(func() {
				Text("gone").Style(Style{FontSize: 30}).Hidden(true)
				shown = Text("here").Style(Style{FontSize: 11})
			})
		})
	}, 400, 300)
	want := baselineAt(t, tt, price)
	for name, el := range map[string]Element{"invisible": sizer, "shown": shown} {
		if b := baselineAt(t, tt, el); math.Abs(float64(b-want)) > 0.01 {
			t.Errorf("the %s text's baseline is at %v, want %v", name, b, want)
		}
	}
}

// A check box or a radio button with a label lines up the label's
// baseline, not the bottom of its box, and one without a label keeps the
// bottom of its box.
func TestBaselineCheckboxLabel(t *testing.T) {
	for _, name := range []string{"check box", "radio button"} {
		t.Run(name, func(t *testing.T) {
			checked := NewSignal(false)
			choice := NewSignal(0)
			var text, plain Element
			tt := NewTester(func() {
				Row().Style(Style{Align: sty.Baseline, Gap: 6}).Children(func() {
					text = Text("M").Style(Style{FontSize: 12})
					if name == "check box" {
						Checkbox(checked, "Viewed").Style(Style{FontSize: 12})
						plain = Checkbox(checked, "").Label("plain")
					} else {
						Radio(choice, 1, "Viewed").Style(Style{FontSize: 12})
						plain = Radio(choice, 2, "").Label("plain")
					}
				})
			}, 300, 60)
			m := textBox(tt, "M")
			v := textBox(tt, "Viewed")
			if math.Abs(float64(m.Y-v.Y)) > 0.01 {
				t.Errorf("the %s's label is at %v, want %v, the text's", name, v.Y, m.Y)
			}
			mb := baselineAt(t, tt, text)
			pr := tt.e.absRect(plain.node())
			if bottom := pr.Y + pr.H; math.Abs(float64(bottom-mb)) > 0.01 {
				t.Errorf("the %s without a label ends at %v, want the baseline %v", name, bottom, mb)
			}
		})
	}
}
