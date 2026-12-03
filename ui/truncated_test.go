package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// Truncated reports the last layout's cut of an element's text: true
// while MaxLines or NoWrap cut it, false once it fits.
func TestTruncatedCuts(t *testing.T) {
	long := strings.Repeat("A long name that does not fit ", 4)
	for _, tc := range []struct {
		name string
		cut  Style
	}{
		{"MaxLines", Style{MaxLines: 1}},
		{"MaxLines(2)", Style{MaxLines: 2}},
		{"NoWrap", Style{NoWrap: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			width := NewSignal(float32(120))
			var cut, fits, plain, empty Reader[bool]
			tt := NewTester(func() {
				Column().Style(Style{Align: style.Start, Overflow: style.Clip}).Children(func() {
					w := func(st Style) func() Style {
						return func() Style { st.Width = style.Px(width.Get()); return st }
					}
					cut = Text(long).Style(w(tc.cut)).Truncated()
					fits = Text("Short").Style(w(tc.cut)).Truncated()
					plain = Text(long).Style(w(Style{})).Truncated()
					empty = Column().Style(w(Style{})).Truncated()
				})
			}, 400, 300)
			if !cut.Peek() {
				t.Fatal("cut text is not Truncated")
			}
			if fits.Peek() || plain.Peek() || empty.Peek() {
				t.Fatalf("fits %v, plain %v, empty %v; want false", fits.Peek(), plain.Peek(), empty.Peek())
			}
			width.Set(2000)
			tt.Frame()
			if cut.Peek() {
				t.Fatal("text that fits at its new width is still Truncated")
			}
			width.Set(120)
			tt.Frame()
			if !cut.Peek() {
				t.Fatal("text narrowed again is not Truncated")
			}
		})
	}
}

// An element without text of its own reports the text cut inside it, as
// a button's label, and not that of a sibling or of hidden text.
func TestTruncatedInside(t *testing.T) {
	label := "Export everything to a folder"
	var narrow, wide, row, sibling, hidden Reader[bool]
	NewTester(func() {
		Column().Style(Style{Gap: 8, Align: style.Start}).Children(func() {
			narrow = Button(label).Style(Style{Width: 60, NoWrap: true, Overflow: style.Clip}).Truncated()
			wide = Button(label).Style(Style{NoWrap: true}).Truncated()
			row = Row().Children(func() {
				Row().Style(Style{Width: 50, Overflow: style.Clip}).Children(func() {
					Text(label).Style(Style{NoWrap: true, MinWidth: 0})
				})
			}).Truncated()
			sibling = Text("OK").Truncated()
			hidden = Row().Style(Style{Width: 50}).Children(func() {
				Text(label).Style(Style{NoWrap: true}).Hidden(true)
			}).Truncated()
		})
	}, 400, 300)
	if !narrow.Peek() {
		t.Error("a button whose label is cut is not Truncated")
	}
	if wide.Peek() || sibling.Peek() || hidden.Peek() {
		t.Errorf("wide %v, sibling %v, hidden %v; want false", wide.Peek(), sibling.Peek(), hidden.Peek())
	}
	if !row.Peek() {
		t.Error("text cut two levels down does not make the row Truncated")
	}
}

// TooltipTruncated shows the text whole by the element only while it is
// cut.
func TestTooltipTruncated(t *testing.T) {
	long := "Quarterly report, final version, reviewed"
	width := NewSignal(float32(80))
	tt := NewTester(func() {
		Column().Style(Style{Padding: style.Pad(40), Align: style.Start}).Children(func() {
			Text(long).Style(func() Style { return Style{Width: style.Px(width.Get()), MaxLines: 1} }).TooltipTruncated()
		})
	}, 600, 300)
	r, _ := tt.Find(long)
	tt.MoveTo(r.Center())
	tt.Advance(time.Second)
	if n := strings.Count(strings.Join(tt.Texts(), "\n"), long); n != 2 {
		t.Fatalf("cut, the text shows %d times, want twice, with its tip: %q", n, tt.Texts())
	}
	// Once it fits, no tip shows.
	tt.MoveTo(Point{590, 290})
	width.Set(500)
	tt.Frame()
	tt.MoveTo(r.Center())
	tt.Advance(time.Second)
	if n := strings.Count(strings.Join(tt.Texts(), "\n"), long); n != 1 {
		t.Errorf("fitting, the text shows %d times, want once: %q", n, tt.Texts())
	}
}
