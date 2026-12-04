package ui

import (
	"errors"
	"slices"
	"testing"
	"time"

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

// A renderer that fails gives way to another at once; without a device,
// frames draw in memory, trying for one again after a wait that grows.
func TestGPUComesBack(t *testing.T) {
	var made []*testGPU
	gone := false
	h, s, frame := windowGPUHost(t, nil, func() (gpuRenderer, error) {
		if gone {
			return nil, errors.New("no device")
		}
		g := &testGPU{}
		made = append(made, g)
		return g, nil
	})
	frame()
	if len(made) != 1 || made[0].frames != 1 || s.pixels != 0 {
		t.Fatalf("first frame: %d renderers, %d frames in memory", len(made), s.pixels)
	}
	made[0].fail = true
	frame()
	if made[0].released != 1 || len(made) != 2 || made[1].frames != 1 || s.pixels != 0 {
		t.Fatalf("after a failure: released %d, %d renderers, %d frames in memory", made[0].released, len(made), s.pixels)
	}
	gone = true
	made[1].fail = true
	frame()
	frame()
	if len(made) != 2 || s.pixels != 2 || h.backoff != time.Second {
		t.Fatalf("without a device: %d renderers, %d frames in memory, wait %v", len(made), s.pixels, h.backoff)
	}
	h.retryAt = time.Now()
	frame()
	if s.pixels != 3 || h.backoff != 2*time.Second || h.retryAt.IsZero() {
		t.Fatalf("still without a device: %d frames in memory, wait %v", s.pixels, h.backoff)
	}
	gone = false
	h.retryAt = time.Now()
	frame()
	if len(made) != 3 || made[2].frames != 1 || s.pixels != 3 || !h.retryAt.IsZero() {
		t.Fatalf("once back: %d renderers, %d frames in memory", len(made), s.pixels)
	}
}

// timingOutGPU is a GPU renderer whose frames the GPU does not finish in
// time: the device is not gone, it is wedged.
type timingOutGPU struct{ testGPU }

func (g *timingOutGPU) TimedOut() bool { return g.fail }

// A frame the GPU did not finish in time draws in memory, and the GPU is
// left alone until the wait is over.
func TestFrameTimeoutDrawsInMemory(t *testing.T) {
	var made []*timingOutGPU
	h, s, frame := windowGPUHost(t, nil, func() (gpuRenderer, error) {
		g := &timingOutGPU{}
		made = append(made, g)
		return g, nil
	})
	frame()
	if len(made) != 1 || made[0].frames != 1 || s.pixels != 0 {
		t.Fatalf("first frame: %d renderers, %d frames in memory", len(made), s.pixels)
	}
	made[0].fail = true
	frame()
	if made[0].released != 1 || len(made) != 1 || s.pixels != 1 {
		t.Fatalf("after a timeout: released %d, %d renderers, %d frames in memory", made[0].released, len(made), s.pixels)
	}
	if h.backoff != time.Second || h.retryAt.IsZero() {
		t.Fatalf("after a timeout: wait %v, retry at %v", h.backoff, h.retryAt)
	}
	frame()
	if len(made) != 1 || s.pixels != 2 {
		t.Fatalf("during the wait: %d renderers, %d frames in memory", len(made), s.pixels)
	}
	h.retryAt = time.Now()
	frame()
	if len(made) != 2 || made[1].frames != 1 || s.pixels != 2 {
		t.Fatalf("once the wait is over: %d renderers, %d frames in memory", len(made), s.pixels)
	}
}

// A renderer drawing in software takes the place of a GPU gone, and the
// window tries for the GPU again from time to time until it is back.
func TestSoftwareUntilTheGPUIsBack(t *testing.T) {
	onGPU := true
	var gpus []*testGPU
	var soft *softGPU
	h, s, frame := windowGPUHost(t, nil, func() (gpuRenderer, error) {
		if onGPU {
			g := &testGPU{}
			gpus = append(gpus, g)
			return g, nil
		}
		soft = &softGPU{}
		return soft, nil
	})
	frame()
	onGPU = false
	gpus[0].fail = true
	frame()
	if soft == nil || soft.frames != 1 || s.pixels != 0 || !h.degraded || h.retryAt.IsZero() {
		t.Fatalf("after the loss: software %v, %d frames in memory, degraded %v", soft != nil, s.pixels, h.degraded)
	}
	first := soft
	h.retryAt = time.Now()
	frame()
	if first.released != 1 || soft == first || soft.frames != 1 || h.backoff != 2*time.Second {
		t.Fatalf("trying again: released %d, wait %v", first.released, h.backoff)
	}
	onGPU = true
	h.retryAt = time.Now()
	frame()
	if soft.released != 1 || len(gpus) != 2 || gpus[1].frames != 1 || h.degraded || !h.retryAt.IsZero() {
		t.Errorf("once back: software released %d, %d GPU renderers, degraded %v", soft.released, len(gpus), h.degraded)
	}
}

// A window that has no GPU renderer for its first frame draws in memory
// for good, and one whose renderer draws in software from the start keeps
// it.
func TestNoGPUFromTheStart(t *testing.T) {
	tries := 0
	h, s, frame := windowGPUHost(t, nil, func() (gpuRenderer, error) {
		tries++
		return nil, errors.New("no device")
	})
	frame()
	frame()
	if tries != 1 || s.pixels != 2 || !h.retryAt.IsZero() {
		t.Errorf("%d tries, %d frames in memory, retry at %v", tries, s.pixels, h.retryAt)
	}
	tries = 0
	h, s, frame = windowGPUHost(t, nil, func() (gpuRenderer, error) {
		tries++
		return &softGPU{}, nil
	})
	frame()
	frame()
	if tries != 1 || s.pixels != 0 || h.degraded || !h.retryAt.IsZero() {
		t.Errorf("software from the start: %d tries, degraded %v, retry at %v", tries, h.degraded, h.retryAt)
	}
}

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

// A renderer that outlives the surface's native objects is kept as they
// go (SurfaceRenew), rather than released, and attached to the new ones by
// the next frame, which draws whole with it and is told to the surface as
// its first frame on them: Android's EGL context and its programs stay
// while the app is in the background, and the first frame on its return
// takes milliseconds rather than the second compiling them again took
// (#2055). One that cannot attach is released and another made; one kept
// goes with the system's low memory and with the window.
func TestRendererKeptAcrossSurfaceRenew(t *testing.T) {
	var made []*renewGPU
	h, _, frame := windowGPUHost(t, nil, func() (gpuRenderer, error) {
		g := &renewGPU{}
		made = append(made, g)
		return g, nil
	})
	s := &renewSurface{native: platform.SurfaceNative{Window: 1}}
	h.conn.Surface = s
	frame()
	if len(made) != 1 || made[0].frames != 1 || s.firstFrames != 1 {
		t.Fatalf("first frame: %d renderers, %d first frames", len(made), s.firstFrames)
	}
	g := made[0]
	s.native = platform.SurfaceNative{}
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceRenew})
	if g.detached != 1 || g.released != 0 || h.gpu != nil || h.parked != g {
		t.Fatalf("surface gone: detached %d, released %d times, renderer %v, kept %v", g.detached, g.released, h.gpu, h.parked)
	}
	s.native = platform.SurfaceNative{Window: 2}
	frame()
	if len(made) != 1 || h.gpu != g || h.parked != nil || !slices.Equal(g.attached, []platform.SurfaceNative{s.native}) {
		t.Fatalf("surface back: %d renderers, attached to %v", len(made), g.attached)
	}
	if g.invalidated != 1 || g.frames != 2 || s.firstFrames != 2 || s.pixels != 0 {
		t.Fatalf("surface back: invalidated %d times, %d frames on the GPU, %d first frames, %d in memory", g.invalidated, g.frames, s.firstFrames, s.pixels)
	}
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceRenew})
	g.failAttach = true
	s.native = platform.SurfaceNative{Window: 3}
	frame()
	if g.released != 1 || len(made) != 2 || h.gpu != made[1] || made[1].frames != 1 {
		t.Fatalf("attach failed: released %d times, %d renderers", g.released, len(made))
	}
	g = made[1]
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceRenew})
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceLowMemory})
	if g.released != 1 || h.parked != nil {
		t.Fatalf("low memory: released %d times, kept %v", g.released, h.parked)
	}
	frame()
	if len(made) != 3 || made[2].frames != 1 {
		t.Fatalf("after low memory: %d renderers", len(made))
	}
	g = made[2]
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceRenew})
	h.detach()
	if g.released != 1 || h.parked != nil {
		t.Errorf("closed: released %d times, kept %v", g.released, h.parked)
	}
}

// composedSurface is a test surface whose frames show through
// DirectComposition.
type composedSurface struct{ testSurface }

func (s *composedSurface) Native() platform.SurfaceNative {
	return platform.SurfaceNative{HWND: 1, Composed: true}
}
