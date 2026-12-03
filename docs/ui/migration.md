# Migrating to 1.0 `ui`

MyGo 1.0 replaces the immediate-mode `ui` engine with a retained,
signal-based engine. Before 1.0, your view function (`func(c *ui.Context)`)
ran on every frame and rebuilt the whole tree whenever anything changed.
In 1.0, a view (`func()`) **runs once** when the window opens; elements
last as long as they stay mounted, and only the properties bound to
changed signals update, lay out and paint.

## What changed at a glance

| Pre-1.0 (immediate mode) | 1.0 (retained, signal-based) |
|---|---|
| `func(c *ui.Context)` runs every frame | `func()` runs once; window services via `c := ui.Current()` |
| `ui.Column(c)`, `ui.Button(c, "Save")` | `ui.Column()`, `ui.Button("Save")` (implicit parent stack) |
| Plain struct fields or `ui.Local(el, key, init)` | `ui.NewSignal(v)`, `ui.NewSignalFunc(v, eq)`, `ui.NewMemo(fn)` |
| `if ui.Button(c, "Save").Clicked() { ... }` | `ui.Button("Save").OnClick(func() { ... })` |
| Bound pointers (`ui.TextInput(c, &draft)` + `.Submitted()`) | Signals (`ui.TextInput(draft).OnSubmit(...)`, `ui.Checkbox(done, "Done")`, `ui.Slider(vol, 0, 1)`) |
| Plain `if` and `for` in the view body | `ui.Show`, `ui.For`, `ui.Dynamic` |
| Fluent style methods (`.Padding(16).Gap(8).Bold()`) | `ui.Style{Padding: s.Pad(16), Gap: 8, FontWeight: s.Bold}` with `s "github.com/egoist/mygo/style"` |
| `ui.Grid(c).ColumnTracks(ui.FitContent(), ui.Fr(1)).ColumnSpan(2)`, `.Wrap()`, `.GapX(8)` | `ui.Style{Columns: s.Tracks(s.FitContent(), s.Fr(1))}`, `ColumnSpan: 2`, `Wrap: true`, `GapX: 8` on the child's or container's style |
| `if row.Hovered() { row.Background(t.SurfaceHover) }` | `Hover: &ui.Style{Background: s.Palette.SurfaceHover}` (also `Pressed`, `Focused`, `Disabled`, `Checked`) |
| `t := c.Theme(); ...Background(t.Surface)` | `s.Palette.Surface`, `s.LightDark(light, dark)`, and `theme.Resolve(c)` |
| `ui.Handle` + `.Bind(&h)` for identity across frames | `ui.Element` lasts as long as the element (`.Ref(&el)`, `el.Focus()`, `el.Bounds()`, `el.Valid()`) |
| `ui.Local` + `io.Closer` / `OnUnmount` | `ui.Effect` and `ui.OnCleanup` |
| `c.Services()` / `win.Update(...)` from goroutines | Capture `c := ui.Current()` before starting the goroutine, then `c.Post(func() { ... })` (or `win.Update`) |
| `ui.Text(c, fmt.Sprintf("%d items", app.n))` | `ui.Textf("%d items", count)` or `ui.Text(func() string { ... })` |
| `Draw` ran on every frame rebuild | `Draw` does not track signals; read with `Peek` and call `el.Repaint()` from an `Effect` or handler |

## Before and after

A small counter and filterable list before 1.0:

```go
// Pre-1.0
type App struct {
	count int
	draft string
	items []string
}

func (a *App) view(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
		ui.Text(c, fmt.Sprintf("%d", a.count)).FontSize(32).Bold()
		if ui.PrimaryButton(c, "+").Clicked() {
			a.count++
		}
		if ui.TextInput(c, &a.draft).Placeholder("Add item").Submitted() && a.draft != "" {
			a.items = append(a.items, a.draft)
			a.draft = ""
		}
		if len(a.items) == 0 {
			ui.Text(c, "Empty").TextColor(t.TextMuted)
		} else {
			for i, it := range a.items {
				ui.Text(c.Key(i), it)
			}
		}
	})
}
```

The same view in 1.0:

```go
// 1.0
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	page  = ui.Style{Width: s.Fill, Height: s.Fill, Padding: s.Pad(16), Gap: 8}
	big   = ui.Style{FontSize: 32, FontWeight: s.Bold}
	muted = ui.Style{TextColor: s.Palette.TextMuted}
)

type Item struct {
	ID   int
	Name string
}

func appView() {
	count := ui.NewSignal(0)
	draft := ui.NewSignal("")
	items := ui.NewSignalFunc([]Item(nil), nil)
	add := func() {
		if text := draft.Peek(); text != "" {
			items.Update(func(xs []Item) []Item { return append(xs, Item{ID: len(xs), Name: text}) })
			draft.Set("")
		}
	}

	ui.Column().Style(page).Children(func() {
		ui.Textf("%d", count).Style(big)
		ui.PrimaryButton("+").OnClick(func() { count.Update(func(n int) int { return n + 1 }) })
		ui.TextInput(draft).Placeholder("Add item").OnSubmit(add)
		ui.Show(func() bool { return len(items.Get()) == 0 }, func() {
			ui.Text("Empty").Style(muted)
		}, func() {
			ui.For(items, func(it Item) int { return it.ID }, func(it Item) {
				ui.Text(it.Name)
			})
		})
	})
}
```

## Key steps

### 1. Move mutable view state into signals

Replace struct fields read by the view with `*ui.Signal[T]` (via
`ui.NewSignal` for comparable types, or `ui.NewSignalFunc` for slices,
maps and structs containing them). Derived values become `*ui.Memo[T]`
(`ui.NewMemo` / `ui.NewMemoFunc`). State local to a component is created
inside that component function; state shared across components or windows
lives on your app struct and is passed in.

### 2. Replace polling with handlers and signal bindings

Remove `.Clicked()`, `.Changed()`, `.Submitted()`, `.Hovered()` and
`.Pressed()` checks:

- Actions become callbacks: `.OnClick`, `.OnSubmit`, `.OnHover`,
  `.OnPointer`, `.OnKey`, `.OnFocus` and `ui.Shortcut(mods, key, fn)`.
- Editing controls take a signal directly (`ui.TextInput(draft)`,
  `ui.Checkbox(done, "Done")`, `ui.Switch(on, "Sync")`,
  `ui.Slider(vol, 0, 1)`). React to changes with a binding, a memo,
  `ui.Effect` or `ui.Watch`.
- Interactive looks become state fields on `ui.Style` (`Hover`,
  `Pressed`, `Focused`, `Disabled`, `Checked`), which update without
  running any binding.

### 3. Replace conditional and loop control flow with `Show`, `For` and `Dynamic`

Plain `if` and `for` inside a component run once at mount. Replace
state-dependent branches and loops with:

- `ui.Show(cond, then, otherwise...)` for conditional subtrees.
- `ui.For(items, key, row)` for keyed collections (rows with unchanged
  keys stay mounted and move in place; put mutable per-row fields in
  signals of their own so edits update only the affected property).
- `ui.Dynamic(func() { ... })` when plain Go `if`/`switch`/`for` is
  clearer; keep it small, because its whole subtree remounts on change.
- `ui.List`, `ui.Table`, `ui.Tree` and `ui.GridView` for long virtualized
  collections.

### 4. Convert fluent styles to `ui.Style` and package `style`

Import `s "github.com/egoist/mygo/style"` alongside `"github.com/egoist/mygo/ui"`.
Define reusable `ui.Style` values at package level and compose them with
`.With(...)` or `ui.Styles(...)`. Replace `c.Theme().X` inside styles
with `s.Palette.X` tokens (and `s.LightDark(light, dark)` for custom
light/dark pairs), which follow theme changes without bindings.

### 5. Drop `c *ui.Context` from component signatures

Remove the `c *ui.Context` parameter from components and element
constructors. Where a component needs window services (`Theme`,
`SetTheme`, `Post`, `After`, `Clipboard`, `Toast`, `OpenURL`,
`Preferences`), call `c := ui.Current()` at the top of the function or
inside a handler/effect. Capture `c` before launching a goroutine.

### 6. Replace `ui.Handle` and `ui.Local`

- `ui.Element` no longer expires after one frame: store it directly or
  capture it with `.Ref(&el)` to call `el.Focus()` or `el.Bounds()` from
  handlers.
- Replace `ui.Local` with local `ui.NewSignal` values inside the
  component, and replace `io.Closer` / `OnUnmount` with `ui.OnCleanup`.

## Common pitfalls

- **Reading a signal once in a view body.** Because a component runs once,
  writing `ui.Text(fmt.Sprintf("%d", count.Get()))` reads `count` once
  and never updates. Pass the signal to `ui.Textf("%d", count)` (note:
  `ui.Textf` takes signals or memos as arguments, not `func()`), or pass
  a closure to `ui.Text(func() string { ... })`. Development builds log
  untracked reads with file and line, the [inspector](inspector.md) lists
  them under **Issues**, and `Tester.Untracked()` returns them so tests
  catch them automatically:

  ```go
  if u := tt.Untracked(); len(u) > 0 {
  	t.Fatalf("untracked signal reads: %v", u)
  }
  ```

  When reading a signal once on purpose (for example, initializing local
  state), use `sig.Peek()` or `ui.Untrack(...)`.
- **Zero values in `ui.Style` mean "not set".** To set an explicit zero,
  use `s.Px(0)`, `s.Pad(0)`, `s.Frac(0)`, `s.Transparent` or
  `s.Pose{Scale: 1}`.
- **Creating elements outside a view.** Calling `ui.Text(...)` or
  `ui.Button(...)` inside an `OnClick` handler or a goroutine panics.
  Change a signal instead and let `Show`, `For` or `Dynamic` update the
  tree.
- **Slices and maps in signals.** `ui.NewSignal` requires a comparable
  type. Use `ui.NewSignalFunc(init, equal)` (or `nil` to notify on every
  `Set`), and clone before mutating when using an equality function so
  `Set` sees a distinct value.

## Verification

Run your test suite on `ui.Tester`, assert `len(tt.Untracked()) == 0` at
the end of every UI test, and check `tt.Stats()` on hot paths (see
[Performance](performance.md#count-budgets)). An automated `mygo
migrate-ui` codemod for the 1.0 rewrite is not yet available.
