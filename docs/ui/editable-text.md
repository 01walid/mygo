# Editable text

<!-- preview editable-text 120 -->

`ui.EditableText` shows a `*ui.Signal[string]` as a text that the user
edits in place, as a file's name in Finder: a double click on it, or Enter
while it has the focus, shows a text input of the same size in its place,
with the text before its extension selected. Enter keeps what was typed, as
moving the focus away does, and Escape goes back; the signal changes only
as editing ends.

```go
title := ui.NewSignal("Quarterly report.pdf")

ui.EditableText(title)
ui.Watch(title.Get, func(name, prev string) {
	if prev != "" {
		app.rename(name)
	}
})
```

It takes the focus, from Tab and a click, for Enter to edit it, and gives
it back to the text after Enter and Escape.

Renaming the rows of a [list](list.md) or a [table](table.md) in place,
with Return or F2 on the row chosen, is not yet in 1.0.

## Accessibility

Assistive technology reads the text, and the text field while it is
edited.
