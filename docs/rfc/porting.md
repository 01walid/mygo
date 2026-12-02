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
  `Context.After` runs one later (a Tester runs it as `Advance` passes
  its time), `Context.Post` from another goroutine.
- A component outside package ui that makes an element its caller styles
  gives it a base style with `Element.BaseStyle`, which the caller's
  `Style` merges over (a chart's plot and its area).
- Colors that differ by appearance but are not the theme's are
  `ui.LightDark(light, dark)`, resolved at paint as `Palette`'s are: a
  theme change repaints and makes nothing (markdown's code and alerts).
- Drawing: `Painter.FillPath`, `StrokePath` (`ui.Path` with caps, joins,
  dashes, trim and fill rules) and `StrokePolyline`, as masks in the
  glyph atlas; a `Draw` function reads no signal, so what it draws
  repaints with `Element.Repaint`, as from an `Effect`.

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
`Slider`, `ProgressBar`, `TextInput` and `TextArea` (one editor,
textedit.go, a paragraph at a time), `RichText` with `Spans`,
`Element.Selectable` (within one text), `Link`, `NumberInput`,
`DecimalInput`, `ScrollView`, `Divider`, `Spacer`; `Image`, `Icon`,
`Bitmap`, `SVG`; navigation and
structure: `Router` (history, params, layouts with `Route.View`, pages
kept hidden near the one shown, focus, Links to paths), `BackButton`,
`ForwardButton`, `Tabs` with `TabPanels`, `Segmented`, `Sidebar` with
`SidebarSection`, `SidebarItem` and `Badge`, `Split` (and its vertical
and percent kinds, `Reset`, `Second`, `Gap`, `Limits`), `Toolbar`,
`Collapsible`, `Accordion`, `Breadcrumbs`, `Stepper`, `Meter`, `Rating`,
`Avatar`; `examples/counter-native`;
`native/internal/roundtrip/app`. Overlays: the engine's layers
(`ui/layer.go`: anchored and window-filling roots above the view, modal
ones holding the pointer, the focus, the shortcuts and assistive
technology, dismissed by a press outside or Escape, the focus given back
as they close), `Overlay`, `Popover`, `Dialog`, `AlertDialog`,
`Element.Tooltip`, menus (`Element.ContextMenu`, `Element.Menu`,
`MenuButton`, the system's through `surface.Conn.PopupMenu`, and drawn in
the window: `PopoverMenu`, `PopoverMenuButton`, `SetMenuPresentation`),
`Select`, `Combobox`, toasts (`Context.Toast`, `ToastAction`,
`AddToast`, `CloseToast`). The collections: `List` (virtual, fixed or
measured rows, keyboard, single and multiple selection, type to
choose), `Table` (headers, widths the user drags, sort order), `Tree`
(expand and collapse, by keys too), `GridView`.

The subpackages, first wave: `ui/markdown` and its parser (blocks keyed
by where they start, so a streamed token changes the last block alone,
checked by a count budget; reveal and fade; tables, code blocks
highlighted by `ui/syntax` with copy, tasks, alerts, footnotes, images,
mentions and references, the hooks), `ui/syntax` (the code editor's
languages and tokenizers, without ui, for markdown now and the editor's
port later), `ui/chart` (scales, ticks, curves, stacking, pies,
downsampling, the min-max index, `Plot` with axes in rows and columns,
marks, `Select`), `ui/command` (the palette in a dialog over a virtual
list), `ui/netimage`, `ui/golden`; `examples/markdown-chat`,
`examples/chart-streaming`. The drawing they needed: paths and
polylines (above).

Left of them: markdown's copying across blocks and as Markdown or HTML
(it waits for a selection shared by a container's texts), inline
objects (`InlineMath`, `LinkIcon`), link menus, previews and tooltips,
anchors and scrolling to a heading (`Anchor`, `AnchorBlock`, footnote
references), front matter's collapsible block, nested views sharing a
selection, `ShareSelection`, code's tab size, images' aspect ratio as
they shrink, and Reduce Motion for the fade; a chart's grid lines and
marks animating between values (with Motion), its axes as a grid, and
announcing the point chosen; the palette's active descendant and the
combobox's states for assistive technology; netimage's EXIF
orientation; the paths' gradients, transforms, clip paths and the CPU
layers the old atlas spilled into; a frame clock for animations (the
examples tick with `After`).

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

1. **Text and input**: a selection shared by the texts of a container,
   links within a `RichText` reached by the keyboard and assistive
   technology, inline objects and the rest of the old `Span` (wavy and
   dotted lines, padding, shadows, strokes), a text area that lays out
   only the paragraphs in view, caret blinking, context menus of text,
   password fields, date and time inputs, `Form` and fields (labels,
   descriptions, errors: `DecimalInput` shows its fault by color alone),
   the input method client (`text_input_client.go`).
   **Overlays, what is left**:
   autocomplete; the headless bases (`PopoverBase`, `DialogBase`,
   `SelectBase[T]`, `ComboboxBase`, `TooltipBase`, `ToastViewportBase`)
   and `AttachTo`'s anchors as public API; menus' item `Content`, `Icon`,
   `ID`, `Highlighted`, `EditItems` and text inputs' own context menus,
   choosing by press, drag and release, and the pointer's aim toward a
   submenu; enter and exit motion (with Motion); toasts read out by
   screen readers.
2. **Motion**: transitions and springs of style properties, content
   transitions, presence (exits that animate). **Navigation**, what
   the first port left: the router's transitions (slide, fade, match)
   and its phones' system stack (`SystemStack`, `HideTabs`, swipe back),
   the browser's history (router_js.go), announcing a page's title to
   screen readers as it shows, the history buttons' menu of pages, a
   toolbar's overflow menu (it waits for menus), a sidebar's item
   chosen as assistive technology focuses it, collapsibles opening and
   closing with motion, a stepper repeating while held, the bases
   without a look (`TabsBase`, `SegmentedBase`, `CollapsibleBase`,
   `AccordionBase`), and right to left. **Drawing**: gradients (of paths too), clip paths, per-corner radii, transforms,
   shadows, materials, the web view in native UI, drag and drop, file
   drops.
3. The subpackages (`ui/editor`, building its highlighters on
   `ui/syntax`, `ui/richtext`, `ui/mobile`, `ui/video`, `ui/shader`),
   the plugins (`game`, `glass`, `loading`, `render`, `sfsymbols`,
   `terminal`, `updater/native`), the other examples, `benchmarks/mygo`,
   `internal/inputlatency`, `website/docs-demo`, the tests of package
   `mygo` that show native UI, `internal/e2e`'s native UI tests and its
   harness (`e2e_test.go`), `mygo vet`'s and `mygo migrate-ui`'s checks
   for the new API, and the docs (`docs/ui`, among them chart.md and
   markdown.md, and the Native UI section of docs/architecture.md).
