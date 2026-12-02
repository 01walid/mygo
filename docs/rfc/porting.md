# Porting to the 1.0 `ui`

The retained engine (docs/rfc/retained-ui.md) replaced `ui` on the branch
`t3/retained-mode-rewrite-1-0`. What imported the old `ui` was taken off
the branch, and comes back as it is ported. The old code is the reference:
read it at the branch's base, `53e31139c`, with
`git show 53e31139c:ui/<file>` (not `main`, which is older on this
machine).

## The new API, in short

- A view is a function `func(c *ui.Context)` that runs **once** and makes
  elements: `ui.Box`, `ui.Column`, `ui.Row`, `ui.Text`, `ui.Textf`,
  widgets. `Element.Children(fn)` runs fn once, now, making the children.
- State is signals: `ui.NewSignal`, `ui.NewSignalFunc` (types `==`
  doesn't compare), `ui.NewMemo`, `ui.Effect`, `ui.NewSelector`,
  `ui.Batch`, `ui.Untrack`, `ui.OnCleanup`. Properties take a value, or a
  function, signal or memo giving one (`StringValue`, `BoolValue`,
  `FloatValue`, `StyleValue`), which they then follow. A plain value makes
  no binding.
- Structure that changes: `ui.Show`, `ui.For` (keyed rows, kept and
  moved), `ui.Dynamic` (plain Go, made again when what it read changes).
- Collections: `ui.List`, `ui.Table`, `ui.Tree`, `ui.GridView` take
  items (a slice, or a function, signal or memo of one), a key and a
  row function, and make only the rows in view, keyed. Selection is a
  `*ui.Signal[K]` (`Select`) or a `*ui.Set[K]` (`SelectMany`, made with
  `ui.NewSet`), whose readers follow only their own keys. A widget of
  its own lays out its children with a virtual container (`virtual.go`,
  `flagVirtual`): see the comment at the top of that file.
- Looks are one value, `ui.Style`, set with `Element.Style`. Its zero
  fields are unset; `Style.With` merges. Colors of the theme are
  `ui.Palette.X` tokens, resolved at paint. A widget gives its element a
  base style with `baseStyle`, which the app's `Style` merges over.
  States: `Hover`, `Pressed`, `Focused`, `Disabled`, `Checked` styles.
- Behavior is methods: `OnClick`, `OnHover`, `OnPointer`, `OnKey`,
  `OnFocus`, `Focusable`, `Disabled`, `Hidden`, `Checked`, `Label`,
  `Role`, `Draw` (custom painting with `*ui.Painter`), `Repaint`,
  `Bounds`, `Focus`, `Ref`. `ui.Shortcut(c, mods, key, fn)`.
- Handlers run between frames, batched and untracked. No `Clicked()`
  answered during a build, no bound `*string`: widgets take signals.

## How a port is done

1. Read the old widget and its tests at `53e31139c`.
2. Write it on the new engine: an element with a base style and
   `Palette` colors, behavior through handlers, state in signals or in
   the node's side record (`e.x(id)`), painting through `Draw` where the
   engine's boxes and texts are not enough.
3. Port its tests to `Tester`: `Click`, `Key`, `Type`, `Focus`, `Hover`,
   `Scroll`, `Drag`, `Texts`, `HasText`, `Checked`, `Find`, `Stats`,
   `Untracked`. Add a count budget where the widget is meant to be cheap
   (what a change runs, measures, shapes and paints: `Tester.Stats`).
4. Keep it out of apps that do not use it ("Apps pay only for what they
   use" in AGENTS.md).
5. `go vet` on darwin, linux, windows and js/wasm; `go test ./ui/...`.

## What is left

Ported: the engine, `Button`, `PrimaryButton`, `Checkbox`, `Switch`,
`Slider`, `ProgressBar`, `TextInput` (one line), `ScrollView`,
`Divider`, `Spacer`; the collections: `List` (virtual, fixed or
measured rows, keyboard, single and multiple selection, type to
choose), `Table` (headers, widths the user drags, sort order), `Tree`
(expand and collapse, by keys too), `GridView`; `examples/counter-native`;
`native/internal/roundtrip/app`.

Left of the collections, from the old `ListState`: following the end
(`FollowEnd`, its animation), rows that glide as they move
(`MoveAnimation`), sticky section headers, reordering and dragging rows
out, drag to choose, a Table's cells chosen as a block (`CellSelect`),
its columns moved by dragging, sorting by several columns, frozen and
virtual columns, header and cell menus, the right-click that chooses,
editable text in rows, and horizontal scrolling. Scrolling repaints the
rows in view, which move: replaying their ops translated is the paint
side of the RFC still to do.

To port, in waves:

1. **Text and input**: `TextArea` (many lines), selectable text, spans
   (rich text) in `Text`, `Link`, number, decimal, date and time inputs,
   `Form`, the input method client (`text_input_client.go`).
   **Overlays**: layers above the
   view (popover, tooltip, dialog, alert dialog, menu, context menu,
   toast, select, combobox, autocomplete), with focus and Escape.
2. **Motion**: transitions and springs of style properties, content
   transitions, presence (exits that animate). **Navigation**: `Router`,
   tabs, sidebar, split, toolbar, breadcrumbs. **Drawing**: images,
   bitmaps, SVG, icons, paths, gradients, per-corner radii, transforms,
   shadows, materials, the web view in native UI, drag and drop, file
   drops.
3. The subpackages (`ui/editor`, `ui/richtext`, `ui/markdown`,
   `ui/chart`, `ui/command`, `ui/mobile`, `ui/netimage`, `ui/video`,
   `ui/shader`, `ui/golden`), the plugins (`game`, `glass`, `loading`,
   `render`, `sfsymbols`, `terminal`, `updater/native`), the examples,
   `benchmarks/mygo`, `internal/inputlatency`, `website/docs-demo`, the
   tests of package `mygo` that show native UI, `internal/e2e`'s native
   UI tests and its harness (`e2e_test.go`), `mygo vet`'s and `mygo
   migrate-ui`'s checks for the new API, and the docs (`docs/ui`, the
   Native UI section of docs/architecture.md).
