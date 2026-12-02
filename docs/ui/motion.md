# Motion

<!-- preview motion 220 -->

Motion in MyGo lives below the view. Instead of reading animated numbers
in Go every frame, you describe target styles — through interactive states,
signal bindings, or `Enter` and `Exit` — and attach a `*ui.Transition` to
`ui.Style.Transition`. While a transition runs, the engine steps its
retained tracks and repaints (laying out only when `Size` animates),
without running bindings or components. Apps that use no `Transition` or
`ContentTransition` link none of the motion engine.

```go
var card = ui.Style{
	Width:      140,
	Height:     80,
	Radius:     12,
	Background: s.Palette.Surface,
	Hover:      &ui.Style{Background: s.Palette.SurfaceHover, Pose: s.Pose{Y: -4, Scale: 1.02}},
	Transition: &ui.Transition{Animation: ui.Snappy},
}

ui.Box().Style(card).OnClick(open)
```

## Transitions

`Style.Transition` takes a `*ui.Transition`:

```go
type Transition struct {
	Animation Animation
	Colors, Opacity, Radius, Shadow, Pose bool
	Position, Size                        bool
}
```

When an element's resolved style changes — from a state (`Hover`,
`Pressed`, `Focused`, `Disabled`, `Checked`), a dynamic `Style` binding,
or a theme switch — `Transition` animates the changed properties from
what the element currently shows to the new target:

- With none of the property flags set, `Transition` animates every
  paint-only property: `Colors` (background, border and text color),
  `Opacity`, `Radius`, `Shadow` and `Pose`.
- Setting one or more flags restricts the transition to those properties.
- `Position: true` glides an element from its previous place in its
  parent to its new layout position (for example, rows reordering in a
  `ui.For`), without laying out on each frame.
- `Size: true` animates width and height changes, laying out the element's
  contents at each intermediate size.
- Changes caused by resizing the window do not animate.

## Animations: springs and curves

`ui.Animation` configures how a transition moves to its target:

- **Springs** (when `Duration == 0`): the zero `Animation` is `ui.Smooth`
  (no overshoot); `ui.Snappy` adds a slight bounce (`0.15`) and
  `ui.Bouncy` a visible one (`0.3`). Springs are solved analytically and
  keep their velocity when retargeted mid-flight, so reversing direction
  mid-motion turns smoothly instead of stopping dead.
- **Curves** (when `Duration > 0`): move along `Ease` (`ui.EaseOut` when
  nil) over `Duration`. Built-in easings are `ui.Linear`, `ui.EaseIn`,
  `ui.EaseOut`, `ui.EaseInOut`, `ui.Bounce(ease)`,
  `ui.CubicBezier(x1, y1, x2, y2)`, or any `func(t float32) float32`.
- **`Delay`** waits before heading toward a new target.

`ui.SpringOptions` describes a spring either perceptually with `Duration`
(500 ms when zero) and `Bounce` (from -1 toward 1), or physically with
`Mass`, `Stiffness` and `Damping` (plus `Precision`, default `0.001`):

```go
gentle := ui.Animation{Spring: ui.SpringOptions{Duration: 700 * time.Millisecond, Bounce: 0.1}}
stiff := ui.Animation{Spring: ui.SpringOptions{Stiffness: 400, Damping: 30}}
fade := ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseInOut}
```

`SpringOptions.Progress(t)` and `SpringOptions.SettleTime()` evaluate a
spring directly (for example, when driving frame-by-frame video renders).

## Poses

`s.Pose` (`ui.Style.Pose`) moves, scales and rotates an element after
layout: siblings stay where layout placed them, and hit testing follows
the posed element.

- `X`, `Y`: translation in DIPs.
- `XPercent`, `YPercent`: translation as a percentage of the element's
  own width and height.
- `Scale`: uniform scale (`0` keeps `1`).
- `Rotate`: clockwise rotation in degrees.
- `OriginX`, `OriginY`: transform origin as `s.Fraction` of the box
  (center when unset).

Use `s.Pose{Scale: 1}` to clear a pose when merging styles with `With`.

```go
open := ui.NewSignal(false)
slide := ui.Style{
	Width:      120,
	Height:     80,
	Radius:     12,
	Background: s.Palette.Accent,
	Transition: &ui.Transition{Animation: ui.Snappy, Pose: true},
}

ui.Box().Style(func() ui.Style {
	if open.Get() {
		return slide.With(ui.Style{Pose: s.Pose{X: 200}})
	}
	return slide
}).OnClick(func() { open.Set(!open.Peek()) })
```

## Entering and leaving

`Style.Enter` and `Style.Exit` animate elements appearing and disappearing
in `Show`, `For`, `Dynamic` and overlays (`Popover`, `Dialog`):

- **`Enter`** is merged over the element's style as its starting state
  when it mounts inside an existing parent (an initial page or dialog
  opening all at once does not trigger every child's `Enter`).
- **`Exit`** is the target style when the element is removed. While
  exiting, the element stays painted in place — taking no layout room,
  pointer input, keyboard focus or accessibility — until its tracks reach
  the `Exit` style, when it is removed.
- On `ui.Dialog`, giving the panel `Transition`, `Enter` and `Exit`
  automatically fades the backdrop in and out alongside it.

```go
var toastCard = ui.Style{
	Padding:    s.Pad(10, 14),
	Radius:     8,
	Background: s.Palette.Surface,
	Transition: &ui.Transition{Animation: ui.Snappy},
	Enter:      &ui.Style{Opacity: s.Frac(0), Pose: s.Pose{Y: 8, Scale: 0.96}},
	Exit:       &ui.Style{Opacity: s.Frac(0), Pose: s.Pose{Y: -6}},
}

ui.Show(visible, func() {
	ui.Box().Style(toastCard).Children(func() { ui.Text("Saved") })
})
```

## Content transitions

`Element.ContentTransition` animates a `ui.Text` element when its string
changes. By default, the old text crossfades into the new text. With
`Numeric: true`, only the characters that changed roll up (when a number
grows) or down (when it shrinks) while unchanged characters stay still:

```go
ui.Textf("%d", count).
	Style(ui.Style{FontSize: 32, FontWeight: s.Bold}).
	ContentTransition(ui.ContentTransition{Numeric: true, Animation: ui.Snappy})
```

Content transitions run purely in paint frames. Under Reduce Motion,
numeric transitions fall back to a crossfade.

## Custom frame-by-frame motion

For continuous animations such as spinners or charts, drive them from
`Element.Draw` using `p.Now()`, `p.AnimationFrame()` and
`p.ReduceMotion()` (see [Drawing](drawing.md#visible-area-states-and-frame-by-frame-animation)),
or step signals on the window clock with `c.After` (see
[Views](views.md#the-windows-services)).

## Less motion, out-of-sight windows and testing

When the desktop asks for less motion (`c.Preferences().ReduceMotion`),
properties that move things (`Pose`, `Position`, `Size`) jump to their
targets at once, while `Colors`, `Opacity`, `Radius`, `Shadow` and text
crossfades still transition smoothly.

Windows draw animation frames only while tracks are moving, and draw no
frames while the window is out of sight (hidden, minimized, on another
Space, or fully covered on macOS; background browser tab; minimized on
Windows and X11). Because transitions are solved by wall-clock time,
an animation running when a window hides resumes at where time puts it
when the window returns. Compute custom motion from timestamps rather
than frame counts, and keep polling or background work in goroutines
rather than `Draw`.

In tests on `ui.Tester`, advance the clock with `t.Advance(d)`, inspect
`t.Animating()` and `t.FrameRequested()`, and toggle reduced motion with
`t.SetReduceMotion(true)`.

## Not yet in 1.0

`AnimateTo`, `Animate`, `AnimateWith`, `AnimateColor`, `Spring`, `Jump`,
`Velocity`, `Settled`, `Arrived`, `Loop`, `Keyframes`, `Timeline`,
`Draggable`, `Project`, `Rubberband`, `InView`/`InViewMargin`/`InViewAmount`,
animated `ScrollTo`, `ContentTransition.Morph` and icon/image content
transitions, shared elements (`Match`/`Fly`), `DisableAnimations`,
`Oklab` color mixing in transitions, and `Collapse`/`Blur` in `Enter`/`Exit`
are not yet in 1.0.
