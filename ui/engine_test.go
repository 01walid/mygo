package ui

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/egoist/mygo/style"
)

// box returns the box of the element labeled s.
func box(t *testing.T, tt *Tester, s string) Rect {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("no element labeled %q", s)
	}
	return r
}

func TestLayoutRowGrowAndGap(t *testing.T) {
	tt := NewTester(func(c *Context) {
		Row(c).Style(Style{Width: style.Fill, Padding: style.Pad(10), Gap: 5}).Children(func() {
			Box(c).Label("a").Style(Style{Width: 50, Height: 20})
			Box(c).Label("b").Style(Style{Grow: 1, Height: 20})
			Box(c).Label("c").Style(Style{Width: 30, Height: 40})
		})
	}, 300, 200)
	a, b, cc := box(t, tt, "a"), box(t, tt, "b"), box(t, tt, "c")
	if a != (Rect{10, 20, 50, 20}) {
		t.Errorf("a = %v", a)
	}
	// 300 - 20 padding - 50 - 30 - 10 gaps = 190.
	if b.X != 65 || b.W != 190 {
		t.Errorf("b = %v, want x 65, width 190", b)
	}
	if cc.X != 260 || cc.Y != 10 || cc.H != 40 {
		t.Errorf("c = %v", cc)
	}
}

func TestLayoutColumnStretchAndJustify(t *testing.T) {
	tt := NewTester(func(c *Context) {
		Column(c).Style(Style{Width: 200, Height: 100, Justify: style.End}).Children(func() {
			Box(c).Label("a").Style(Style{Height: 20})
			Box(c).Label("b").Style(Style{Height: 30, Width: 50, AlignSelf: style.Center})
		})
	}, 300, 200)
	a, b := box(t, tt, "a"), box(t, tt, "b")
	if a != (Rect{0, 50, 200, 20}) {
		t.Errorf("a = %v, want stretched across, at the end", a)
	}
	if b != (Rect{75, 70, 50, 30}) {
		t.Errorf("b = %v, want centered", b)
	}
}

func TestLayoutAbsoluteAndPercent(t *testing.T) {
	tt := NewTester(func(c *Context) {
		Box(c).Style(Style{Width: 200, Height: 100}).Children(func() {
			Box(c).Label("half").Style(Style{Width: style.Percent(50), Height: 10})
			Box(c).Label("corner").Style(Style{Position: style.Absolute, Right: 5, Bottom: 5, Width: 10, Height: 10})
			Box(c).Label("spread").Style(Style{Position: style.Absolute, Left: 10, Right: 10, Top: 40, Height: 5})
		})
	}, 300, 200)
	if r := box(t, tt, "half"); r.W != 100 {
		t.Errorf("half = %v", r)
	}
	if r := box(t, tt, "corner"); r != (Rect{185, 85, 10, 10}) {
		t.Errorf("corner = %v", r)
	}
	if r := box(t, tt, "spread"); r != (Rect{10, 40, 180, 5}) {
		t.Errorf("spread = %v", r)
	}
}

func TestShrinkWrapsText(t *testing.T) {
	long := "the quick brown fox jumps over the lazy dog again and again"
	tt := NewTester(func(c *Context) {
		Row(c).Style(Style{Width: 150, Align: style.Start}).Children(func() {
			Text(c, long).Label("long")
		})
	}, 300, 200)
	r := box(t, tt, "long")
	if r.W > 150 || r.H < 30 {
		t.Errorf("text in 150 DIPs = %v, want it wrapped on several lines", r)
	}
}

func TestBoundText(t *testing.T) {
	name := NewSignal("world")
	tt := NewTester(func(c *Context) {
		Text(c, func() string { return "hello " + name.Get() })
		Textf(c, "%s!", name)
	}, 200, 100)
	name.Set("there")
	tt.Frame()
	if got := tt.Texts(); !slices.Equal(got, []string{"hello there", "there!"}) {
		t.Errorf("texts %q", got)
	}
}

func TestShow(t *testing.T) {
	on := NewSignal(true)
	made := 0
	tt := NewTester(func(c *Context) {
		Show(c, on, func() {
			made++
			Text(c, "on")
		}, func() { Text(c, "off") })
		Text(c, "after")
	}, 200, 100)
	if got := tt.Texts(); !slices.Equal(got, []string{"on", "after"}) {
		t.Errorf("texts %q", got)
	}
	on.Set(false)
	tt.Frame()
	if got := tt.Texts(); !slices.Equal(got, []string{"off", "after"}) {
		t.Errorf("texts %q after turning it off", got)
	}
	on.Set(true)
	tt.Frame()
	if made != 2 {
		t.Errorf("branch made %d times, want 2", made)
	}
}

func TestShowDisposesBranch(t *testing.T) {
	on := NewSignal(true)
	count := NewSignal(0)
	runs := 0
	tt := NewTester(func(c *Context) {
		Show(c, on, func() {
			Text(c, func() string { runs++; return strconv.Itoa(count.Get()) })
		})
	}, 200, 100)
	on.Set(false)
	tt.Frame()
	runs = 0
	count.Set(5)
	if runs != 0 {
		t.Errorf("a binding of a branch gone ran %d times", runs)
	}
}

type todo struct {
	id    int
	title string
}

func TestForKeepsRows(t *testing.T) {
	items := NewSignalFunc([]todo{{1, "a"}, {2, "b"}, {3, "c"}}, nil)
	made := map[int]int{}
	tt := NewTester(func(c *Context) {
		For(c, items, func(t todo) int { return t.id }, func(c *Context, t todo) {
			made[t.id]++
			Text(c, t.title)
		})
	}, 200, 200)
	items.Set([]todo{{3, "c"}, {1, "a"}, {4, "d"}})
	tt.Frame()
	if got := tt.Texts(); !slices.Equal(got, []string{"c", "a", "d"}) {
		t.Errorf("texts %q", got)
	}
	if made[1] != 1 || made[3] != 1 || made[4] != 1 {
		t.Errorf("rows made %v: kept rows were made again", made)
	}
	// An item changed under its key: its row is made anew.
	items.Set([]todo{{3, "C"}, {1, "a"}, {4, "d"}})
	tt.Frame()
	if got := tt.Texts(); !slices.Equal(got, []string{"C", "a", "d"}) || made[3] != 2 || made[1] != 1 {
		t.Errorf("texts %q, made %v", got, made)
	}
	items.Set(nil)
	tt.Frame()
	if got := tt.Texts(); len(got) != 0 {
		t.Errorf("texts %q after the items went", got)
	}
}

func TestDynamic(t *testing.T) {
	n := NewSignal(2)
	tt := NewTester(func(c *Context) {
		Dynamic(c, func() {
			for i := range n.Get() {
				Textf(c, "%d", i)
			}
		})
	}, 200, 200)
	n.Set(3)
	tt.Frame()
	if got := tt.Texts(); !slices.Equal(got, []string{"0", "1", "2"}) {
		t.Errorf("texts %q", got)
	}
}

func TestClickAndDisabled(t *testing.T) {
	clicks := 0
	off := NewSignal(false)
	tt := NewTester(func(c *Context) {
		Button(c, "Go").Disabled(off).OnClick(func() { clicks++ })
	}, 200, 100)
	tt.Click("Go")
	off.Set(true)
	tt.Frame()
	tt.Click("Go")
	if clicks != 1 {
		t.Errorf("%d clicks, want 1: a disabled button clicked", clicks)
	}
}

func TestKeyboard(t *testing.T) {
	var got []string
	tt := NewTester(func(c *Context) {
		Button(c, "One").OnClick(func() { got = append(got, "one") })
		Button(c, "Two").OnClick(func() { got = append(got, "two") })
	}, 200, 100)
	tt.Key(0, KeyTab)
	tt.Key(0, KeyTab)
	tt.Key(0, KeySpace)
	tt.Key(Shift, KeyTab)
	tt.Key(0, KeyEnter)
	if !slices.Equal(got, []string{"two", "one"}) {
		t.Errorf("activated %v", got)
	}
}

func TestCheckboxAndSwitch(t *testing.T) {
	a, b := NewSignal(false), NewSignal(true)
	tt := NewTester(func(c *Context) {
		Checkbox(c, a, "Agree")
		Switch(c, b, "Wi-Fi")
	}, 300, 100)
	tt.Click("Agree")
	tt.Click("Wi-Fi")
	if !a.Peek() || b.Peek() || !tt.Checked("Agree") || tt.Checked("Wi-Fi") {
		t.Errorf("agree %v, wifi %v", a.Peek(), b.Peek())
	}
}

func TestTextInput(t *testing.T) {
	s := NewSignal("")
	submitted := ""
	tt := NewTester(func(c *Context) {
		TextInput(c, s).Placeholder("Name").OnSubmit(func() { submitted = s.Peek() })
	}, 300, 100)
	if err := tt.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tt.Type("helo")
	tt.Key(0, KeyLeft)
	tt.Type("l")
	tt.Key(0, KeyEnd)
	tt.Key(0, KeyBackspace)
	tt.Type("o!")
	if s.Peek() != "hello!" {
		t.Errorf("value %q", s.Peek())
	}
	tt.Key(Cmd, KeyA)
	tt.Key(Cmd, KeyX)
	tt.Key(Cmd, KeyV)
	tt.Key(Cmd, KeyV)
	tt.Key(0, KeyEnter)
	if submitted != "hello!hello!" {
		t.Errorf("submitted %q", submitted)
	}
}

func TestSlider(t *testing.T) {
	v := NewSignal(0.0)
	tt := NewTester(func(c *Context) {
		Slider(c, v, 0, 100).Label("Volume").Style(Style{Width: 200})
	}, 300, 100)
	r := box(t, tt, "Volume")
	tt.ClickAt(Point{r.X + r.W*0.25, r.Y + r.H/2})
	if v.Peek() != 25 {
		t.Errorf("value %v after a click a quarter along, want 25", v.Peek())
	}
	tt.Key(0, KeyRight)
	if v.Peek() != 30 {
		t.Errorf("value %v after Right, want 30", v.Peek())
	}
}

func TestScroll(t *testing.T) {
	tt := NewTester(func(c *Context) {
		ScrollView(c).Label("list").Style(Style{Height: 100}).Children(func() {
			for i := range 20 {
				Box(c).Label(fmt.Sprint("row ", i)).Style(Style{Height: 20})
			}
		})
	}, 200, 100)
	tt.Scroll(Point{50, 50}, 0, 60)
	if r := box(t, tt, "row 3"); r.Y != 0 {
		t.Errorf("row 3 at %v after scrolling 60, want at the top", r)
	}
	tt.Scroll(Point{50, 50}, 0, 1000)
	if r := box(t, tt, "row 19"); r.Y != 80 {
		t.Errorf("row 19 at %v after scrolling to the end, want at the bottom", r)
	}
}

func TestHoverStyleRepaintsOnly(t *testing.T) {
	tt := NewTester(func(c *Context) {
		Column(c).Children(func() {
			for i := range 50 {
				Button(c, fmt.Sprint("b", i))
			}
		})
	}, 300, 2000)
	before := tt.Stats()
	tt.Hover("b10")
	tt.Hover("b11")
	d := diff(tt.Stats(), before)
	if d.Measured != 0 || d.Arranged != 0 || d.Shaped != 0 {
		t.Errorf("hover laid out: %+v", d)
	}
	if d.Painted > 10 {
		t.Errorf("hover painted %d nodes, want the buttons left and entered and their ancestors", d.Painted)
	}
}

func TestUntrackedRead(t *testing.T) {
	n := NewSignal(1)
	tt := NewTester(func(c *Context) {
		Textf(c, "%d", n.Get()) // read once: reported
		Textf(c, "%d", n)       // bound
	}, 200, 100)
	if u := tt.Untracked(); len(u) != 1 {
		t.Errorf("untracked reads %v, want 1", u)
	}
}

// diff returns the counts of a minus b.
func diff(a, b Stats) Stats {
	return Stats{
		Frames: a.Frames - b.Frames, Made: a.Made - b.Made, Measured: a.Measured - b.Measured,
		Arranged: a.Arranged - b.Arranged, Shaped: a.Shaped - b.Shaped, Painted: a.Painted - b.Painted,
		Reused: a.Reused - b.Reused, Bindings: a.Bindings - b.Bindings,
	}
}

// TestRelayoutInsideShow: what a Show made lays out again as it changes,
// however many times: the group around it keeps no stale marks that stop
// the next change's from reaching the root.
func TestRelayoutInsideShow(t *testing.T) {
	shown, on := NewSignal(false), NewSignal(false)
	var knob Element
	tt := NewTester(func(c *Context) {
		Show(c, shown, func() {
			Box(c).Style(Style{Width: style.Px(40), Height: style.Px(20)}).Children(func() {
				knob = Box(c).Style(func() Style {
					if on.Get() {
						return Style{Position: style.Absolute, Left: style.Px(20), Width: style.Px(10), Height: style.Px(10)}
					}
					return Style{Position: style.Absolute, Left: style.Px(2), Width: style.Px(10), Height: style.Px(10)}
				})
			})
		})
	}, 200, 100)
	shown.Set(true)
	tt.Frame()
	for i, want := range []float32{20, 2, 20} {
		on.Set(i%2 == 0)
		tt.Frame()
		if x := knob.Bounds().X; x != want {
			t.Fatalf("change %d: the knob is at %v, not %v", i, x, want)
		}
	}
}
