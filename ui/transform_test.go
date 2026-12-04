package ui

import (
	"math"
	"testing"

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/style"
)

// The pre-1.0 tests of transforms (ui/transform_test.go at 53e31139c),
// with an element's Translate, Rotate, Scale and the rest as its Style's
// Pose.

func closeTo(t *testing.T, what string, got, want float32) {
	t.Helper()
	if math.Abs(float64(got-want)) > 0.01 {
		t.Fatalf("%s: got %v, want %v", what, got, want)
	}
}

// at places a box absolutely at (x, y), w by h.
func at(x, y, w, h float32) Style {
	return Style{Position: style.Absolute, Left: style.Px(x), Top: style.Px(y), Width: style.Px(w), Height: style.Px(h)}
}

func TestTransformRenderingAndHitCoordinates(t *testing.T) {
	clicks := 0
	var box Element
	var events []PointerEvent
	tt := NewTester(func() {
		box = Box().OnClick(func() { clicks++ }).
			OnPointer(func(ev PointerEvent) { events = append(events, ev) }).
			Style(at(60, 50, 80, 30).With(Style{Background: style.RGB(220, 20, 30), Pose: style.Pose{Rotate: 45}}))
	}, 220, 180)
	x, y := box.LocalToWindow(15, 10)
	if c := tt.Image().RGBAAt(int(x), int(y)); c.R != 220 || c.G != 20 {
		t.Fatalf("inside the rotated box, the frame shows %v", c)
	}
	tt.ClickAt(Point{x, y})
	if clicks != 1 {
		t.Fatalf("a press inside the rotated box: %d clicks", clicks)
	}
	if len(events) < 2 {
		t.Fatal("no pointer events")
	}
	closeTo(t, "the press's x in the box", events[0].X, 15)
	closeTo(t, "the press's y in the box", events[0].Y, 10)
	// A point inside the rectangle bounding it but outside the rotated box.
	r := box.Bounds()
	tt.ClickAt(Point{r.X + 1, r.Y + 1})
	if clicks != 1 {
		t.Fatal("the bounding rectangle took a click outside the rotated box")
	}
	lx, ly, ok := box.WindowToLocal(x, y)
	if !ok {
		t.Fatal("no inverse")
	}
	closeTo(t, "x back in the box", lx, 15)
	closeTo(t, "y back in the box", ly, 10)
	if b := box.LayoutBounds(); b != (Rect{60, 50, 80, 30}) {
		t.Fatalf("the pose moved the layout: %v", b)
	}
}

func TestNestedTransformsComposeAndReflect(t *testing.T) {
	var child Element
	clicks := 0
	topLeft := style.Pose{OriginX: style.Frac(0), OriginY: style.Frac(0)}
	tt := NewTester(func() {
		outer := topLeft
		outer.Scale, outer.X, outer.Y = 2, 10, 5
		Box().Style(at(40, 30, 80, 80).With(Style{Pose: outer})).Children(func() {
			inner := topLeft
			inner.ScaleX, inner.Rotate = -1, 90
			child = Box().OnClick(func() { clicks++ }).
				Style(at(10, 15, 20, 10).With(Style{Pose: inner, Background: style.RGB(10, 120, 220)}))
		})
	}, 250, 220)
	// The child's (5, 4) reflects to (-5, 4) and turns to (-4, -5), at
	// (46, 40) in the window; the parent's scale and move take it to (62, 55).
	x, y := child.LocalToWindow(5, 4)
	closeTo(t, "x", x, 62)
	closeTo(t, "y", y, 55)
	tt.ClickAt(Point{x, y})
	if clicks != 1 {
		t.Fatal("the nested, reflected box took no click")
	}
	if c := tt.Image().RGBAAt(int(x), int(y)); c.B != 220 {
		t.Fatalf("the nested poses drew %v", c)
	}
}

func TestTransformedNestedClips(t *testing.T) {
	var child Element
	clicks := 0
	tt := NewTester(func() {
		Box().Style(at(50, 50, 80, 60).With(Style{Pose: style.Pose{Rotate: 30}, Radius: 12, Overflow: style.Clip})).Children(func() {
			Box().Style(Style{Width: 50, Height: 50, Overflow: style.Clip, Pose: style.Pose{ScaleX: 1.2, ScaleY: 0.8}}).Children(func() {
				child = Box().OnClick(func() { clicks++ }).
					Style(Style{Width: 100, Height: 80, NoShrink: true, Background: style.RGB(230, 0, 0)})
			})
		})
	}, 220, 200)
	x, y := child.LocalToWindow(20, 20)
	if c := tt.Image().RGBAAt(int(x), int(y)); c.R != 230 || c.G != 0 {
		t.Fatalf("inside both clips, the frame shows %v", c)
	}
	tt.ClickAt(Point{x, y})
	if clicks != 1 {
		t.Fatal("inside both clips, the child took no click")
	}
	x, y = child.LocalToWindow(75, 20)
	tt.ClickAt(Point{x, y})
	if clicks != 1 {
		t.Fatal("a click outside the inner clip reached the child")
	}
	if c := tt.Image().RGBAAt(int(x), int(y)); c.R == 230 && c.G == 0 {
		t.Fatal("the child drew outside the inner clip")
	}
}

func TestTransformedViewStaysIdle(t *testing.T) {
	tt := NewTester(func() {
		Box().Style(Style{Width: 80, Height: 40, Background: style.RGB(20, 80, 120), Pose: style.Pose{Rotate: 10, X: 50, Y: 30}})
	}, 200, 120)
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatal("a view posed at rest asks for work")
	}
}

// posedInput shows a text input labeled "transformed input" in a box at
// (80, 50) posed by pose, focused, and a popover attached to it.
func posedInput(pose style.Pose) (*Tester, Element) {
	value := NewSignal("hello")
	open := NewSignal(true)
	var input Element
	tt := NewTester(func() {
		Box().Style(at(80, 50, 130, 60).With(Style{Pose: pose})).Children(func() {
			input = TextInput(value).Label("transformed input").Style(Style{Width: 100}).AutoFocus()
		})
		Popover(input, open, func(Element) { Text("anchored") })
	}, 500, 300)
	return tt, input
}

func TestTransformCaretAccessibilityAndAnchor(t *testing.T) {
	pose := style.Pose{ScaleX: 1.5, ScaleY: 1.2, Rotate: 20}
	plain, _ := posedInput(style.Pose{})
	tt, input := posedInput(pose)
	// The caret input methods place their windows at is where it shows.
	raw := plain.TextInputState().Caret
	caret := tt.TextInputState()
	if !caret.Active {
		t.Fatal("the posed input has no caret")
	}
	parent := tt.e.n(input.node()).parent
	m, _ := tt.e.matrixOf(parent, tt.e.absRect(parent))
	want := m.Bounds(scene.Rect{X: float32(raw.X), Y: float32(raw.Y), W: float32(raw.W), H: float32(raw.H)})
	closeTo(t, "the caret's x", float32(caret.Caret.X), want.X)
	closeTo(t, "the caret's y", float32(caret.Caret.Y), want.Y)
	closeTo(t, "the caret's width", float32(caret.Caret.W), want.W)
	closeTo(t, "the caret's height", float32(caret.Caret.H), want.H)
	// The caret paints posed.
	ink := sceneColor(tt.e.theme.Resolve(style.Palette.Text))
	drawn := false
	for _, op := range tt.h.last.Ops {
		if op.Kind == scene.OpFill && op.Rect.W <= 2 && op.Rect.H > 8 && op.Color == ink {
			drawn = true
			if !op.Transform.Set || op.Transform.B == 0 {
				t.Fatalf("the painted caret did not follow the input's pose: %+v", op.Transform)
			}
		}
	}
	if !drawn {
		t.Fatal("no painted caret")
	}
	// Assistive technology finds the input where it shows.
	a, ok := tt.AccessByRole(RoleTextField, "transformed input")
	if !ok {
		t.Fatal("no text field in the access tree")
	}
	b := input.Bounds()
	closeTo(t, "the field's x to assistive technology", a.Bounds.X, b.X)
	closeTo(t, "the field's y to assistive technology", a.Bounds.Y, b.Y)
	closeTo(t, "the field's width to assistive technology", a.Bounds.W, b.W)
	// The popover goes below what shows of its anchor, and is not posed.
	panel, ok := tt.Find("anchored")
	if !ok {
		t.Fatal("the popover did not open")
	}
	if panel.Y < b.Y+b.H {
		t.Fatalf("the popover at %v overlaps its posed anchor at %v", panel, b)
	}
	if id := tt.find("anchored"); tt.e.shownBox(id) != tt.e.absRect(id) {
		t.Fatal("the popover took its anchor's pose")
	}
}

// gridClient is a TextInputClient of one line whose characters are 10
// DIPs wide and 20 high, from the element's corner.
type gridClient struct {
	text string
	sel  TextInputSelection
}

func (c *gridClient) TextForRange(r TextInputRange) (string, TextInputRange) {
	return c.text[r.Start:r.End], r
}
func (c *gridClient) Selection() TextInputSelection                         { return c.sel }
func (c *gridClient) MarkedRange() (TextInputRange, bool)                   { return TextInputRange{}, false }
func (c *gridClient) ReplaceText(*TextInputRange, string)                   {}
func (c *gridClient) SetMarkedText(*TextInputRange, string, TextInputRange) {}
func (c *gridClient) UnmarkText()                                           {}
func (c *gridClient) BoundsForRange(r TextInputRange) (Rect, TextInputRange, bool) {
	return Rect{X: 10 * float32(r.Start), W: 10 * float32(r.End-r.Start), H: 20}, r, true
}
func (c *gridClient) IndexForPoint(p Point) (int, bool) {
	return min(len(c.text), max(0, int(p.X/10+0.5))), true
}

func TestTransformedTextInputClientGeometry(t *testing.T) {
	client := &gridClient{text: "hello", sel: TextInputSelection{Range: TextInputRange{Start: 3, End: 3}}}
	far := NewSignal(false)
	var e Element
	tt := NewTester(func() {
		e = Box().TextInputClient(client).AutoFocus().Style(func() Style {
			p := style.Pose{ScaleX: 1.5, ScaleY: 1.2, Rotate: 30, OriginX: style.Frac(0), OriginY: style.Frac(0)}
			if far.Get() {
				p.Z, p.Perspective = 800, 800
			}
			return at(80, 60, 100, 40).With(Style{Pose: p})
		})
	}, 400, 250)
	native := tt.TextInputState().Client
	if native == nil {
		t.Fatal("the client is not the input methods'")
	}
	id := e.node()
	m, _ := tt.e.matrixOf(id, tt.e.absRect(id))
	for _, r := range []TextInputRange{{Start: 3, End: 3}, {Start: 1, End: 4}} {
		local, _, _ := client.BoundsForRange(r)
		want := m.Bounds(scene.Rect{X: 80 + local.X, Y: 60 + local.Y, W: local.W, H: local.H})
		got, actual, ok := native.BoundsForRange(r)
		if !ok || actual != r {
			t.Fatal("no bounds of the range", actual, ok)
		}
		closeTo(t, "the range's x", float32(got.X), want.X)
		closeTo(t, "the range's y", float32(got.Y), want.Y)
		closeTo(t, "the range's width", float32(got.W), want.W)
		closeTo(t, "the range's height", float32(got.H), want.H)
	}
	caret := tt.TextInputState().Caret
	want := m.Bounds(scene.Rect{X: 80 + 30, Y: 60, W: 1, H: 20})
	closeTo(t, "the caret's x", float32(caret.X), want.X)
	closeTo(t, "the caret's y", float32(caret.Y), want.Y)
	x, y := e.LocalToWindow(18, 15)
	if index, ok := native.IndexForPoint(float64(x), float64(y)); !ok || index != 2 {
		t.Fatal("the index under a point of the posed client", index, ok)
	}
	// Moved as far as the viewer, it shows nothing and has no point.
	far.Set(true)
	tt.Frame()
	if i, ok := native.IndexForPoint(float64(x), float64(y)); ok {
		t.Fatal("a client past the viewer has a character under the point", i)
	}
}
