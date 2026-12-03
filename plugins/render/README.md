# render

Videos of [MyGo](https://github.com/egoist/mygo)'s native UI: a
composition is a view of package `ui` that shows the frame it is at,
following it as it follows signals, drawn on the GPU (Metal, Direct3D 11, OpenGL through EGL)
or the CPU, and encoded with the system's encoders, with sound, into MP4,
QuickTime or WebM; or into PNGs and JPEGs.

```go
import (
	"github.com/egoist/mygo/plugins/render"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

comp := render.Composition{
	Width: 1920, Height: 1080, FPS: 30, Frames: 90, Scale: 2,
	View: func(f render.Frame) {
		ui.Text("Hello").Style(func() ui.Style {
			return ui.Style{FontSize: 64, Opacity: s.Frac(float32(f.Interpolate([]float64{0, 20}, []float64{0, 1})))}
		})
	},
}
err := render.Video(ctx, comp, "hello.mp4", render.Options{})
```

See [the documentation](../../docs/plugins/render.md), and
`examples/render`.
