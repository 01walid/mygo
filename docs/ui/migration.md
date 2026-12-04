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

## Migrating with `mygo migrate-ui`

`mygo migrate-ui [dir]` rewrites the Go files under the directory (the
current one by default) from the old API toward 1.0. By default it only
lists the files it would change and the TODOs it would leave; run it
again with `-write` to apply them, then review the diff. It skips
`vendor`, `node_modules`, `build`, `.mygo` and `testdata`, and a second
run changes nothing.

It rewrites what is mechanical:

- `c *ui.Context` parameters go, and so do the `c` arguments of `ui`
  calls and of your own functions that took the context (`ui.Box(c)`
  becomes `ui.Box()`). A view that still uses `c` starts with
  `c := ui.Current()`.
- Chains of style methods on an element become one `ui.Style` literal:
  `.Padding(16).Gap(8).Bold()` becomes
  `.Style(ui.Style{Padding: s.Pad(16), Gap: 8, FontWeight: s.Bold})`,
  importing package `style` as `s` (or by its name when `s` is taken in
  the file). A length of 0 becomes `s.Px(0)` and a transparent color
  `s.Transparent`.
- Names that moved follow: `ui.Hex`, `ui.RGBA`, the alignments and the
  other values of package `style`; the theme's colors (`t.Surface`,
  `c.Theme().Accent`) become `s.Palette`'s. Renamed elements take their
  new names (`ui.Scroll` is `ui.ScrollView`, `ui.Progress` is
  `ui.ProgressBar`).
- A plain `if el.Clicked() { … }` (no init, no `else`, no `return` or
  `break` out of it) becomes `el.OnClick(func() { … })`, `Submitted()`
  `OnSubmit`, and `c.Shortcut(mods, key)` `ui.Shortcut(mods, key,
  func() { … })`. `c.Key(k)` becomes `.Key(k)` on the element.
- `ui.Text(fmt.Sprintf(…))` becomes `ui.Textf(…)`.
- Grids become boxes with `Columns` (`ui.Grid(c).Columns(3)` is a
  `ui.Box` with `Columns: s.Repeat(3, s.Fr(1))`, `ColumnTracks` and
  `RowTracks` `s.Tracks(…)`), and a grid's children keep their
  `ColumnStart`, `ColumnSpan`, `RowStart` and `RowSpan`. `.Wrap()` on a
  row is `Wrap: true`; `.Gradient(from, to, angle)` is
  `Gradient: &ui.LinearGradient{…}`.
- Methods that became `ui.Style` fields of text inputs follow them:
  `.PlaceholderColor(c)`, `.CaretWidth(w)`, `.CaretColor(c)`.
- `ui.RichText(c, spans…)` of `ui.Span` literals becomes a
  `ui.RichText(func() { … })` of `ui.Text` runs, and its `.Children(fn)`
  goes inside it; spans given otherwise become `ui.Spans(…)`. The look
  of every `ui.Span` literal moves into its `Style` (see
  [Rich text](#rich-text)).

What needs a decision gets a `// TODO(mygo 1.0): …` comment above it,
and the command lists each with its file and line:

- state a handler changes, which the view now reads only once: keep it
  in a signal and give the elements showing it the signal or a
  function;
- pointers given to inputs (`ui.TextInput(&draft)`), which take signals;
- `if`, `for` and `switch` statements that make elements, which now run
  once: `ui.Show`, `ui.For` or `ui.Dynamic`;
- polls and APIs that are gone (`Hovered()`, `DoubleClicked()`,
  `ui.Local`, `ui.Handle`…), with what replaces them (see
  [What 1.0 leaves out](#what-10-leaves-out));
- style methods called on an element after it is made, and fields set
  to 0 that a 1.0 `ui.Style` cannot tell from "not set" (`Radius(0)`,
  `Gap(0)`).
- what rich text has in other ways in 1.0: `DrawObjects`, and a span's
  `Lang` or `NoLetterSpacing`.

A file that imports `ui` with a dot is left as it is. Once the TODOs are
done, run `mygo vet`.

## Checking with `mygo vet`

`mygo vet [dir]` runs Go vet, then checks native UI for the mistakes the
1.0 model makes possible (see [the CLI](../cli.md#mygo-vet)). Each
finding has a file and a line:

- **Reads outside a binding.** A signal's `Get` (a memo's, a
  `Selector`'s `Is`, an `Async`'s or a router's reads) in a view's or
  component's body runs once, as the element is made, and never updates:
  pass the signal or a function to the property, read it in `Show`,
  `For`, `Dynamic`, `Watch` or `Effect`, or `Peek` it when once is
  meant. The same goes for formatting a `*ui.Signal` with `fmt`. This is
  the static twin of `Tester.Untracked`.
- **Elements made outside a view.** Making an element in a handler, a
  goroutine, `init` or a package variable panics; in a binding's
  function (a property's, `Effect`'s) it is made again on every change.
  Change a signal and let `Show`, `For` or `Dynamic` make it.
- **`Draw` reading signals.** `Draw` does not track: `Peek`, and call
  `el.Repaint()` from an `Effect`.
- **`ui.Current()` in a goroutine or `init`.** It panics outside the
  window's thread: take it in the view, before starting the goroutine,
  and `Post` back.
- **Writes outside handlers.** Setting a signal while a binding runs
  loops or glitches; in a view's body or an `Effect` it is reported as
  the app runs (`Tester.OwnedWrites`); from a goroutine it races. Write
  in handlers or a `Watch`'s apply, give the signal its value as it is
  made, or `Post` the write. `ui.Refresh` in a body or an effect is
  reported too.
- **Signals made in a binding.** `ui.NewSignal` in a property's function
  makes a new signal on every change.
- **Unstable `For` keys.** A constant key, or the address of the item
  the function was given, makes every row the same or a new one each
  time.
- **Zeros in `ui.Style`.** A field set to 0 sets nothing: leave it out,
  or use `s.Px(0)` for a length of zero.

The checks follow which function runs where: a function literal passed
to `OnClick` is a handler, to a `Text` property a binding, to `go` a
goroutine; a named function is checked as what its callers make it, and
not at all when that is unknown, so a finding is rarely wrong. Tests
(`_test.go` files) are not checked.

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

## What 1.0 leaves out

These pre-1.0 APIs have no twin of the same name in 1.0, on purpose:

| Pre-1.0 | 1.0 |
|---|---|
| `el.Hovered()`, `el.Pressed()`, `el.Clicked()`, `Changed()`, `Submitted()` | `Hover`/`Pressed` styles, `.OnHover`, `.OnPress`, `.OnClick`, a signal's `Effect` or `Watch`, `.OnSubmit` |
| `el.DoubleClicked()` | `.OnPointer(func(ev ui.PointerEvent) { … })` with `ev.Kind == ui.PointerPress && ev.Clicks == 2` |
| `el.RightClicked()` | `.ContextMenu(func(m *ui.Menu) { … })`, or `.OnPointer` with `ev.Button == 1` |
| `ui.Local`, `ui.Handle`, `OnUnmount` | `ui.NewSignal` in the component, `ui.Element` with `.Ref(&el)`, `ui.OnCleanup` |
| `ui.ToastBase(c, t)` | `ui.ToastViewportBase(viewport, toast)`: `toast` gets each toast's `ToastParts`; add toasts with `c.AddToast` |
| `TextInput(…).TextRanges(…)` (styled runs in a text input) | [`ui/richtext`](rich-text-editor.md)'s editor, or [`ui/editor`](code-editor.md)'s highlighting for code |
| `TextArea(…).TrackLines(&lines)`, `ui.TextLines` | [`ui/editor`](code-editor.md)'s `View`, which has line numbers and gutters |
| `p.MeasureText(width, spans…)`, `c.MeasureText` | `ui.ShapeText(s, style, width)` (`p.ShapeText` in a `Draw`) and the layout's `Width` and `Height` |
| `p.TextLine(l, x, y, colorAt)` | `p.TextColored(l, x, y, color, colorAt)` |
| `ui.Grid`, `ui.Fr`, `ui.GridState` | a `ui.Box` with `Style.Columns` (`s.Tracks`, `s.Fr`); `ui.GridView` for a long virtualized grid |

Some APIs left out of the first 1.0 builds are back with 1.0's shapes:
`TruncateMiddle`, `TruncateStart` and `PreserveSpaces` are methods of
`ui.Element`; `MaxLength` and `OnPaste` of text inputs and areas, with
`Keyboard`, `ReturnKey` and `Autofill` on areas too; `PlaceholderColor`
and `CaretWidth` are fields of `ui.Style`; `CheckboxState`,
`SelectBaseOpen` (with a `*ui.Signal[bool]`), `TextInputBufferBase`,
`TextAreaBufferBase`, `ui.ImageSize`, `ui.SafeToOpen`, `SVG.WithDark`,
`Painter.StrokePathConicGradient` and `chart.AnimatedLinear.Peek` keep
their names.

## Rich text

Before 1.0, `ui.RichText(c, spans...)` took `ui.Span`s, each with its
look in fields of its own, and the text elements in its `Children`
continued its words. In 1.0 a `RichText` is made of the elements made
inside it, as HTML's inline elements make one: a `ui.Text`, `ui.Textf`
or `ui.Link` inside it is a run of its words, its `Style` over the
paragraph's, following its own signals.

```go
// Before 1.0
ui.RichText(c,
	ui.Span{Text: "Saved "},
	ui.Span{Text: name, Weight: 600},
	ui.Span{Text: " to "},
	ui.Span{Text: "Documents", Color: t.Accent, Underline: true},
)
ui.RichText(c).Children(func() {
	ui.Text(c, "Read ")
	ui.Link(c, "the guide", url)
	ui.Text(c, " to get started.")
})

// 1.0
ui.RichText(func() {
	ui.Text("Saved ")
	ui.Text(name).Style(ui.Style{FontWeight: s.Semibold})
	ui.Text(" to ")
	ui.Text("Documents").Style(ui.Style{TextColor: s.Palette.Accent, Underline: true})
})
ui.RichText(func() {
	ui.Text("Read ")
	ui.Link("the guide", url)
	ui.Text(" to get started.")
})
```

Runs made from data, as a highlighter's tokens, are `ui.Spans`: a
`[]ui.Span`, or a function, signal, memo or `Async` of them, which it
follows. Inside a `RichText` they continue its words; alone they are a
paragraph of their own, as the old `RichText(c, spans...)` was:

```go
// Before 1.0
ui.RichText(c, tokens...)

// 1.0
ui.Spans(tokens)
```

A `ui.Span` is now `Text`, a `Style`, and the inline objects of a layout
an app shapes itself (`ObjectWidth`, `ObjectHeight`, `ObjectDescent`,
for `ui.ShapeRichText`). Its other fields moved into its `Style`, or to
the run that replaces it:

| Pre-1.0 `ui.Span` | 1.0 |
|---|---|
| `Font`, `Size`, `Weight`, `Italic`, `Color` | `Style.Font`, `FontSize`, `FontWeight`, `Italic`, `TextColor` |
| `Underline`, `WavyUnderline`, `DottedUnderline`, `Strikethrough`, `DecorationColor`, `DecorationThickness`, `UnderlineOffset` | the `Style` fields of the same names |
| `Background`, `Radius`, `LetterSpacing`, `BaselineShift` | the `Style` fields of the same names |
| `Features` | `Style.FontFeatures` |
| `Shadow`, `Stroke` | `Style.TextShadow`, `Style.TextStroke` |
| `PaddingX`, `PaddingY`, `PaddingStart` | `Style.Padding`: left and right take room in the line, the larger of the two at the start; top and bottom only paint (`s.Pad(y, x)`) |
| `Lang` | `Lang` on the `RichText`, which its runs take |
| `NoLetterSpacing` | none: a run's zero `LetterSpacing` is the text's |

The methods for what a text held, and the objects drawn in it, went too:

| Pre-1.0 | 1.0 |
|---|---|
| `RichText(c).Children(fn)` | `ui.RichText(fn)` |
| `ui.Span{Text: "\uFFFC", ObjectWidth: w, …}` with `.DrawObjects(fn)` | an element inside the `RichText`, where it stands among the words: `ui.Box().Style(ui.Style{Width: s.Px(w), Height: s.Px(h)}).Draw(fn)`, `BaselineShift` moving it below the baseline |
| `ui.TextObject`, `TextLayout.Objects()` | the glyphs of a layout marked `Object` |
| a link's own menu or tooltip | `.ContextMenu(…)`, `.Tooltip(…)` or `ui.TooltipBase(run, …)` on the `Text` or `Link` inside the `RichText` |

A `Text` holds no elements: `Children` on it panics, saying to use a
`RichText`. A `ui.Span` is not comparable with `==`. See
[Text](text.md#rich-text) for runs, links and elements in a sentence.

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
[Performance](performance.md#count-budgets)), and run `mygo vet` (above)
in CI.
