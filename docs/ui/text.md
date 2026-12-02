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

## Selection

`Selectable` lets the user select text within a `ui.Text`, `ui.Textf` or
`ui.RichText` element by dragging, double-clicking a word or
triple-clicking a paragraph, and copy it with Cmd+C (Ctrl+C on Linux and
Windows); Cmd+A selects all of it:

```go
ui.Text(apiKey).Style(ui.Style{Font: "monospace"}).Selectable()
```

The selection highlight uses the theme's `Selection` color and clears
when another element takes the focus.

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
`Style.Hover`).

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

For custom drawing inside `Element.Draw`:

- `ui.ShapeText(text, style, width)` (or `c.ShapeText` / `p.ShapeText`)
  shapes a wrapped paragraph for `Painter.Text`, `Painter.TextColored`
  and `Painter.Decorate`.
- `ui.Shape(text, ui.Font{...})` shapes a single line into `[]ui.Glyph`
  for `Painter.Glyphs` (with `ui.Font` supporting `Family`, `Size`,
  `Weight`, `Italic`, `Features` for OpenType tags such as `"liga=0"`,
  `Lang`, `Thicken`, `Antialiased`, and `Metrics()`).

## Not yet in 1.0

- `FixedLineHeight`, `WavyUnderline`, `DottedUnderline`,
  `DecorationColor`, `DecorationThickness`, `UnderlineOffset`,
  `TextBackground`, `TextStroke`, `TextShadow`, `TabSize`, `Balance`,
  `Pretty`, `Ellipsis`, `Truncated`, `CaretColor`, `SelectionColor`, and
  OpenType `FontFeatures` on `ui.Style` (OpenType features are available
  on `ui.Font` with `ui.Shape`).
- Container-level `Selectable` sharing one selection across multiple
  paragraphs (`CopyData`, `SelectedTexts`, `Selecting`, `Unselectable`).
- Inline child elements inside `Text`/`RichText`, inline objects
  (`ObjectWidth`/`DrawObjects`), `BaselineShift`, and span `Radius` /
  `PaddingX` / `PaddingY`.
- `ui.FontFamilies()`.
