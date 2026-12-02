# Input

Elements handle user input through event callbacks attached when the
element is made: `OnClick`, `OnHover`, `OnPointer`, `OnPointerMove`,
`OnKey`, `OnKeyUp`, `OnScroll`, `OnFocus`, `OnTouch`, `OnPinch`,
`OnLongPress` and `ui.Shortcut`.

Handlers run on the main thread between frames, batched and untracked:
multiple signal writes inside one handler flush together before the next
frame, and reading signals with `Get` or `Peek` inside a handler does not
create subscriptions.

A `ui.Element` lasts as long as the element stays in the window. Save it
in a variable or with `Ref` to reach it from handlers (`Focus`, `Bounds`,
`Focused`, `FocusWithin`, `Valid`); its methods do nothing once the
element is removed.

```go
var cardStyle = ui.Style{
	Padding: s.Pad(12),
	Radius:  8,
	Hover:   &ui.Style{Background: s.Palette.SurfaceHover},
}

ui.Column().Style(cardStyle).Focusable().OnPointer(func(ev ui.PointerEvent) {
	if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
		open(item)
	}
})
```

## The pointer

- **`OnClick(func())`** runs on a primary-button release inside the
  element, on Enter or Space while focused (for non-text elements), or
  when activated by assistive technology.
- **`OnHover(func(in bool))`** runs with `true` when the pointer enters
  the element and `false` when it leaves. For visual hover changes alone,
  prefer `Hover: &ui.Style{...}` on `ui.Style`, which needs no handler or
  binding.
- **`OnPointer(func(ui.PointerEvent))`** runs on presses, moves and
  releases (`PointerPress`, `PointerMove`, `PointerRelease`,
  `PointerCancel`). Pressing an element captures the pointer until
  release or cancel. `PointerEvent` carries `X` and `Y` in the element's
  box, `Window` (`ui.Point`), `Button` (0 primary, 1 secondary, 2 middle),
  `Clicks` (1 single, 2 double, …) and `Mods`. A canceled press
  (`PointerCancel`, for example when the system or a menu steals the
  pointer) does not trigger `OnClick`.
- **`OnPointerMove(func(x, y float32))`** runs as the unpressed pointer
  moves over the element or its children (and again if modifier keys
  change while resting), with `(x, y)` in the element's box.
- **`c.Modifiers()`** returns the modifier keys held as of the last input
  event (`ui.Shift`, `ui.Ctrl`, `ui.Alt`, `ui.Super`, `ui.Cmd`).

Elements deliver pointer events to the innermost target under the pointer:
a button inside a clickable row takes its own clicks. Secondary clicks (or
Control-click on macOS) open the innermost `ContextMenu` or `PopoverMenu`.

```go
var last ui.Point
panning := false
ui.Box().Style(ui.Style{Grow: 1}).OnPointer(func(ev ui.PointerEvent) {
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button == 2 {
			panning, last = true, ui.Point{X: ev.X, Y: ev.Y}
		}
	case ui.PointerMove:
		if panning {
			pan.Update(func(p ui.Point) ui.Point {
				return ui.Point{X: p.X + ev.X - last.X, Y: p.Y + ev.Y - last.Y}
			})
			last = ui.Point{X: ev.X, Y: ev.Y}
		}
	case ui.PointerRelease, ui.PointerCancel:
		panning = false
	}
})
```

## Keyboard focus

`Focusable()` lets an element take focus on click and puts it in the Tab /
Shift+Tab order. Moving focus with the keyboard draws the focus ring and
scrolls enclosing scroll containers just enough to reveal the element.

- `el.Focus()` moves keyboard focus to `el`.
- `el.Focused()` reports whether `el` currently has focus; `el.FocusWithin()`
  reports whether `el` or a descendant has focus.
- `el.OnFocus(func(in bool))` runs when `el` gains or loses focus.
- `el.Disabled(v)` removes the element from focus and input while `v` is
  true.
- Pressing Escape while an element has focus blurs it (if nothing handled
  Escape first, such as an overlay closing).

```go
var search ui.Element
ui.TextInput(query).Ref(&search).Placeholder("Search")
ui.Shortcut(ui.Cmd, ui.KeyK, func() { search.Focus() })
```

## Shortcuts

`ui.Shortcut(mods, key, fn)` binds a window-wide shortcut for as long as
the component, `Show` branch, `For` row or overlay that called it stays
mounted:

```go
ui.Shortcut(ui.Cmd, ui.KeyS, save)
```

- `ui.Cmd` is Command on macOS and iOS, and Control elsewhere.
- `ui.KeyBack` and `ui.KeyForward` match mouse back/forward buttons and
  browser keys (handled automatically by [`ui.Router`](navigation.md)).
- Focus comes first: if the focused element or an ancestor handles the key
  in `OnKey`, the shortcut does not run.
- Modal overlays (`ui.Dialog`, `ui.AlertDialog`) hold shortcuts registered
  outside them while open.
- `ui.ShortcutText(mods, key)` formats a shortcut as the platform's menus
  do (`⌘K`, `⇧⌘Z` on macOS; `Ctrl+K`, `Ctrl+Shift+Z` elsewhere).

## Keys on an element

`Element.OnKey(func(ui.KeyEvent) bool)` receives key presses while the
element or a descendant has focus, bubbling from the focused element up to
its ancestors. Return `true` to consume the key, or `false` to let it
bubble to parents, shortcuts and Tab navigation.

`Element.OnKeyUp(func(ui.KeyEvent) bool)` receives key releases the same
way (for example, games tracking held keys).

`ui.KeyEvent` carries:

- `Key` (`ui.Key`): the logical key according to the active keyboard
  layout (`ui.KeyA`, `ui.KeyEnter`, `ui.KeyLeft`, …).
- `Physical` (`ui.Key`): the key by its physical position on a US layout
  (such as WASD regardless of layout), or `ui.KeyUnknown` where
  unavailable.
- `Code` (`ui.KeyCode`): USB HID physical key code distinguishing left and
  right modifiers (`ui.CodeShiftLeft`, `ui.CodeSuperRight`,
  `ui.CodeNumpad5`, …).
- `Mods` (`ui.Modifiers`) and `Repeat` (`bool`).

```go
ui.Box().Style(ui.Style{Grow: 1}).Focusable().
	OnKey(func(ev ui.KeyEvent) bool {
		if ev.Physical == ui.KeyW && !ev.Repeat {
			moveForward(true)
			return true
		}
		return false
	}).
	OnKeyUp(func(ev ui.KeyEvent) bool {
		if ev.Physical == ui.KeyW {
			moveForward(false)
			return true
		}
		return false
	})
```

## Scrolling and pinching

Scroll containers (`ScrollView`, `List`, `Table`, `Tree`, `GridView`)
handle wheel and touchpad scrolling automatically; holding Shift turns a
vertical wheel scroll sideways for scroll containers.

For custom scrollable or zoomable views (such as a chart or terminal):

- `Element.OnScroll(func(ui.ScrollEvent) bool)` runs before enclosing
  scroll containers. `ScrollEvent` has `X`, `Y`, `DX`, `DY`, `Precise`
  (true for touchpads, false for mouse wheel notches), `Momentum`, `Mods`,
  and `Distance() (dx, dy float32)` (scaling non-precise notches by 40
  DIPs). Return `false` to let enclosing scroll containers scroll.
- `Element.OnPinch(func(ui.Pinch))` runs on touchpad or two-finger
  touchscreen pinches (`X`, `Y`, `Scale`, `Rotation`).

```go
ui.Box().Style(ui.Style{Width: s.Fill, Height: s.Fill}).
	OnPinch(func(pn ui.Pinch) { zoomAt(pn.X, pn.Y, pn.Scale) }).
	OnScroll(func(ev ui.ScrollEvent) bool {
		dx, dy := ev.Distance()
		panBy(dx, dy)
		return true
	})
```

## Touchscreens

On touchscreens (Windows, Linux, browsers, iOS and Android):

- `Element.OnTouch(func(ui.Touch))` receives individual fingers landing on
  the element or its children, with `ID`, `X`, `Y`, `StartX`, `StartY`,
  `Phase` (`TouchBegan`, `TouchMoved`, `TouchEnded`, `TouchCanceled`),
  `Pressure` and contact `Width`/`Height` (where reported).
- `Element.OnLongPress(func())` runs when a finger holds still on the
  element.
- `Element.DragAxis(s.Horizontal | s.Vertical)` lets an `OnPointer`
  element claim touch drags along one axis without blocking an enclosing
  scroll container along the other.
- `Element.PullToRefresh(refreshing, fn)` adds pull-to-refresh to a scroll
  container, calling `fn` when pulled past the threshold while
  `refreshing` (`*ui.Signal[bool]`) tracks completion.

## Dropped files

`Element.OnFileDrop(func(files []string))` accepts files dragged from
Finder, Explorer or a file manager, and `Element.OnFileDragOver(func(over
bool))` notifies while files hover over the target:

```go
over := ui.NewSignal(false)
ui.Column().
	Style(func() ui.Style {
		if over.Get() {
			return dropStyle.With(ui.Style{BorderWidth: 2, BorderColor: s.Palette.Accent})
		}
		return dropStyle
	}).
	OnFileDragOver(over.Set).
	OnFileDrop(func(files []string) { loadFiles(files) })
```

For dragging Go values or typed `transfer.Data` within or between windows
and apps, see [Drag and drop](drag-and-drop.md).

## Input methods, clipboard and URLs

`TextInput` and `TextArea` connect to the system's input methods (IME)
automatically. Custom editors connect with `Element.TextClient` or
`Element.TextInputClient` (see [Custom widgets](custom-widgets.md#custom-text-editors)).

From `c := ui.Current()`:

- `c.WriteClipboard(text)` writes text to the clipboard.
- `c.Clipboard()` returns a `ui.Clipboard` with `Text()`, `SetText(s)`,
  `Formats()`, `Data(formats...)` and `SetData(data)` for multi-format
  transfers.
- `c.OpenURL(url)` opens a URL in the system browser.

## Not yet in 1.0

`AutoFocus`, `FocusOptions{PreventScroll}`, `TabStop(false)`,
`FocusGroup`, `FocusBind`, `FocusLeft`, `FocusTakesText`, `PassThrough`,
`IgnoreInput`, `HitTest`, `PressedInside`, `PressedPointer` / pen pressure
on `PointerEvent`, `Context.KeyDown`/`KeysDown`, `ObserveInput`,
`ShortcutRepeated`, and async `OpenURLThen`/`WriteClipboardThen` callbacks
are not yet in 1.0.
