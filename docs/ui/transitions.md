# Transitions

<!-- preview transitions 230 -->

`Style.Transition` animates changes to an element's resolved style —
whether driven by a reactive `Style` binding, an interaction state
(`Hover`, `Pressed`, `Focused`, `Disabled`, `Checked`), a theme change,
or layout movement. Your view declares where things belong; the engine
retains animation tracks on the element and steps them on paint frames
without re-running bindings or components.

```go
var rowStyle = ui.Style{
	Padding:    s.Pad(8),
	Background: s.Palette.Surface,
	Hover:      &ui.Style{Background: s.Palette.SurfaceHover},
	Transition: &ui.Transition{Animation: ui.Snappy, Position: true, Colors: true, Opacity: true, Pose: true},
	Enter:      &ui.Style{Opacity: s.Frac(0), Pose: s.Pose{Y: -8}},
	Exit:       &ui.Style{Opacity: s.Frac(0), Pose: s.Pose{X: 24}},
}

ui.Column().Style(ui.Style{Gap: 6}).Children(func() {
	ui.For(items, func(it Item) int { return it.ID }, func(it Item) {
		ui.Row().Style(rowStyle).Children(func() {
			ui.Text(it.Title).Style(ui.Style{Grow: 1})
			ui.Button("Remove").OnClick(func() { remove(it.ID) })
		})
	})
})
```

Rows added enter smoothly, rows removed exit without taking layout room,
and the remaining rows glide into their new positions.

Apps whose styles never set a `*ui.Transition` or `ContentTransition`
link none of the animation engine.

## Animations

`ui.Transition` takes a `ui.Animation` (when left zero, it uses
`ui.Smooth`):

- **Springs** (`Duration == 0`): physics-based springs that preserve
  velocity when retargeted mid-flight. Use the built-in presets
  `ui.Smooth`, `ui.Snappy` and `ui.Bouncy`, or configure
  `ui.SpringOptions{Duration, Bounce}` (or physical `Mass`, `Stiffness`,
  `Damping`, plus `Precision`).
- **Curves** (`Duration > 0`): run for `Duration` along `Ease`
  (`ui.EaseOut` when nil; also `ui.Linear`, `ui.EaseIn`, `ui.EaseInOut`,
  `ui.Bounce(ease)`, and `ui.CubicBezier(x1, y1, x2, y2)`).
- **`Delay`**: holds a change for `Delay` before starting toward the new
  target.

```go
var (
	quickFade = &ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}}
	springy   = &ui.Transition{Animation: ui.Snappy}
	staggered = &ui.Transition{Animation: ui.Animation{Spring: ui.Snappy.Spring, Delay: 40 * time.Millisecond}}
)
```

## What animates

`ui.Transition` chooses which properties animate:

```go
type Transition struct {
	Animation Animation
	Colors, Opacity, Radius, Shadow, Pose bool
	Position, Size                        bool
}
```

- When none of the booleans are set, all five paint-only properties
  animate: `Colors` (background, border and text colors), `Opacity`,
  `Radius`, `Shadow` and `Pose`.
- `Position` glides the element when layout moves it within its parent
  (such as rows of a `ui.For` reordering). Moving with a scrolling parent
  is not a position change.
- `Size` animates width and height, laying out the element's content at
  each intermediate size.

Neither `Position` nor `Size` animates unless explicitly enabled, and
changes caused by resizing the window never animate.

```go
var (
	sidebarOpen = ui.NewSignal(true)
	sidebarTr   = &ui.Transition{Animation: ui.Snappy, Size: true}
)

ui.Row().Style(ui.Style{Width: s.Fill, Height: s.Fill}).Children(func() {
	ui.Column().Style(func() ui.Style {
		w := float32(56)
		if sidebarOpen.Get() {
			w = 240
		}
		return ui.Style{Width: s.Px(w), Overflow: s.Clip, Transition: sidebarTr}
	}).Children(sidebar)
	ui.Column().Style(ui.Style{Grow: 1}).Children(mainPane)
})
```

## Coming and going (`Enter` and `Exit`)

`Style.Enter` is merged over the element's style as the starting state
when it first appears, and `Style.Exit` is merged as the target state
when it leaves (`ui.Show`, `ui.For`, `ui.Dynamic`, or closing an overlay
like `Dialog` or `Popover`):

```go
var popupStyle = ui.Style{
	Background: s.Palette.Surface,
	Radius:     12,
	Padding:    s.Pad(16),
	Transition: &ui.Transition{Animation: ui.Snappy},
	Enter:      &ui.Style{Opacity: s.Frac(0), Pose: s.Pose{Scale: 0.95, Y: 6}},
	Exit:       &ui.Style{Opacity: s.Frac(0), Pose: s.Pose{Scale: 0.95, Y: 6}},
}
```

An element animates from `Enter` only when its parent was already laid
out in the previous frame, so a page or dialog opening all at once does
not animate every descendant inside it. When an element leaves, it stays
rendered while animating to `Exit`, taking no layout room, no pointer or
keyboard input, and hidden from assistive technology; a `Dialog`'s
backdrop fades automatically with its panel.

## Content transitions

`Element.ContentTransition` animates changes to a `ui.Text` or
`ui.Textf` element's string. By default the old text crossfades to the
new one; with `Numeric: true`, only the characters that changed roll up
or down while unchanged digits stay still:

```go
ui.Textf("%d", count).
	Style(ui.Style{FontSize: 32, FontWeight: s.Bold}).
	ContentTransition(ui.ContentTransition{Numeric: true, Animation: ui.Snappy})
```

## Reduced motion

While the desktop asks for less motion (`c.Preferences().ReduceMotion`,
or `tt.SetReduceMotion(true)` in tests), `Pose`, `Position` and `Size`
snap immediately, and `ContentTransition` crossfades instead of rolling.
`Colors`, `Opacity`, `Radius` and `Shadow` still animate smoothly so
fades play in place. Frames are only requested while tracks are moving.

## Not yet in 1.0

- Separate `Width`/`Height` flags (use `Size`), `Collapse` and `Blur` in
  `Enter`/`Exit`, `ChildExit`, `AfterExits`, `ExitDuration` / `ExitEase`
  / `ExitDelay`, and Oklab color mixing.
- Shared-element transitions (`Match`, `Fly`, `ScaleContent`) and
  `ContentTransition.Morph`.
- Imperative `AnimateTo`, `Transitioning()`, `DisableAnimations`,
  keyframes and timelines.
