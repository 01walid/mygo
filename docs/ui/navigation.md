# Pages and navigation

A `ui.Router` keeps the history of the pages of a window, or of a part of
one, as a browser does for a tab. A page is a path such as `/notes/42`,
and `Router.View` matches it against patterns whose `{name}` captures one
segment and `{name...}` captures the rest.

Make the router once in your app's state and mount it in your view. The
function passed to `Router.View` runs **once** for each page when it first
shows, creating its retained elements:

```go
type notesApp struct {
	router *ui.Router
}

func main() {
	app := &notesApp{router: ui.NewRouter("/notes")}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Notes", Content: ui.View(app.view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (app *notesApp) view() {
	ui.Row().Style(ui.Style{Width: s.Fill, Height: s.Fill, Align: s.Stretch}).Children(func() {
		app.sidebar()
		app.router.View(func(r *ui.Route) {
			switch {
			case r.Match("/notes"):
				r.Title("Notes")
				app.notes()
			case r.Match("/notes/{id}"):
				r.Title("Note")
				app.note(r.Param("id"))
			case r.Match("/files/{path...}"):
				app.files(r.Param("path"))
			default:
				ui.Text("Not found")
			}
		})
	})
}
```

`r.Title` takes a string, signal, memo or function giving one. `r.Page()`
returns the page's column element if you want to style it.

## Going to pages

- `Push(target)` navigates to a new page after the current entry
  (discarding forward history). Relative paths resolve like web links
  (`Push("?tab=info")`, `Push("edit")`, `Push("../")`).
- `Replace(target)` replaces the current history entry without adding a
  new one.
- `Back()`, `Forward()` and `Go(n)` move through the history.
- A [`ui.Link`](link.md) whose target is a path navigates within its
  enclosing router: `ui.Link("Open note", "/notes/42")`.

The router's read methods — `Path()`, `Location()`, `Query(name)`,
`Title()`, `CanGoBack()` and `CanGoForward()` — track as signals when
read inside bindings or effects. Sync a [`ui.Sidebar`](sidebar.md) with
the router using a signal and two effects:

```go
func (app *notesApp) sidebar() {
	page := ui.NewSignal(ui.Untrack(app.router.Path))
	ui.Effect(func() { page.Set(app.router.Path()) })
	ui.Effect(func() {
		if p := page.Get(); p != "" && p != ui.Untrack(app.router.Path) {
			app.router.Push(p)
		}
	})
	ui.Sidebar(page, func() {
		ui.SidebarItem("/notes", nil, "Notes")
		ui.SidebarItem("/files", nil, "Files")
	}).Style(ui.Style{Width: 220})
}
```

Change a router on the main thread; from another goroutine (such as a deep
link), call `c.Post` or `win.Update`.

## Back and forward

Users move back and forward with:

- `Cmd+[` and `Cmd+]` on macOS, `Alt+Left` and `Alt+Right` on Linux and
  Windows.
- Mouse back and forward buttons and keyboard navigation keys
  (`ui.KeyBack`, `ui.KeyForward`).
- `ui.BackButton(app.router)` and `ui.ForwardButton(app.router)`, which
  disable themselves automatically when `CanGoBack` or `CanGoForward` is
  false.

## Layouts

Anything built outside `Router.View` (such as a sidebar or toolbar) stays
mounted as pages change. For a layout shared by a subtree of routes — such
as a settings page with a section list beside the active section — match
with a trailing `{name...}` wildcard and call `r.View`:

```go
case r.Match("/settings/{section...}"):
	ui.Row().Style(ui.Style{Grow: 1, Align: s.Stretch}).Children(func() {
		app.sectionList() // pushes "/settings/general", "/settings/fonts"
		r.View(func(r *ui.Route) {
			switch {
			case r.Match("/general"):
				r.Title("General")
				app.general()
			case r.Match("/fonts"):
				r.Title("Fonts")
				app.fonts()
			}
		})
	})
```

The layout stays mounted while inner pages swap, and inner pages can read
outer wildcards with `r.Param`. A second `ui.Router` inside a page keeps
an independent history of its own.

## Pages keep their state

A router keeps up to 10 pages on either side of the current entry mounted
(hidden), so going back restores scroll positions, local signals, typed
text and focus without rebuilding the page.

Navigating to the same path with a different query string keeps the same
mounted page in a new history entry. Read query parameters reactively with
`r.Query("tab")` inside bindings or effects so the page updates in place.

## Focus

Navigating to a page moves keyboard focus into it — restoring the element
that had focus there before, or focusing the page itself. When focus is
outside the router (for example, in a sidebar choosing pages), focus
stays where it is.

## Not yet in 1.0

Page transitions (`TransitionSlide`, `TransitionFade`, `TransitionMatch`,
`router.Animation`), phone `SystemStack` / `HideTabs`, syncing the first
router with browser history (`#/...` fragments), announcing page titles to
screen readers, and right-click history menus on `BackButton` and
`ForwardButton` are not yet in 1.0.
