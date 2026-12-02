# Link

<!-- preview link 160 -->

`ui.Link` makes a text that opens a URL in the browser, or the app
registered for its scheme, when clicked, or on Enter or Space while it has
the keyboard focus. It shows in the theme's accent color, underlined while
the pointer is over it:

```go
ui.Link("Privacy policy", "https://example.com/privacy")
```

The label is a string, or a signal, a memo or a function giving one, which
the link follows.

## Paths in a router

In a page of a [router](navigation.md), a path without a scheme, as
`/notes/42` or `edit`, navigates that router relative to the current page:

```go
ui.Link("Next note", strconv.Itoa(id+1))
```

## Within a sentence

For a link inside a wrapping paragraph, use a `ui.Span` in `ui.RichText`:

```go
ui.RichText(ui.Spans{
	{Text: "Read "},
	{Text: "the guide", Link: "https://example.com/guide"},
	{Text: " to get started."},
})
```

A span can take `OnClick` instead of `Link` to run a function in the app.

## Other actions

A link that runs an action in the app rather than opening a URL takes an
empty URL and `OnClick` (or use a [button](button.md)):

```go
details := ui.NewSignal(false)
ui.Link(func() string {
	if details.Get() {
		return "Hide details"
	}
	return "Show details"
}, "").OnClick(func() { details.Set(!details.Peek()) })
```

## Accessibility

Assistive technology sees a link named by its text, which it follows as a
click does.
