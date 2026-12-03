# Testing

`ui.NewTester` runs a view without a window, as fast as a unit test: it
mounts the view once, lays out and paints frames in memory, finds
elements by their text or `Label`, and clicks, types, scrolls and presses
keys.

```go
func TestCounter(t *testing.T) {
	count := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.Textf("%d", count)
			ui.Button("Increment").OnClick(func() {
				count.Update(func(n int) int { return n + 1 })
			})
		})
	}, 320, 240)
	if err := tt.Click("Increment"); err != nil {
		t.Fatal(err)
	}
	if count.Peek() != 1 || !tt.HasText("1") {
		t.Errorf("count %d, texts %q", count.Peek(), tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
}
```

Elements are found by their `Label`, or by their text for text elements:
`tt.Click("Close")`, `tt.Find("Volume")`, `tt.Focused("Name")`. Lookups
search layers on top (dialogs, popovers, menus) before the main view,
skipping hidden and exiting elements. `Click`, `Hover`, `Focus` and
`RightClick` target the center of `Find(s)` and return an error if no
matching element exists; `ClickAt`, `RightClickAt`, `MoveTo`, `Press` and
`Release` send input at explicit `ui.Point` coordinates.

## What a tester does

- **Pointer.** `tt.Click`, `tt.ClickAt(p)`, `tt.ClickCount(p, clicks)` (2
  for a double click, 3 for a triple click), `tt.RightClick`,
  `tt.RightClickAt(p)`, `tt.Hover`, `tt.MoveTo(p)`, `tt.Press(p, mods)`
  and `tt.Release(p)`, `tt.PressButton(p, button, clicks)` and
  `tt.ReleaseButton(p, button)` (button 0 primary, 1 secondary),
  `tt.HoldModifiers(mods)` for modifier keys held during pointer events,
  `tt.UsePointer(pointer, pressure)` for the device the presses come from
  (a pen at a pressure, for `PointerEvent.Pointer` and `Pressure`),
  `tt.Drag(from, to)`, `tt.Scroll(p, dx, dy)` (precise touchpad scroll),
  `tt.Wheel(p, dx, dy, precise, mods)` (precise DIPs or mouse wheel lines
  of 40 DIPs each), and `tt.Pinch(p, scale)`.
- **Touch.** `tt.FingerDown(p)`, `tt.FingerMove(p)`, `tt.FingerUp(p)`,
  `tt.FingerCancel()` (panning, flinging and overscroll, as on phones),
  `tt.FingersMoving()` (whether a fling or bounce is still running),
  `tt.EditMenu()` and `tt.Magnifier()` (the system's edit menu over a
  text a finger edits, and its magnifier as a finger drags a handle), and
  `tt.Touch(id, phase, p)` for multi-touch `OnTouch` handlers.
- **Drag and drop.** `tt.DragFiles(p)`, `tt.DragFilesOut()`,
  `tt.DropFiles(p, paths...)`, `tt.DragData(p, data, ops)`,
  `tt.DragDataOut()`, `tt.DropData(p, data, ops)`, `tt.DataDrag()` and
  `tt.FinishDataDrag(result)`.
- **Keyboard and text.** `tt.Key(mods, key)`, `tt.KeyUp(mods, key)`,
  `tt.KeyPress(mods, key)` and `tt.KeyRelease(mods, key)` (setting
  `KeyEvent.Physical`), `tt.Type(s)` (commits text into the focused
  element), `tt.Compose(s, caret)` (IME preedit composition),
  `tt.Command(name)` (Edit/Format menu commands such as `"copy"` or
  `"bold"`), `tt.Focus(s)`, `tt.Focused(s)`, `tt.TextInputState()`,
  `tt.Clipboard()`, `tt.SetClipboard(s)`, `tt.ClipboardData()`,
  `tt.SetClipboardData(d)`, and `tt.FailClipboard(err)` and
  `tt.FailOpenURL(err)`, which make writes of the clipboard and opened
  URLs fail with `err` (for `WriteClipboardThen` and `OpenURLThen`).
- **Menus.** `tt.RightClick` opens a context menu; `tt.Menu()` lists the
  labels of the showing system menu (`"-"` for separators),
  `tt.SystemMenu()` returns it, `tt.ChooseMenuItem("Move to", "Archive")`
  activates an item, and `tt.CloseMenu()` dismisses it.
  `tt.SetSystemMenus(false)` switches to menus drawn in the window, as in
  browsers.
- **The window.** `tt.Resize(w, h)`, `tt.SetScale(s)`, `tt.SetDark(dark)`,
  `tt.SetPreferences(pr)`, `tt.SetReduceMotion(on)`, `tt.SetLocale(tag)`,
  `tt.SetFocused(on)` (window gaining or losing keyboard focus),
  `tt.SetTitleBar(bar)`, `tt.SetVibrancy(on)`, `tt.SetNativeGlass(on)`,
  `tt.SetInsets(top, right, bottom, left)`, `tt.WindowDrags()`,
  `tt.TitleBarDoubleClicks()`, `tt.MaximizeButton()` and
  `tt.DragRegionAt(p)`.
- **What it shows.** `tt.Texts()`, `tt.HasText(s)`, `tt.Find(s)`,
  `tt.Checked(s)`, `tt.Cursor()`, `tt.OpenedURLs()`, `tt.WebViewAt(p)`
  (the [web view](web-view.md) taking the pointer at `p`, nil for none),
  `tt.Access()` (the accessibility tree), `tt.Image()` (renders the last frame to an
  `*image.RGBA` on the CPU), and `ui.Render(view, w, h, scale)` (renders
  a single frame without keeping a tester).
- **Frames and time.** `tt.Frame()` drains posted callbacks (`c.Post`),
  runs due timers (`c.After`), and lays out and paints a frame. A tester
  has a virtual clock that stands still until `tt.Advance(d)` moves it
  forward by `d` and runs a frame: never sleep in tests, advance the
  clock instead. `tt.Animating()` reports whether transitions are moving
  and `tt.FrameRequested()` whether the last frame asked for another (or
  callbacks were posted):

  ```go
  tt := ui.NewTester(panelView, 320, 240)
  tt.Click("More")
  tt.Advance(100 * time.Millisecond) // mid-transition
  tt.Advance(time.Second)            // settled
  if tt.Animating() || tt.FrameRequested() {
  	t.Error("the panel keeps asking for frames")
  }
  ```

## Work budgets and untracked reads

Because 1.0 views are retained and driven by signals, tests can assert
both correctness and frame cost by counts rather than wall-clock time.

`tt.Stats()` returns a `ui.Stats` with cumulative counts for the tester:
`Frames`, `Made` (nodes created), `Measured`, `Arranged`, `Shaped` (texts
shaped), `Painted`, `Reused` (subtrees copied from the last frame),
`Moved` (subtrees copied translated), and `Bindings` (bindings and
effects run). Snapshot `tt.Stats()` before and after an action to check
that a change only touches what it should:

```go
before := tt.Stats()
count.Set(2)
tt.Frame()
after := tt.Stats()
if after.Made != before.Made {
	t.Errorf("updating text made %d nodes", after.Made-before.Made)
}
```

`tt.Untracked()` returns file and line locations where a signal was read
in a view body outside any binding or effect since the tester was
created — reads that run once and never update. Checking `tt.Untracked()`
at the end of a test catches forgotten closures or missing `Peek()` calls.

## Accessibility

`tt.Access()` returns the `*platform.AccessTree` built for assistive
technology from the current element tree, with each node's role, name,
value, states (`Checked`, `Selected`, `Disabled`, `Expanded`, etc.) and
bounds. `tt.AccessByRole(role, name)` finds an element by its role and
accessible name, as Testing Library's `getByRole` ("" for any name),
`tt.AccessNamed(name)` by its name alone, and `tt.AccessAll()` lists every
element in reading order, each a `ui.AccessInfo` with its role, name,
value, states and properties ([accessibility](accessibility.md#testing)).
Reading them does not run a frame.

```go
if a, ok := tt.AccessByRole(ui.RoleButton, "More"); !ok || !a.Expanded {
	t.Errorf("More: %+v", a)
}
```

`tt.UseScreenReader()` has the window read as by a screen reader, after
which `tt.Announcements()` returns the texts the view announced since it
was last called, from `c.Announce`, toasts and live regions (what is
added to a `RoleLog` and a `RoleStatus`'s new text); `tt.Alerts()`
returns what a `RoleAlert` read out at once:

```go
tt.UseScreenReader()
tt.Click("Export")
if got := tt.Announcements(); !slices.Equal(got, []string{"Exported 12 photos"}) {
	t.Errorf("announced %q", got)
}
```

## Starting settings

`ui.NewTesterWith(view, w, h, opts)` makes a tester as `NewTester` does,
with the settings of `ui.TesterOptions` from the first frame, which the
view's first run sees: `Dark`, `ReduceMotion`, `Preferences`, and `Now`,
the time the virtual clock starts at, so that a drawing that reads the
time draws the same pixels in every run:

```go
tt := ui.NewTesterWith(view, 400, 300, ui.TesterOptions{
	Dark: true,
	Now:  time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC),
})
```

## The window and the system

`tt.SetWindowActive(false)` draws the window as one behind others,
`tt.SetWindowHidden(true)` hides it, `tt.SetRegion(r)` changes the
user's formats, and `tt.SetPreferences(p)` the desktop's settings, each
as the system would, for the signals of `c.WindowActive()`,
`c.WindowHidden()`, `c.Region()` and `c.Preferences()`.
`tt.SetZoom(z)` zooms the content as `c.SetZoom` does; the tester's
coordinates stay the window's: `Find`, `ClickAt`, `MoveTo`, `Scroll`,
`Access` and `TextInputState` are in its DIPs, `z` times the view's.

## Testing the built app

A tester runs a view inside `go test`. To test the app as built, with its
real windows, from another process, as an end-to-end test runner or an
agent does, import the [automation plugin](../plugins/automation.md) into
a test build: it reads the elements of every window by their labels or
their `Element.Key`, acts on them, and drives the app over its socket.
