package ui

import (
	"fmt"
	"image"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/raster"
	"github.com/egoist/mygo/internal/reactive"
	"github.com/egoist/mygo/internal/scene"
)

// Tester runs a view without a window, for tests: it lays out and paints
// frames as a window would, and clicks, types and presses keys as a user
// does.
type Tester struct {
	e    *engine
	h    *testHost
	now  time.Time
	from int
}

// testHost is a Tester's window.
type testHost struct {
	asked  bool
	last   *scene.Scene
	cursor Cursor
	input  platform.TextInputState
	access *platform.AccessTree
	posted []func()
	clip   testClipboard
	// opened are the URLs links opened.
	opened []string
}

func (h *testHost) requestFrame()                              { h.asked = true }
func (h *testHost) present(s *scene.Scene)                     { h.last = s }
func (h *testHost) setCursor(c Cursor)                         { h.cursor = c }
func (h *testHost) setTextInput(t platform.TextInputState)     { h.input = t }
func (h *testHost) updateAccessibility(t *platform.AccessTree) { h.access = t }
func (h *testHost) post(fn func())                             { h.posted = append(h.posted, fn) }
func (h *testHost) clipboard() clipboard                       { return &h.clip }

// testClipboard is a Tester's clipboard.
type testClipboard struct{ text string }

func (c *testClipboard) ReadText() string   { return c.text }
func (c *testClipboard) WriteText(s string) { c.text = s }

// untrackedReads are the reads reported (UntrackedRead) while Testers ran.
var untrackedReads []string

// NewTester makes view in a window of width×height DIPs, and lays out and
// paints its first frame.
func NewTester(view func(c *Context), width, height float32) *Tester {
	reactive.UntrackedRead = reportUntracked
	h := &testHost{}
	e := newEngine(h)
	e.width, e.height = width, height
	t := &Tester{e: e, h: h, now: time.Unix(1_000_000, 0), from: len(untrackedReads)}
	e.mount(view)
	t.Frame()
	return t
}

// reportUntracked notes where a signal was read outside any binding.
func reportUntracked() {
	pcs := make([]uintptr, 16)
	n := runtime.Callers(3, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	for {
		f, more := frames.Next()
		if !strings.Contains(f.Function, "internal/reactive.") && !strings.Contains(f.Function, "mygo/ui.") {
			untrackedReads = append(untrackedReads, fmt.Sprintf("%s:%d", f.File, f.Line))
			return
		}
		if !more {
			return
		}
	}
}

// Untracked returns where the view read signals in a component's body,
// outside any binding, since the Tester was made: reads that happen once
// and never update.
func (t *Tester) Untracked() []string { return untrackedReads[t.from:] }

// Frame lays out and paints a frame, after running what was posted.
func (t *Tester) Frame() {
	for len(t.h.posted) > 0 {
		p := t.h.posted
		t.h.posted = nil
		for _, fn := range p {
			handle(fn)
		}
	}
	t.now = t.now.Add(16 * time.Millisecond)
	t.e.frame(t.now)
	t.h.asked = false
}

// Resize changes the window's size.
func (t *Tester) Resize(width, height float32) {
	t.e.width, t.e.height = width, height
	t.Frame()
}

// Stats returns the counts of the work the window did.
func (t *Tester) Stats() Stats {
	s := t.e.stats
	s.Bindings = reactive.ReadStats().Effects
	return s
}

// find returns the first node, in tree order, whose label or text is s.
func (t *Tester) find(s string) nodeID {
	e := t.e
	var found nodeID
	var walk func(nodeID) bool
	walk = func(id nodeID) bool {
		n := e.n(id)
		if n.flags&flagHidden != 0 {
			return false
		}
		if x := e.ext[id]; x != nil && x.label == s || n.kind == kindText && e.texts[id] == s {
			found = id
			return true
		}
		for c := n.first; c != 0; c = e.n(c).next {
			if walk(c) {
				return true
			}
		}
		return false
	}
	walk(e.root)
	return found
}

// Find returns the box of the element labeled or showing s.
func (t *Tester) Find(s string) (Rect, bool) {
	id := t.find(s)
	if id == 0 {
		return Rect{}, false
	}
	return t.e.absRect(id), true
}

// Click clicks the middle of the element labeled or showing s.
func (t *Tester) Click(s string) error {
	r, ok := t.Find(s)
	if !ok {
		return fmt.Errorf("ui: no element labeled %q among %q", s, t.Texts())
	}
	t.ClickAt(r.Center())
	return nil
}

// ClickAt presses and releases the pointer at p.
func (t *Tester) ClickAt(p Point) {
	e := t.e
	e.event(platform.SurfaceEvent{Kind: platform.PointerMove, X: float64(p.X), Y: float64(p.Y)})
	e.event(platform.SurfaceEvent{Kind: platform.PointerDown, X: float64(p.X), Y: float64(p.Y), Clicks: 1})
	e.event(platform.SurfaceEvent{Kind: platform.PointerUp, X: float64(p.X), Y: float64(p.Y)})
	t.Frame()
}

// Hover moves the pointer over the element labeled or showing s.
func (t *Tester) Hover(s string) error {
	r, ok := t.Find(s)
	if !ok {
		return fmt.Errorf("ui: no element labeled %q", s)
	}
	t.MoveTo(r.Center())
	return nil
}

// MoveTo moves the pointer to p.
func (t *Tester) MoveTo(p Point) {
	t.e.event(platform.SurfaceEvent{Kind: platform.PointerMove, X: float64(p.X), Y: float64(p.Y)})
	t.Frame()
}

// Drag presses at from, moves to to and releases there.
func (t *Tester) Drag(from, to Point) {
	e := t.e
	e.event(platform.SurfaceEvent{Kind: platform.PointerMove, X: float64(from.X), Y: float64(from.Y)})
	e.event(platform.SurfaceEvent{Kind: platform.PointerDown, X: float64(from.X), Y: float64(from.Y), Clicks: 1})
	e.event(platform.SurfaceEvent{Kind: platform.PointerMove, X: float64(to.X), Y: float64(to.Y)})
	e.event(platform.SurfaceEvent{Kind: platform.PointerUp, X: float64(to.X), Y: float64(to.Y)})
	t.Frame()
}

// Scroll scrolls by (dx, dy) DIPs at p.
func (t *Tester) Scroll(p Point, dx, dy float32) {
	t.e.event(platform.SurfaceEvent{Kind: platform.PointerScroll, X: float64(p.X), Y: float64(p.Y), DX: float64(dx), DY: float64(dy), Precise: true})
	t.Frame()
}

// Key presses key with mods.
func (t *Tester) Key(mods Modifiers, key Key) {
	t.e.event(platform.SurfaceEvent{Kind: platform.KeyPressed, Key: platform.Key(key), Mods: platform.Modifiers(mods)})
	t.Frame()
}

// Type types s into the element with the focus, as an input method
// would.
func (t *Tester) Type(s string) {
	t.e.event(platform.SurfaceEvent{Kind: platform.TextInput, Text: s})
	t.Frame()
}

// Focus gives the focus to the element labeled or showing s.
func (t *Tester) Focus(s string) error {
	id := t.find(s)
	if id == 0 {
		return fmt.Errorf("ui: no element labeled %q", s)
	}
	for id != 0 && t.e.n(id).flags&(flagFocusable|flagTextInput) == 0 {
		id = t.e.n(id).parent
	}
	if id == 0 {
		return fmt.Errorf("ui: %q does not take the focus", s)
	}
	t.e.setFocus(id, true)
	t.Frame()
	return nil
}

// Texts returns the texts the window shows, in tree order.
func (t *Tester) Texts() []string {
	var out []string
	e := t.e
	var walk func(nodeID)
	walk = func(id nodeID) {
		n := e.n(id)
		if n.flags&flagHidden != 0 {
			return
		}
		if n.kind == kindText {
			out = append(out, e.texts[id])
		}
		for c := n.first; c != 0; c = e.n(c).next {
			walk(c)
		}
	}
	walk(e.root)
	return out
}

// HasText reports whether the window shows s.
func (t *Tester) HasText(s string) bool {
	for _, x := range t.Texts() {
		if x == s {
			return true
		}
	}
	return false
}

// Checked reports whether the element labeled s is checked.
func (t *Tester) Checked(s string) bool {
	id := t.find(s)
	return id != 0 && t.e.n(id).state&stateChecked != 0
}

// Access returns what assistive technology reads of the window.
func (t *Tester) Access() *platform.AccessTree { return t.e.accessTree() }

// Scene returns the last frame's display list.
func (t *Tester) scene() *scene.Scene { return t.h.last }

// SetScale sets how many device pixels a DIP is, as on a Retina screen.
func (t *Tester) SetScale(s float32) {
	t.e.scale = s
	t.e.markTree(t.e.root, dirtyPaint)
	t.Frame()
}

// Image renders the last frame on the CPU, as the GPU's renderers draw it.
func (t *Tester) Image() *image.RGBA {
	s := t.h.last
	if s == nil {
		return image.NewRGBA(image.Rect(0, 0, 0, 0))
	}
	var img raster.Image
	img.Resize(s.Width, s.Height)
	raster.Render(&img, s)
	return &image.RGBA{Pix: img.RGBA(), Stride: 4 * img.W, Rect: image.Rect(0, 0, img.W, img.H)}
}
