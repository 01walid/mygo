# Data, watching, and error boundaries

Views read signals on the main thread, where work must stay fast so the
window stays responsive. When data comes from a network request, a database
or a file, a **resource** runs the work on a goroutine, cancels it when the
inputs change or the component goes, and delivers the result back to the
main thread as signals.

This page also covers **writable memos** (derived state the user can edit),
**`ui.Watch`** (running untracked side effects when a derived value
changes), and **`ui.ErrorBoundary`** (isolating panics in part of a view).

## Resources

`ui.NewResource` takes two functions:

- `source` runs **tracked on the main thread** to read the inputs the fetch
  depends on.
- `fetch` runs **untracked on its own goroutine** with a `context.Context`
  and the key `source` returned.

When `source`'s value changes (`==`), or when the component is removed,
MyGo cancels the previous fetch's context and ignores any stale result it
might post.

```go
func userProfile(userID *ui.Signal[string]) {
	user := ui.NewResource(userID.Get, func(ctx context.Context, id string) (User, error) {
		return fetchUser(ctx, id)
	})

	ui.Column().Style(ui.Style{Gap: 8}).Children(func() {
		ui.Show(user.Loading, func() {
			ui.Text("Loading...").Style(ui.Style{TextColor: s.Palette.TextMuted})
		})
		ui.Show(func() bool { return user.Err() != nil }, func() {
			ui.Row().Style(ui.Style{Gap: 8, Align: s.Center}).Children(func() {
				ui.Text(func() string {
					if err := user.Err(); err != nil {
						return err.Error()
					}
					return ""
				}).Style(ui.Style{TextColor: s.Palette.Danger})
				ui.Button("Retry").OnClick(user.Refetch)
			})
		})
		ui.Show(user.Ready, func() {
			ui.Text(func() string { return user.Value().Name }).Style(ui.Style{FontWeight: s.Bold})
		})
	})
}
```

A `*ui.Resource[T]` exposes four tracked reads and two actions:

- `Value() T` — the latest loaded or mutated value. It keeps the previous
  value while a reload is in flight, so the UI does not flash empty when
  refreshing or switching items. Before the first load succeeds (or
  `Mutate` is called), it returns the zero value of `T`.
- `Loading() bool` — true while a fetch is in flight.
- `Ready() bool` — true once a fetch has succeeded or `Mutate` has been
  called, so a loaded zero value (`0`, `""`, empty slice) can be told apart
  from data that has not loaded yet.
- `Err() error` — the error from the last finished fetch, or `nil` while a
  fetch is in flight or after one succeeds. If `fetch` panics on its
  goroutine, `NewResource` recovers it and reports a `*ui.PanicError`
  through `Err`.
- `Refetch()` — cancels any in-flight fetch and starts a fresh one with the
  current source value.
- `Mutate(v T)` — sets `Value` locally without fetching (for optimistic
  updates), sets `Ready` to true, and clears `Err`.

### Non-comparable inputs and one-shot fetches

If the fetch's input is a slice, map or struct that `==` cannot compare,
use `ui.NewResourceFunc` with an equality function (or `nil` to refetch on
every change to what `source` reads):

```go
results := ui.NewResourceFunc(tags.Get, searchByTags, slices.Equal)
```

If a fetch takes no inputs and should run once on mount (and whenever
`Refetch` is called), pass `nil` as `source`:

```go
config := ui.NewResource[struct{}, Config](nil, func(ctx context.Context, _ struct{}) (Config, error) {
	return loadConfig(ctx)
})
```

### Testing resources

A `Resource` posts results back through `ui.Current().Post`, which
`Tester.Frame` drains deterministically. Drive a fake `fetch` with channels
so tests never sleep on wall-clock time:

```go
started := make(chan chan string, 1)
tt := ui.NewTester(func() {
	res := ui.NewResource[struct{}, string](nil, func(ctx context.Context, _ struct{}) (string, error) {
		reply := make(chan string, 1)
		started <- reply
		return <-reply, nil
	})
	ui.Show(res.Loading, func() { ui.Text("loading") })
	ui.Show(res.Ready, func() { ui.Text(res.Value) })
}, 200, 100)

reply := <-started
reply <- "Ada"
// Wait until the goroutine posts back, then render the frame.
for !tt.FrameRequested() {
	runtime.Gosched()
}
tt.Frame()
```

## Writable memos

A `ui.Memo` derives a value from signals and recomputes when what it read
changes. Calling `Set` on a memo gives it a local override until one of its
sources changes again, when it recomputes from them.

This fits state that is seeded from upstream data but can be edited by the
user — such as a draft title that resets when you switch documents, or a
selection that resets when a new list arrives:

```go
docTitle := ui.NewSignal("Untitled")
draft := ui.NewMemo(func() string { return docTitle.Get() })

// User edits the draft locally:
draft.Set("Quarterly Report")

// Switching documents resets draft back to the new document's title:
docTitle.Set("Roadmap")
```

## Watching values (`ui.Watch`)

`ui.Effect` runs one function tracked: every signal it reads subscribes the
effect. When an effect should react to *one* derived value and then do work
that reads other signals without subscribing to them, use `ui.Watch`:

```go
ui.Watch(selectedID.Get, func(id, prev string) {
	// Untracked: reading other signals here will not re-run the watch.
	status.Set("Selected " + id)
})
```

`ui.Watch` runs in two phases:

1. `compute` runs **tracked** to produce a value.
2. `apply(v, prev)` runs **untracked** on mount (with the zero value as
   `prev`) and whenever `compute`'s value changes (`==`).

Any `ui.OnCleanup`, memos or effects created inside `apply` belong to the
watch: they are disposed before `apply` runs again and when the enclosing
component is removed, and kept when `compute` returns an equal value. Both
`compute` and `apply` run with the window's `ui.Current()` active.

For types `==` cannot compare, use `ui.WatchFunc(compute, apply, equal)`;
pass `nil` for `equal` to run `apply` every time `compute` runs.

## Error boundaries

`ui.ErrorBoundary` isolates panics in a subtree of a view so a bug in one
panel or row does not take down the whole window:

```go
ui.ErrorBoundary(func(err error, reset func()) {
	ui.Column().Style(ui.Style{Gap: 8, Padding: s.Pad(12)}).Children(func() {
		ui.Text("Something went wrong: " + err.Error()).Style(ui.Style{TextColor: s.Palette.Danger})
		ui.Button("Try again").OnClick(reset)
	})
}, func() {
	detailPane(selected)
})
```

When building the body panics, or when any memo, effect, watch or binding
inside it panics later (no matter how deeply nested inside `Show`, `For` or
child components):

1. Everything the body made is removed and its memos and effects are
   disposed.
2. `fallback` runs in its place with `err` (a `*ui.PanicError` holding the
   recovered `Value` and `Stack`, unwrapping `Value` if it is an `error`)
   and a `reset` function.
3. Calling `reset()` removes the fallback and builds the body again.
4. Elements outside the boundary keep running untouched.

Error boundaries nest: the innermost boundary catches a panic, and a panic
inside a fallback itself propagates to the enclosing boundary. A panic that
no boundary catches propagates normally.

### What error boundaries do not catch

Like React and Solid, `ErrorBoundary` catches panics thrown by the reactive
graph (initial view build, memos, effects, watches and property bindings),
which MyGo runs on its own schedule. It does **not** catch panics in:

- event handlers (`OnClick`, `OnKey`, `OnPointer`, `OnSubmit`, …),
- `Draw` and `Measure` callbacks,
- callbacks passed to `Context.After` and `Context.Post`.

Those run when your code asked for them and can handle their own errors or
recover directly.
