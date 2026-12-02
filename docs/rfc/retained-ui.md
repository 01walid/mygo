# RFC: a retained `ui` with signals for MyGo 1.0

Status: draft, for the maintainer's decision (2026-12-03).

## Why

Today `ui` builds every window's whole tree again whenever anything
changes, the way Dear ImGui does. Some fast paths avoid it: hover read only
while painting repaints the last frame (#1590), and a `List` builds only the
rows in view. But a change to any state builds every element, whatever
changed. Measured on `ui/framecost_bench_test.go` on an Apple M5, with rows
that each hold a label and a button and are not virtualized:

| Change | 1,000 rows | 3,000 rows |
|---|---|---|
| One label changes | 1.6 ms | 7.0 ms |
| Nothing changes, a frame is built | | 6.3 ms |
| One character typed (2 builds) | | 8.0 ms |
| Hover only (repaint, no build) | | 0.27 ms |

A frame at 120 Hz has 8.3 ms. Each element also keeps a `node` of 2,240
bytes and a `state` of 2,232 bytes.

zortax's benchmark (blog.zortax.de/posts/benchmarking-gui-frameworks)
measured the same thing across nine frameworks, from input to GPU fence:

- Immediate mode costs time in proportion to the whole tree on every
  update. egui adds 0.72 ms per 1,000 elements, whatever changed. At 33k
  elements, a hover costs as much as sorting the table.
- Retained frameworks with fine-grained signals (zgui, Freya, Solid in
  Tauri) stay almost flat. Hover costs 1.7 ms at 33k elements in zgui, a
  slope of 0.03 ms per 1,000.
- Signals alone are not enough. Floem and Vizia track dependencies
  precisely but walk the whole tree in other passes, and lose to egui.
  Floem uses 376 KB per row.
- Retained frameworks pay when a tree is created or torn down. zgui takes
  24 ms to switch to a page of 3.5k elements, and 239 ms to restore 33k
  elements. Elements, styles, layout nodes and subscriptions are made for
  every row.

So the goal of 1.0 is that **the cost of a frame follows what changed, not
how big the window is**, while creating a tree stays cheap.

## What changes, and what does not

The rewrite is of the toolkit's engine and its widgets (`ui` and its
subpackages). These layers stay as they are, with their tests:

- `internal/scene` and its damage diff (`scene.Differ`).
- The renderers: `internal/gpu` (Metal, D3D11, GL/WebGL) and
  `internal/raster`, with partial redraws on all of them.
- `internal/text` (Core Text, DirectWrite, Pango, canvas), its shaping, and
  the glyph and mask atlases.
- `internal/surface`, `internal/platform`, and every backend's surface,
  input, IME and accessibility bridge.
- `mygo` itself: the app, windows, menus, IPC, and the web view side.
  Web pages gain nothing from a retained toolkit.

Most of the `ui` code that is not the engine is behavior worth keeping
(text editing, IME, selection, scroll physics, accessibility roles, menus,
the editor's buffer, rich text's document model). It moves to the new
engine; it is not thrown away.

## What the other frameworks teach

**zgui** (Rust, about 625k lines): signals from Leptos's `reactive_graph`
over a browser-like pipeline (document, Stylo CSS, incremental layout,
retained paint, persistent GPU target). Components run once. Every
property is its own binding, and a binding compares the new value with the
old one before it writes. "Cost is proportional to change… no per-frame
full traversal anywhere", checked in CI by counts with zero tolerance.

- Each node has one dirty word: its own bits in the low half, the union of
  its subtree's bits in the high half. Marking costs one operation per
  ancestor, a clean subtree is skipped by reading one word, and each stage
  clears only its own bits. The bits are restyle, relayout, reshape,
  rebreak, reposition, repaint, children, a11y, rehit, scroll, restack and
  animating.
- Text shaping is cached separately from line breaking, which is about 28
  times cheaper. A resize reshapes nothing.
- Paint is replayed per fragment: an unchanged fragment copies its range of
  last frame's ops, translated if it only moved.
- Damage is at most 6 rectangles drawn into a persistent target. Scrolling
  shifts the existing pixels and draws only the band that comes into view.
- The hit test is an R-tree that layout keeps up to date, moved rather than
  rebuilt on scroll.
- Removal is put off to the end of the frame, so every pass can still read
  a node removed mid-frame.

**rune** (Rust, by Anomaly, the reference app is OpenCode Desktop): a
retained tree that is *not* driven by signals. The view runs again and is
diffed by key path, as in Elm. Its own research says that cost dominates
real apps: "rebuilding too much, not Taffy or Parley". So they added
`memo`, then `Tracked<T>` regions (per-subtree tracking of reads), and
remounts of only the rows entering a virtual window. They rejected
run-once signals for two reasons. Hot reload re-creates the signals
captured in closures. And reads outside a tracking scope are silently
stale; their debug builds re-run every reused region to catch these.
Worth copying:

- Animation lives below the view. The view states targets, and springs
  move between them without running the view.
- `Live` values are bound to one property and applied at paint, with no
  commit or layout.
- A removed keyed node stays mounted while it animates out.
- Accessibility is built only while a client listens, and sent per node by
  fingerprint.

**Iced**: its widgets handle hover and scroll inside themselves, without a
message, so `view` does not run for them. That kept Iced flat on hover
despite being an Elm-style rebuild.

## The proposal

### State: signals

State that the interface shows lives in signals:

```go
count := ui.NewSignal(0)    // in an app's model: lasts as long as you keep it
count.Get()                 // reads it, and subscribes the scope that is running
count.Set(5)                // from any goroutine; off the main thread it is posted
count.Update(func(n int) int { return n + 1 })
count.Peek()                // reads it without subscribing

total := ui.Computed(func() int { return price.Get() * qty.Get() }) // cached, lazy
ui.Effect(c, func() { save(doc.Get()) })                          // runs after changes, owned by a scope
```

- Writes in one handler are batched, and run once before the next frame.
- A write that does not change the value (`==` for comparable types, or
  an `Equal` the type gives) wakes nothing.
- `ui.State(c, init)` is local state kept in the running scope, as React's
  `useState` or Compose's `remember`. It is matched by its order in the
  scope, which a `Key` narrows.

### Views: scopes that run again

This is the one decision that matters most. There are three models:

1. **Run once, fine-grained** (Solid, Leptos, zgui). A component runs once,
   and every dynamic property is a closure: `ui.Text(c, func() string {
   return fmt.Sprint(count.Get()) })`. It is the fastest, but Go has no
   short lambdas, and its `if`/`for` cannot be used for what changes. That
   needs `Show` and `For` components. Hot reload has to re-create
   components, which loses state that closures captured.
2. **The view runs again and is diffed** (Elm, rune, Iced). It reads
   plainly, but rune shows it is slow at scale unless memos and regions
   are added by hand.
3. **Restart scopes** (Jetpack Compose's model, and Vue's per component).
   Every `Children` closure, and every component, is a scope that runs
   again on its own when a signal it read changes. Its output is matched to
   the retained nodes it made before.

**The proposal is 3.** It keeps today's builder API and plain Go control
flow, it re-runs the smallest closure that read the changed signal, and
it is what Compose does at the scale of Android apps. A label changing in
row 2,000 of 3,000 runs one closure that makes two nodes, and compares
them with what they were. Nothing else runs.

```go
func counter(c *ui.Context) {
	n := ui.State(c, 0)
	ui.Column(c).Fill().Center().Gap(16).Children(func() {
		ui.Textf(c, "%d", n.Get()).FontSize(56).Bold() // only this closure runs again
		ui.Row(c).Gap(8).Children(func() {
			ui.Button(c, "−").Label("Decrement").OnClick(func() { n.Update(dec) })
			ui.Button(c, "Reset").Disabled(n.Get() == 0).OnClick(func() { n.Set(0) })
			ui.PrimaryButton(c, "+").Label("Increment").OnClick(func() { n.Update(inc) })
		})
	})
}
```

How a scope runs again:

- **It reads its closure from its last run.** When a child scope runs
  alone, its parent did not run, so the values its closure captured are
  still the current ones. That is why this is sound where skipping clean
  subtrees of a fresh build was not (see "Frame cost of native UI").
- **A parent that runs again runs its children's scopes again.** Go cannot
  compare closures. A component with comparable props
  (`ui.Component(c, props, fn)`) is skipped when its props are `==`. This
  is Compose's skipping, and the boundary apps draw for big rows.
- **Children are matched by key, then by position and kind.** Keyed lists
  use the plan zgui uses (keep, move, create, from the end, so a suffix
  already in place never moves). A removed keyed node can stay mounted
  while it animates out, as in rune.
- **Constructors compare and write.** `FontSize(56)` on a node that had 56
  writes nothing and marks nothing. A changed text marks only reshaping
  that node.
- **Order:** dirty scopes run from the top down once per frame, so a scope
  whose parent ran this frame is not run twice.

Events become handlers (`OnClick`, `OnChange`, `OnSubmit`) that run between
frames, instead of `Clicked()` answered during a build. Binding a
`*string` stays possible through a signal (`ui.TextInput(c, draft)` with a
`*Signal[string]`).

**Hot reload** works better than today. A patched function's scopes run
again, and `ui.State` keeps its values by order, as React Fast Refresh
does. Signals in the app's model are untouched. This answers rune's
objection to signals.

**Stale reads.** A plain Go field read in a scope is not tracked, so it
will not update. Two checks catch it: `mygo vet` can flag fields of a model
that holds signals read in a scope, and development builds and `Tester`
can run every scope again after a frame and report any node that differs
from the retained one, naming its scope. Today's whole rebuild becomes the
oracle.

### Widgets keep their own state

Hover, press, focus, caret, selection, scroll positions, open menus and
animations live on retained nodes and change them directly. They never run
the app's scopes. `hovered` styles become a state the node resolves as it
paints, as zgui's pseudo-classes do. A scope that asks
`ui.Hovered(handle)` subscribes to it, like any signal.

### The engine: cost proportional to change

- **Node store.** Nodes live in a chunked arena whose addresses never move,
  reached by 8-byte generational handles. The hot record is at most 128
  bytes: links, box, flags, dirty word and the kind. Everything optional
  goes in side tables per slot (text, style details, handlers,
  accessibility, effects). Today a node and its state take 4.4 KB.
  Removed nodes are recycled after the frame.
- **Dirty bits** as zgui's: the node's own bits and its subtree's union in
  one word. Stages skip clean subtrees and clear only their own bits.
- **Layout.** Today's semantics (flex, grid, absolute, `layout.md`) on a
  retained cache per node. Invalidation climbs to the root and stops at an
  ancestor whose answers did not change. When nothing is dirty and the
  size is the same, layout does not run. Text keeps its shaping and only
  breaks lines again when its width changes.
- **Paint.** Every node keeps its range of ops in the scene and replays it
  when it is clean, translated if it only moved. The existing
  `scene.Differ` and partial redraws of every renderer draw only what
  changed. Scrolling shifts pixels where the content allows it.
- **Hit testing** from retained boxes, kept up to date as layout changes
  them, instead of being rebuilt every frame.
- **Accessibility** built only while a client listens, and sent per node
  that changed (`AccessTree` gains updates).
- **Animation below the view.** Motion and transitions animate retained
  properties between targets. A running animation paints, and may lay out,
  but never runs a scope.
- **Virtual lists** create only the rows in view, and on scroll make only
  the rows that enter it, keeping the rest.
- **Threading as today.** Everything above runs on the main thread. No
  render thread.

### Budgets, checked by counts

Tests never time anything ("Waiting in tests"), so the budgets are counts,
as zgui's CI gates are: scopes run, nodes made, nodes relaid out, glyph
runs shaped, ops emitted and hit entries rebuilt per step. On the
frame-cost fixture:

| Step | Today | Budget |
|---|---|---|
| One label of 3,000 rows changes | every element built | 1 scope, 0 reshapes beyond the label, relayout of one row's ancestors |
| Hover across rows | 0 builds | 0 scopes, repaint of 2 rows |
| A key typed in the input | 2 builds | 1 scope |
| Idle | 0 frames | 0 frames |
| Mounting 3,000 rows | — | measured, with a budget per element |

The benchmarks (`scripts/bench.ts`, `/benchmarks`) keep wall-clock numbers,
and gain zortax's dashboard scene so MyGo can be compared with the
frameworks it measured.

## How we get there

The rewrite happens beside today's `ui` on `main`, not on a long-lived
branch: `main` takes dozens of commits a day, and a branch would rot.

0. **Spike** (`ui/next`, a working name). The signal core (signals,
   computed values, effects, scopes, batching, ownership and cleanup),
   with tests and benchmarks of its own costs. Then the counter, a to-do
   list and the frame-cost fixture written against it, to settle the API in
   Go before the engine is built.
1. **The engine.** The node store, scopes, keyed matching, layout cache,
   paint replay, hit testing, input routing, focus and accessibility,
   drawing to today's surfaces and renderers, with `Tester`.
2. **Widgets, in tiers.** First text, button, input, layout and scroll.
   Then lists, tables and virtualization; then overlays, menus and
   tooltips; then `editor`, `richtext`, `markdown`, `chart` and `mobile`.
   Each widget is ported with its tests.
3. **Examples, plugins and benchmarks** move over. `counter-native` must
   not grow because of the new engine.
4. **1.0.** `ui/next` becomes `ui`, the old engine is deleted, and `mygo
   migrate-ui` (`internal/uimigrate`) rewrites what it can: `Clicked()` to
   `OnClick`, bound pointers to signals.

## Open questions for the maintainer

1. **The model**: restart scopes (proposed), or run once fine-grained,
   which is faster still but needs closures for every dynamic property in
   Go.
2. **Migration**: beside today's `ui` on `main` (proposed), or a branch.
3. **Styling**: keep the fluent Go builders and themes (proposed), or
   stylesheets with selectors as zgui does, which cost binary size and a
   cascade engine.
4. **The web view side** stays as it is in 1.0 (proposed).
