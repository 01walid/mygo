# Text

`ui.Text` shows text that wraps at the width it gets. It takes a string,
or a signal, memo or `func() string`, which it then follows. `ui.Textf`
formats arguments with `fmt.Sprintf` and automatically follows any signal
or memo arguments:

```go
ui.Text("Settings").Style(ui.Style{FontSize: 20, FontWeight: s.Bold})
ui.Textf("%d files, %s", count, size).Style(ui.Style{TextColor: s.Palette.TextMuted})
```

To format values computed from signals without passing the signal
directly, pass a function to `ui.Text`:

```go
ui.Text(func() string {
	return fmt.Sprintf("%d unread", count.Get())
})
```

## Style

Text properties live on `ui.Style` and are inherited by every text inside
an element (except `MaxLines`, which applies to the text element itself):

- `Font`: family name or comma-separated fallback list (e.g.
  `"monospace"`, `"Inter, Noto Sans JP"`). Empty inherits, falling back
  to the theme's `Font` and then the system interface font.
- `FontSize`: size in DIPs.
- `FontWeight`: `s.Thin` (100), `s.Light` (300), `s.Regular` (400),
  `s.Medium` (500), `s.Semibold` (600), `s.Bold` (700), `s.Black` (900).
- `Italic`: italic face.
- `TextColor`: a `style.Color` (`s.Palette.Text`, `s.Palette.TextMuted`,
  `s.LightDark`, `s.Hex`, etc.).
- `LineHeight`: line height as a multiple of `FontSize` (0 keeps the
  font's default).
- `LetterSpacing`: extra spacing between characters in DIPs.
- `TextAlign`: `s.Start`, `s.Center` or `s.End`.
- `Underline` and `Strikethrough`: text decorations, also usable in state
  styles such as `Hover: &ui.Style{Underline: true}`.
- `MaxLines`: limits wrapping to that many lines, truncating with `…`.
- `NoWrap`: keeps text on a single line per paragraph, breaking only at
  newlines.
- `FixedLineHeight`: the height of a line in DIPs, whatever the font
  size, over `LineHeight`: rows of text that line up with a grid. A line
  is never shorter than its font's ascent and descent.
- `WavyUnderline` and `DottedUnderline`: an underline in a wave, as spell
  checkers mark a word, or in dots. `DecorationColor`,
  `DecorationThickness` and `UnderlineOffset` set the color, the
  thickness and the place below the baseline of its underlines and
  strikethroughs, as CSS's `text-decoration-color`,
  `text-decoration-thickness` and `text-underline-offset`.
- `TextBackground`: fills the lines of the text behind it, as a
  highlight.
- `TextStroke` (`ui.NewTextStroke(width, color)`) strokes the glyphs'
  outlines under them, a halo that keeps a label readable over a chart
  or a photo, and `TextShadow` (`ui.NewTextShadow(x, y, blur, color)`)
  casts a shadow of them. Apps that make none link none of their
  painting.
- `FontFeatures`: OpenType features by tag, or `tag=value`, comma
  separated: `"tnum"` gives digits of one width for numbers that change,
  `"liga=0"` turns ligatures off.
- `TabSize`: tab stops every that many spaces of the font from the
  start of each line, as CSS's `tab-size`. Without it, tabs stop where
  the system's text engine puts them, which differs between systems.
- `Balance` wraps lines of about the same length, as CSS's
  `text-wrap: balance`, a heading of two lines splitting near its middle;
  `Pretty` keeps the last line of each paragraph from holding a single
  word, as `text-wrap: pretty`; `Ellipsis` ends text `MaxLines` cuts in
  place of `…`. Like `MaxLines`, they apply to the element's own text.
- `SelectionColor`: the highlight of selected text in place of the
  theme's `Selection`, as text on a colored bubble needs one that shows
  on it; `CaretColor`: the color of a text input's caret.

```go
var heading = ui.Style{
	FontSize:   24,
	FontWeight: s.Bold,
	LineHeight: 1.25,
	MaxLines:   2,
}

ui.Text("Everything you need to ship a desktop app").Style(heading)
```

Text in Arabic, Hebrew and other right-to-left scripts shapes and orders
according to Unicode's bidirectional algorithm, using the direction of
each paragraph's first strongly directional character.

`Element.Truncated()` returns a reader of whether the element's text was
cut with an ellipsis in the window's last frame, by `MaxLines` or a line
too narrow for it; on an element without text of its own, as a button,
whether a text inside it is. It changes after the frame that cut the
text or let it fit, as a tooltip shows the whole name only when it is
cut:

```go
name := ui.Text(file.Name).Style(ui.Style{MaxLines: 1})
cut := name.Truncated()
```

## Selection

`Selectable` lets the user select text within a `ui.Text`, `ui.Textf` or
`ui.RichText` element by dragging, double-clicking a word or
triple-clicking a paragraph, or with Shift and the arrows, and copy it
with Cmd+C (Ctrl+C on Linux and Windows) or the Edit menu's Copy; Cmd+A
selects all of it. Dragging near the edges of the scroll container it is
in, or past them, scrolls it, faster nearer, the selection following the
text coming in. Its context menu has Copy and Select All:

```go
ui.Text(apiKey).Style(ui.Style{Font: "monospace"}).Selectable()
```

The selection highlight uses the theme's `Selection` color and clears
when another element takes the focus.

On a container, `Selectable` gives its texts one selection, from one to
the next in the order they were built, as a page of a document or a chat
transcript: a drag crosses paragraphs, Shift with the arrows moves on
into the next text (Up and Down keep their column; Home, End, Ctrl+Home
and Ctrl+End, or Cmd+Up and Cmd+Down on macOS, go to the ends), and Copy
joins the selected parts with newlines:

```go
ui.Column().Selectable().Children(func() {
	ui.Text("First paragraph.")
	ui.RichText(ui.Spans{{Text: "A "}, {Text: "styled", Style: ui.Style{FontWeight: s.Bold}}, {Text: " one."}})
	ui.Text("Posted 2 hours ago").Unselectable()
	ui.Button("Reply")
})
```

The texts of controls (buttons, text inputs, links) keep the control's
interaction, `Unselectable` keeps a text or a container out, and a
`Selectable` container inside has a selection of its own. A press on a
link of a `RichText` opens it; beside it, it selects. The selection
shows while the container has the focus and the window has the
keyboard, and it goes as a text it holds is removed, hidden, disabled or
changed (text added at its end, as a reply being written, keeps it).

`CopyData` replaces what Copy puts on the clipboard: its function gets
the parts, each a `ui.SelectedText` (the paragraph's `Element`, its
`Text`, and the `Start` and `End` runes selected), and returns
`transfer.Data`, as a document copies paragraphs with blank lines
between them, and as HTML too. `SelectedTexts` returns the parts, and
`Selecting` whether the pointer is still selecting; both track the
selection in a binding or an effect, as an app shows actions beside the
selection once the button goes up:

```go
var doc ui.Element
doc = ui.Column().Selectable().CopyData(copyParagraphs).Children(paragraphs)
ui.Show(func() bool { return len(doc.SelectedTexts()) > 0 && !doc.Selecting() }, func() {
	ui.Button("Quote").OnClick(quote)
})
```

A part's `Element.ID()` tells which text it is in, as the key of what the
app noted of its texts. A context menu given to the container before
`Selectable` stays its menu (`m.EditItems()` adds Copy and Select All to
it), and keys the selection does not take go to the function `OnKey`
gave it before, as a document's Copy as Markdown:

```go
doc.OnKey(copyMarkdownKey).ContextMenu(func(m *ui.Menu) {
	m.EditItems()
	m.Item("Copy as Markdown").OnClick(copyMarkdown)
}).Selectable()
```

## Rich text

`ui.RichText` mixes styles and links within one paragraph. It takes
`ui.Spans` (`[]ui.Span`), or a signal, memo or `func() []ui.Span` to
follow changes. Each `ui.Span` sets `Text`, an optional `Style` merged
over the element's text style (`Font`, `FontSize`, `FontWeight`,
`Italic`, `TextColor`, `LetterSpacing`, `Underline`, `Strikethrough`, and
`Background` for a highlight), and optional `Link` (a URL opened in the
browser) or `OnClick` handlers:

```go
ui.RichText(ui.Spans{
	{Text: "Read "},
	{Text: "the guide", Link: "https://example.com/guide"},
	{Text: " or "},
	{Text: "show an example", OnClick: func() { showExample.Set(true) }},
	{Text: ", then run "},
	{Text: "go test", Style: ui.Style{Font: "monospace", Background: s.Palette.Surface}},
	{Text: "."},
})
```

Spans with `Link` or `OnClick` default to `s.Palette.Accent` and
underline on hover unless their `Style` overrides them (including
`Style.Hover`). Tab and Shift+Tab stop at each link in turn, as at a
`ui.Link`, with the focus ring around its words on each line they take,
and Enter or Space opens it; assistive technology reads each link as a
link inside the text, and can focus or press it.

`LinkMenu` gives each link a [context menu](context-menu.md) of its own,
built with the index of its span, on a right-click on it or the menu key
while it has the focus. A link whose menu the build leaves empty, and the
text beside the links, keep the menu around the text, as its `Selectable`
container's:

```go
ui.RichText(spans).LinkMenu(func(m *ui.Menu, k int) {
	path := spans[k].Link
	m.Item("Copy Path").OnClick(func() { ui.Current().WriteClipboard(path) })
	m.Item("Reveal in Finder").OnClick(func() { reveal(path) })
})
```

A span also takes what only a run of text has:

- `WavyUnderline` and `DottedUnderline` underline it in a wave, as spell
  checkers mark a word, or in dots; `DecorationColor`,
  `DecorationThickness` and `UnderlineOffset` set the color, thickness
  and place of its underline and strikethrough, as CSS's
  `text-decoration-color`, `text-decoration-thickness` and
  `text-underline-offset`.
- `PaddingX` and `PaddingY` pad its `Style.Background`, which then hugs
  its glyphs, as a key cap or a mention chip: `PaddingX` takes room in
  the line, `PaddingY` only paints. `Style.Radius` rounds the
  background. `PaddingStart` takes room at the start of each line's piece
  of the span, for an icon the app draws there.
- `BaselineShift` raises it above the baseline, or lowers it, for
  superscripts and subscripts with a smaller `FontSize`.
- `Shadow` (`ui.NewTextShadow(x, y, blur, color)`) casts a shadow of its
  glyphs, and `Stroke` (`ui.NewTextStroke(width, color)`) strokes their
  outlines under them, a halo that keeps a label readable over a chart
  or a photo. Apps that make none link none of their painting.
- `ObjectWidth`, `ObjectHeight` and `ObjectDescent` make its object
  replacement characters (U+FFFC) inline objects: boxes standing on the
  baseline, reaching below it by the descent, which lines break around.
  `DrawObjects` draws them after the glyphs, getting each one's rune and
  box in the window, and `TextObjects` returns where they are in the
  element.

```go
ui.RichText(ui.Spans{
	{Text: "recieve", WavyUnderline: true, DecorationColor: s.Palette.Danger},
	{Text: " · press "},
	{Text: "⌘S", Style: ui.Style{Background: s.Palette.Surface, Radius: 4}, PaddingX: 6, PaddingY: 2},
	{Text: " · E = mc"},
	{Text: "2", Style: ui.Style{FontSize: 9}, BaselineShift: 6},
	{Text: " · "},
	{Text: "Sale", Shadow: ui.NewTextShadow(0, 2, 3, s.Palette.Accent)},
	{Text: " · the area is "},
	{Text: "\uFFFC", ObjectWidth: f.W, ObjectHeight: f.Ascent, ObjectDescent: f.Descent},
}).DrawObjects(func(p *ui.Painter, at int, r ui.Rect) { f.Draw(p, r) })
```

## Elements in a sentence

`Inline` puts elements in the lines of a `Text` or a `RichText`: a
button, a key cap, a badge or a mention flows with the words and wraps
with them, as CSS's `inline-block`. Each element takes the place of an
object replacement character of the text (U+FFFC, written `"\uFFFC"`), in
the order they are made, the groups of `Show` and `For` giving theirs in
their place; those left follow the text's end:

```go
badge := ui.Style{Background: s.Palette.Surface, Padding: s.Pad(2, 6), Radius: 8, FontSize: 12}

ui.Text("Press \uFFFC to save. Drafts: ").Inline(func() {
	ui.Button("Save").OnClick(save)
	ui.Textf("%d", drafts).Style(badge) // after the text's end
})

ui.RichText(ui.Spans{
	{Text: "Assigned to "},
	{Text: "\uFFFC"},
	{Text: " by "},
	{Text: "\uFFFC"},
}).Inline(func() {
	ui.Link(assignee.Name, assignee.URL).Style(badge)
	ui.Link(author.Name, author.URL).Style(badge)
})
```

Each element is as wide as it measures within the text's width, and
stands on the line's baseline by its own first baseline (its text's, for
a button or a badge), or by its bottom when it has none; its margins go
around it, and it inherits the text's text properties as any element
inside another does. The elements take clicks, hovering and tooltips as
anywhere, and Tab reaches them after the text's links. One the text's
lines cut, as `MaxLines` does, is hidden until it fits, and `Truncated`
tells the cut. Assistive technology reads the text with each element's
name in its place, and finds the controls among them inside the text's
node. Selecting and copying the text copies the words each element shows
in its place.

In a `RichText`, a U+FFFC of a span with an `ObjectWidth` stays the
app's own object, which `DrawObjects` draws; the elements take the
others. Elements go inside a text only through `Inline`, which apps
without it link none of: `Children` on a text panics. Words that wrap
inside a link or a style of their own are spans, not elements.

## Fonts and shaping

Text is laid out and drawn by the system's text engine (Core Text on
macOS, DirectWrite on Windows, Pango on Linux) in the system interface
font, falling back to system fonts for other scripts and emoji.
`Font: "monospace"` selects the system's monospaced font, and
`ui.RegisterFont` registers embedded TrueType or OpenType fonts:

```go
//go:embed Inter.ttf
var inter []byte

func init() {
	if err := ui.RegisterFont(inter, "Inter"); err != nil {
		log.Fatal(err)
	}
}
```

Pass `""` as the family to keep the font's own family name, or a custom
name to group specific faces under `Style{Font: "Inter"}` or
`Theme.Font`.

`ui.FontFamilies()` lists the font families text can use, as a font
setting offers them: the app's registered ones first, then the
system's, each sorted without regard to case, with whether it is
`Monospaced` and whether it was `Registered`. The first call asks the
system, which takes a while with many fonts installed; later calls reuse
the list until `RegisterFont`. In browsers the list holds the registered
families alone.

For custom drawing inside `Element.Draw`:

- `ui.ShapeText(text, style, width)` (or `c.ShapeText` / `p.ShapeText`)
  shapes a wrapped paragraph for `Painter.Text`, `Painter.TextColored`
  and `Painter.Decorate`.
- `ui.Shape(text, ui.Font{...})` shapes a single line into `[]ui.Glyph`
  for `Painter.Glyphs` (with `ui.Font` supporting `Family`, `Size`,
  `Weight`, `Italic`, `Features` for OpenType tags such as `"liga=0"`,
  `Lang`, `Thicken`, `Antialiased`, and `Metrics()`).
