package ui

import (
	"image"
	"strconv"
	"testing"

	sty "github.com/egoist/mygo/style"
)

// What does not change the layout lays out nothing anew, and what changes
// it lays out what it changes.
func TestLayoutCacheReuses(t *testing.T) {
	dy, size := NewSignal[float32](0), NewSignal[float32](13)
	label, color := NewSignal("Row"), NewSignal(sty.RGB(0, 0, 0))
	tt := NewTester(func() {
		Box().Style(Style{Width: sty.Fill, Height: sty.Fill, Overflow: sty.Clip}).Children(func() {
			Column().Style(func() Style { return Style{Pose: sty.Pose{Y: dy.Get()}, FontSize: size.Get()} }).Children(func() {
				for i := range 100 {
					Row().Style(func() Style { return Style{Height: 28, Gap: 8, TextColor: color.Get()} }).Children(func() {
						Text(func() string { return label.Get() + " " + strconv.Itoa(i) })
						Spacer()
						Text(strconv.Itoa(i * 7 % 100))
					})
				}
			})
		})
	}, 400, 300)
	frame := func(what string, want func(d Stats) bool) {
		t.Helper()
		before := tt.Stats()
		tt.Frame()
		if d := diff(tt.Stats(), before); !want(d) {
			t.Errorf("%s: measured %d, arranged %d, shaped %d", what, d.Measured, d.Arranged, d.Shaped)
		}
	}
	none := func(d Stats) bool { return d.Measured == 0 && d.Arranged == 0 && d.Shaped == 0 }
	frame("an unchanged frame", none)
	dy.Set(-40)
	frame("a column moved", none)
	color.Set(sty.RGB(255, 0, 0))
	frame("a text color", none)
	label.Set("Item")
	frame("the rows' first texts", func(d Stats) bool { return d.Shaped == 100 && d.Arranged >= 100 })
	size.Set(15)
	frame("the column's font size", func(d Stats) bool { return d.Shaped == 200 })
	frame("an unchanged frame again", none)
	before := tt.Stats()
	tt.Resize(500, 300)
	// The rows widen; their texts keep their shapes.
	if d := diff(tt.Stats(), before); d.Arranged < 100 || d.Shaped != 0 {
		t.Errorf("a wider window: arranged %d, shaped %d", d.Arranged, d.Shaped)
	}
}

// Each change lays out anew what it changes, as laying out anew does.
func TestLayoutCacheInvalidates(t *testing.T) {
	bitmap := NewBitmap(image.NewRGBA(image.Rect(0, 0, 20, 10)))
	v := NewSignal(false)
	pick := func(a, b float32) func() float32 {
		return func() float32 {
			if v.Get() {
				return b
			}
			return a
		}
	}
	cases := []struct {
		name   string
		build  func()
		change func(tt *Tester)
	}{
		{"a span's weight", func() {
			Row().Children(func() {
				RichText(func() {
					Text("plain ")
					Text("bold").Style(func() Style { return Style{FontWeight: sty.Weight(pick(400, 800)())} })
				})
				Text("after").Label("after")
			})
		}, nil},
		{"a bitmap's size", func() {
			Row().Children(func() { Image(bitmap); Text("after").Label("after") })
		}, func(*Tester) { bitmap.Update(image.NewRGBA(image.Rect(0, 0, 50, 30))) }},
		{"an inherited font size", func() {
			Column().Style(func() Style { return Style{FontSize: pick(13, 20)()} }).Children(func() {
				Row().Children(func() { Text("deep").Label("deep"); Text("after").Label("after") })
			})
		}, nil},
		{"a direction", func() {
			Row().Style(Style{Width: 300}).Children(func() { Text("one").Label("one"); Text("two").Label("two") })
		}, func(tt *Tester) { tt.SetDirection(RightToLeft) }},
		{"a grid's tracks", func() {
			Box().Style(func() Style { return Style{Columns: sty.Tracks(sty.Fixed(pick(40, 90)()), sty.Fr(1))} }).Children(func() {
				Text("a").Label("a")
				Text("b").Label("b")
			})
		}, nil},
		{"keyed children reordered", func() {
			Row().Children(func() {
				For(func() []string {
					if v.Get() {
						return []string{"b", "wide one"}
					}
					return []string{"wide one", "b"}
				}, func(s string) string { return s }, func(s string) { Text(s).Label(s) })
			})
		}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v.Set(false)
			bitmap.Update(image.NewRGBA(image.Rect(0, 0, 20, 10)))
			view := func() { Column().Children(tc.build) }
			kept := NewTester(view, 300, 200)
			if tc.change != nil {
				tc.change(kept)
			} else {
				v.Set(true)
			}
			before := kept.Stats()
			kept.Frame()
			fresh := NewTester(view, 300, 200)
			if tc.name == "a direction" {
				fresh.SetDirection(RightToLeft)
			}
			for _, l := range []string{"after", "deep", "one", "two", "a", "b", "wide one"} {
				k, okK := kept.Find(l)
				f, okF := fresh.Find(l)
				if okK != okF || !nearRect(k, f) {
					t.Errorf("%s at %v, laid out anew at %v", l, k, f)
				}
			}
			if d := diff(kept.Stats(), before); d.Arranged == 0 && tc.name != "a direction" {
				t.Error("nothing was laid out anew")
			}
		})
	}
}
