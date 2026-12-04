package ui

import (
	"errors"
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/internal/surface"
	"github.com/egoist/mygo/style"
)

// testSurface is a surface that counts the frames drawn in memory.
type testSurface struct {
	platform.Surface
	pixels int
}

func (s *testSurface) Native() platform.SurfaceNative           { return platform.SurfaceNative{HWND: 1} }
func (s *testSurface) Size() (float64, float64, float64)        { return 200, 100, 1 }
func (s *testSurface) RequestFrame()                            {}
func (s *testSurface) RefreshRate() float64                     { return 60 }
func (s *testSurface) PresentPixels([]byte, int, int, int)      { s.pixels++ }
func (s *testSurface) SetCursor(platform.Cursor)                {}
func (s *testSurface) SetTextInput(platform.TextInputState)     {}
func (s *testSurface) UpdateAccessibility(*platform.AccessTree) {}

// testGPU is a GPU renderer whose device goes away when fail is set.
type testGPU struct {
	fail             bool
	frames, released int
}

func (g *testGPU) Render(*scene.Scene) error {
	if g.fail {
		return errors.New("the device was removed")
	}
	g.frames++
	return nil
}

func (g *testGPU) Release() { g.released++ }

// windowGPUHost returns a window host showing view on a test surface whose GPU
// renderers newGPU makes, and a function drawing a frame, the view
// painted anew in each.
func windowGPUHost(t *testing.T, view func(), make func() (gpuRenderer, error)) (*windowHost, *testSurface, func()) {
	t.Setenv("MYGO_GPU", "")
	newGPU = func(platform.SurfaceNative) (gpuRenderer, error) { return make() }
	t.Cleanup(func() { newGPU = newGPURenderer })
	s := &testSurface{}
	h := &windowHost{conn: &surface.Conn{Surface: s}}
	h.e = newEngine(h)
	if view == nil {
		view = func() { Text("Hello") }
	}
	h.view = view
	return h, s, func() {
		if !h.detached && h.e.root != 0 {
			h.e.markAll(dirtyPaint)
		}
		h.event(platform.SurfaceEvent{Kind: platform.SurfaceFrame})
	}
}

// softGPU is a renderer drawing on the CPU, as Direct3D's WARP.
type softGPU struct{ testGPU }

func (g *softGPU) Software() bool { return true }

// timingOutGPU is a GPU renderer whose frames the GPU does not finish in
// time: the device is not gone, it is wedged.
type timingOutGPU struct{ testGPU }

func (g *timingOutGPU) TimedOut() bool { return g.fail }

// backgroundSurface is a test surface that records the backgrounds it is
// told (platform.BackgroundSurface).
type backgroundSurface struct {
	testSurface
	told []platform.Color
}

func (s *backgroundSurface) SetBackground(c platform.Color) { s.told = append(s.told, c) }

// bgGPU is a GPU renderer that records the background of the last scene.
type bgGPU struct {
	testGPU
	bg scene.Color
}

func (g *bgGPU) Render(s *scene.Scene) error {
	g.bg = s.Background
	return g.testGPU.Render(s)
}

// The surface and the GPU renderer learn the theme's background, which a
// window shows where it grew before the frame of its new size (#222):
// once per change, and none for a transparent root.
func TestWindowBackground(t *testing.T) {
	g := &bgGPU{}
	dark, transparent := NewSignal(false), NewSignal(false)
	h, _, frame := windowGPUHost(t, func() {
		c := cur()
		Effect(func() {
			if dark.Get() {
				c.SetTheme(DarkTheme())
			} else {
				c.SetTheme(LightTheme())
			}
		})
		c.Root().Style(func() Style {
			if transparent.Get() {
				return Style{Background: style.Transparent}
			}
			return Style{}
		})
		Text("Hello")
	}, func() (gpuRenderer, error) { return g, nil })
	s := &backgroundSurface{}
	h.conn.Surface = s
	light, darkBG := sceneColor(LightTheme().Background), sceneColor(DarkTheme().Background)
	step := func(what string, want scene.Color, told []platform.Color) {
		t.Helper()
		frame()
		if g.bg != want || !slices.Equal(s.told, told) {
			t.Fatalf("%s: the renderer drew on %v, the surface was told %v; want %v and %v", what, g.bg, s.told, want, told)
		}
	}
	step("light", light, []platform.Color{platform.Color(light)})
	step("light again", light, []platform.Color{platform.Color(light)})
	dark.Set(true)
	step("dark", darkBG, []platform.Color{platform.Color(light), platform.Color(darkBG)})
	transparent.Set(true)
	step("transparent", scene.Color{}, []platform.Color{platform.Color(light), platform.Color(darkBG), {}})
}

// sceneGPU is a GPU renderer that keeps the last scene it drew, as
// renderers that draw only what changed keep it to compare with the next.
type sceneGPU struct {
	testGPU
	last *scene.Scene
}

func (g *sceneGPU) Render(s *scene.Scene) error {
	g.last = s
	return g.testGPU.Render(s)
}

// bitmapView returns a view that shows bm as an image and draws it.
func bitmapView(bm *Bitmap) func() {
	return func() {
		Image(bm).Style(Style{Width: 100, Height: 100})
		Box().Style(Style{Width: 100, Height: 100}).Draw(func(p *Painter, r Rect) {
			p.ImageRegion(bm, Rect{}, r)
		})
	}
}

// renewSurface is a test surface whose native objects go and come back,
// as Android's SurfaceView's surface does as the app goes to the
// background and returns, and which counts the first frames it is told of.
type renewSurface struct {
	testSurface
	native      platform.SurfaceNative
	firstFrames int
}

func (s *renewSurface) Native() platform.SurfaceNative { return s.native }
func (s *renewSurface) FirstFrame()                    { s.firstFrames++ }

// renewGPU is a GPU renderer that outlives the surface's native objects,
// as Android's does (renewableRenderer); Attach fails while failAttach.
type renewGPU struct {
	testGPU
	detached, invalidated int
	attached              []platform.SurfaceNative
	failAttach            bool
}

func (g *renewGPU) Detach()     { g.detached++ }
func (g *renewGPU) Invalidate() { g.invalidated++ }
func (g *renewGPU) Attach(n platform.SurfaceNative) error {
	if g.failAttach {
		return errors.New("no surface")
	}
	g.attached = append(g.attached, n)
	return nil
}

// composedSurface is a test surface whose frames show through
// DirectComposition.
type composedSurface struct{ testSurface }

func (s *composedSurface) Native() platform.SurfaceNative {
	return platform.SurfaceNative{HWND: 1, Composed: true}
}
