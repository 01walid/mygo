# Rendering

MyGo draws on the GPU with Metal on macOS and iOS, with Direct3D 11 on
Windows (or WARP, Windows' software renderer, where no GPU driver works),
with OpenGL on Linux (in GTK's `GtkGLArea`) and Android, and with WebGL 2
in [browsers](browsers.md), using the same shaders as Linux. Rounded
rectangles, borders, gradients and shadows are computed analytically in
shaders from the distance to their edges so they stay sharp at any scale,
and text renders from glyph atlases that upload only new glyphs.

## GPU and CPU renderers

Every window draws on the GPU when available. On Linux, the first native
UI window loads OpenGL (Mesa takes roughly 50 MB of resident memory).
Where OpenGL would not run on hardware — such as virtual machines or WSL
without `GALLIUM_DRIVER=d3d12` — Linux falls back to the CPU renderer
(`internal/raster`), which redraws only damaged regions across multiple
cores and hands those dirty rectangles to the compositor.

Environment variables:

- `MYGO_GPU=0` forces the CPU renderer on every platform.
- `MYGO_GPU=1` on Linux forces OpenGL even on software drivers.

## Partial updates and idle windows

Each frame builds a retained `scene.Scene`: clean subtrees copy their
previous ops (`Reused`), subtrees moved by whole device pixels copy and
translate their ops (`Moved`), and `scene.Differ` computes damage
rectangles so both GPU and CPU renderers redraw only what changed.

A window draws a frame only when something marks it dirty: user input,
signal updates, `Context.Post`, `Context.After`, active transitions or
`Painter.AnimationFrame`. An idle window draws nothing.

While animating on macOS, a window keeps three drawables so a 120 Hz
display does not stall waiting on a buffer (roughly 4 bytes per pixel
while animating, released when idle).

To inspect per-frame work (nodes painted, reused, moved, shaped and
bindings run), open the [inspector](inspector.md#performance-and-issues)'s
**Performance** tab or read `Tester.Stats()` in tests. (Per-frame
wall-clock `MYGO_FRAME_STATS` logging is not yet wired into the 1.0
engine.)

## Headless and video rendering

- `ui.Render(view, width, height, scale)` mounts a view, renders one frame
  on the CPU and returns an `*image.RGBA`.
- `ui.NewRecorder(view, ui.RecorderOptions{...})` drives a retained view
  frame by frame at explicit timestamps for offscreen GPU or CPU video
  encoding (used by `plugins/render`).

## Frame pacing

Continuous frames, such as transitions or `Painter.AnimationFrame`, pace
to the display's refresh rate (for example, 120 fps on a 120 Hz display).
Set `MYGO_UNCAPPED=1` to present frames without waiting for display sync,
to measure frame headroom or minimize latency. Uncapped frames draw only
while something animates or requests frames; idle windows still draw
nothing.

| Platform | Uncapped (`MYGO_UNCAPPED=1`) |
|---|---|
| Windows | Allows tearing on the swap chain where supported (`DXGI_FEATURE_PRESENT_ALLOW_TEARING`) and presents with sync interval 0 (falling back to paced presentation while the window is resizing so DWM does not stall). |
| macOS | Disables `CAMetalLayer.displaySyncEnabled` and schedules the next frame on the next run-loop pass; the window server still composites once per refresh without tearing. |
| Linux | Runs GTK's frame clock immediately and sets GLX swap interval 0 on X11 (Wayland EGL already swaps at 0). Compositors that pace windows still do. |
| Browsers | Ignored: `requestAnimationFrame` always paces to the display. |

In [`plugins/game`](../plugins/game.md), `game.View` keeps its fixed
simulation step independent of the display or uncapped frame rate.
