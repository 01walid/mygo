# Text input

<!-- preview text-input 250 -->

`ui.TextInput` makes a single-line text field editing a
`*ui.Signal[string]`, and `ui.TextArea` a multi-line one. Typing writes to
the signal; read it in a binding, memo or `ui.Effect` to react to edits.

```go
name := ui.NewSignal("")
notes := ui.NewSignal("")

ui.TextInput(name).
	Placeholder("Name").
	OnSubmit(func() { greet(name.Peek()) }).
	Label("Name").
	Style(ui.Style{Width: 320})

ui.TextArea(notes).
	Placeholder("Notes, on as many lines as you like").
	Label("Notes").
	Style(ui.Style{Width: 320, MinHeight: 80, MaxHeight: 160})
```

## Options

Both `*ui.TextInputElement` and `*ui.TextAreaElement` embed `ui.Element`
and take:

- `Placeholder(s)` shows muted text while the field is empty, and names
  the field for assistive technology if no `Label` is set.
- `OnSubmit(fn)` runs `fn` on Enter in a `TextInput`, and on Cmd+Enter
  (Ctrl+Enter on Windows and Linux) in a `TextArea`.
- `ReadOnly(v)` keeps the text from being edited while true, hiding the
  caret while still allowing focus, selection, scrolling and copying. It
  takes a `bool`, or a signal, memo or function giving one.
- `Disabled(v)` grays the field out and prevents clicks and focus.
- `Style` overrides the field's look (padding, width, height, border,
  focused border color, font).

To focus a field from a handler, keep a reference with `Ref` and call
`Focus`:

```go
var search ui.Element
ui.TextInput(query).Placeholder("Search").Ref(&search)
ui.Shortcut(ui.Cmd, ui.KeyF, func() { search.Focus() })
```

## Sizing and scrolling

A `TextInput` stays on one line and scrolls horizontally to keep the caret
in view.

A `TextArea` wraps lines at its width and grows with its text from its
`MinHeight` (80 DIPs by default). Give it a `Height` or `MaxHeight` in
`Style` and it scrolls vertically with a scroll bar, keeping the caret in
view. Each keystroke shapes only the paragraph it changes.

## Editing

Text inputs follow platform editing conventions:

- Pointer selection: click to place the caret, drag or Shift+click to
  select, double-click for a word, triple-click for a paragraph, and drag
  afterward to extend by words or paragraphs.
- Keyboard navigation: arrows by grapheme cluster, Option+arrows on macOS
  (Ctrl+arrows elsewhere) by word, Home/End (and Cmd+Left/Right on macOS)
  to the ends of the line, and Cmd+Up/Down (Ctrl+Home/End elsewhere) to
  the ends of the text. Add Shift to select. In a `TextArea`, Up, Down,
  Page Up and Page Down move by wrapped lines and pages.
- Clipboard and history: Cmd+A, C, X, V, Z and Shift+Cmd+Z (plus Ctrl+Y on
  Windows and Linux) select all, copy, cut, paste, undo and redo. A
  `TextInput` replaces line breaks in pasted text with spaces.
- Input methods (IME): composition is displayed underlined at the caret.

The editor keeps its caret, selection and undo history itself. Setting the
signal from the app updates the displayed text, clears any composition and
redo history, and clamps the caret and selection to the new length.

## On-screen keyboards

On phones, `TextInput` accepts hints for the on-screen keyboard (desktops
ignore them):

- `Keyboard(k)`: `ui.KeyboardDefault`, `ui.KeyboardEmail`,
  `ui.KeyboardNumber`, `ui.KeyboardDecimal`, `ui.KeyboardPhone`,
  `ui.KeyboardURL`, `ui.KeyboardSearch`.
- `ReturnKey(k)`: `ui.ReturnDefault`, `ui.ReturnDone`, `ui.ReturnGo`,
  `ui.ReturnNext`, `ui.ReturnSearch`, `ui.ReturnSend`.
- `Capitalize(k)`: `ui.CapitalizeDefault`, `ui.CapitalizeNone`,
  `ui.CapitalizeWords`, `ui.CapitalizeSentences`,
  `ui.CapitalizeCharacters`.
- `Autocorrect(on)` turns corrections on or off.
- `Autofill(k)`: `ui.AutofillNone`, `ui.AutofillUsername`,
  `ui.AutofillPassword`, `ui.AutofillNewPassword`,
  `ui.AutofillOneTimeCode`, `ui.AutofillEmail`, `ui.AutofillName`,
  `ui.AutofillPhone`, `ui.AutofillAddress`, `ui.AutofillPostalCode`,
  `ui.AutofillCreditCard`.

`TextArea` accepts `Capitalize` and `Autocorrect`.

```go
ui.TextInput(email).
	Placeholder("Email").
	Keyboard(ui.KeyboardEmail).
	ReturnKey(ui.ReturnNext).
	Capitalize(ui.CapitalizeNone).
	Autocorrect(false).
	Autofill(ui.AutofillEmail)
```

`ui.TextInputBase(value)` and `ui.TextAreaBase(value)` edit as
`TextInput` and `TextArea` do in an element without a look, which you
style.

## Accessibility

Assistive technology sees a text field named by its `Label` (or its
`Placeholder`), with its current value, and can select, insert or replace
its text unless it is read-only.
