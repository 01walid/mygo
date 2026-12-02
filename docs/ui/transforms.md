# Transforms

<!-- preview transforms 200 -->

`Style.Pose` (`s.Pose`) moves, scales and rotates an element and
everything inside it where it paints, after layout: the elements around
it stay where the layout put them, and pointer input follows where the
element shows, including through nested poses.

```go
var card = ui.Style{
	Width:   s.Px(180),
	Height:  s.Px(110),
	Padding: s.Pad(12),
	Gap:     8,
	Pose:    s.Pose{X: 40, Scale: 1.05, Rotate: 8},
}

ui.Column().Style(card).Children(func() {
	ui.Text("Transformed controls")
	ui.TextInput(name)
})
```

## Pose

`s.Pose` has these fields:

```go
type Pose struct {
	X, Y               float32
	XPercent, YPercent float32
	Scale              float32
	Rotate             float32
	OriginX, OriginY   s.Fraction
}
```

- `X` and `Y` translate the element in DIPs.
- `XPercent` and `YPercent` translate by a percentage of the element's
  own laid-out width and height, as CSS's `translate(-50%, -100%)`:
  ```go
  ui.Box().Style(ui.Style{
  	Position: s.Absolute,
  	Left:     s.Px(at.X),
  	Top:      s.Px(at.Y - 8),
  	Pose:     s.Pose{XPercent: -50, YPercent: -100},
  }).Children(callout)
  ```
- `Scale` scales uniformly around the origin (`0` keeps size `1`).
- `Rotate` rotates clockwise in degrees around the origin.
- `OriginX` and `OriginY` set the transform origin as fractions of the
  element's box (`s.Frac(0)` is top-left, `s.Frac(1)` is bottom-right;
  unset is the center `0.5`).

Because the zero `s.Pose{}` means "not set" when merging styles with
`Style.With`, use `s.Pose{Scale: 1}` to explicitly clear a pose from a
base style.

## Animating poses

Because `Pose` is a field of `ui.Style`, state styles (`Hover`,
`Pressed`, `Focused`), reactive `Style(func() ui.Style { ... })`
bindings, and `Enter`/`Exit` styles all animate smoothly with a
`ui.Transition` (see [Transitions](transitions.md)):

```go
var tile = ui.Style{
	Width:      s.Px(80),
	Height:     s.Px(50),
	Radius:     8,
	Background: s.Palette.Surface,
	Hover:      &ui.Style{Pose: s.Pose{Y: -2, Scale: 1.04}},
	Pressed:    &ui.Style{Pose: s.Pose{Scale: 0.97}},
	Transition: &ui.Transition{Animation: ui.Snappy, Pose: true},
}

ui.Box().Style(tile).OnClick(open)
```

With a signal controlling the pose:

```go
expanded := ui.NewSignal(false)

ui.Box().Style(func() ui.Style {
	st := ui.Style{
		Width:      s.Px(80),
		Height:     s.Px(50),
		Background: s.Palette.Accent,
		Transition: &ui.Transition{Animation: ui.Snappy, Pose: true},
	}
	if expanded.Get() {
		st.Pose = s.Pose{X: 120, Rotate: 15}
	}
	return st
})
```

## Transforms in custom drawing

Inside an `Element.Draw` callback, `Painter.Transform(m, fn)` transforms
everything `fn` paints — fills, borders, text, paths and images — by a
projective `ui.Matrix` in DIPs:

```go
// Matrix maps (x, y) to ((A*x + C*y + X)/w, (B*x + D*y + Y)/w), w = G*x + H*y + 1.
m := ui.Matrix{A: 1, D: 1, X: 20, Y: 10}.Then(ui.Matrix{A: 1.2, D: 1.2})
p.Transform(m, func() {
	p.Fill(ui.Rect{W: 40, H: 40}, s.Palette.Accent, 6)
})
```

`ui.Identity` is the identity matrix, and `m.Then(n)` composes `m`
followed by `n`. Non-zero `G` and `H` apply 3D perspective (used by
spinners and game cameras).

## Hit-testing and rendering

Pointer hit-testing unposes window coordinates back through each
element's `Pose` (and its ancestors' poses), so clicks and hovers reach
controls where they appear. `Element.Bounds()` returns the element's
layout box; poses do not shift overlay anchors or scroll-into-view
targets.

Metal, Direct3D 11, OpenGL, WebGL 2 and the CPU renderer all draw posed
elements and projective `Painter.Transform` matrices, keeping fills,
borders, shadows, text, paths, images and effects sharp.

## Not yet in 1.0

- Element-level non-uniform scale (`Scale(x, y)`), `Skew`, 3D element
  transforms (`RotateX`, `RotateY`, `TranslateZ`, `Perspective`,
  `BackfaceHidden`), and `LayoutBounds` / `LocalToWindow` /
  `WindowToLocal` helpers. (Projective 3D transforms inside `Draw` work
  via `ui.Matrix` and `Painter.Transform`.)
