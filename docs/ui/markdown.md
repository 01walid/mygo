# Markdown

<!-- preview markdown 440 -->

Package `ui/markdown` shows Markdown in native UI: CommonMark, GitHub's
tables, task lists, strikethrough, autolinks, alerts, footnotes, and math. It
is built for the replies of language models streaming in token by token: each
block is keyed by where it starts in the source, so appending text updates
only the last block, half-written syntax shows as what it will become, and
new text reveals smoothly, fading in.

```go
import "github.com/egoist/mygo/ui/markdown"

// Kept in the app's state, shared by views of a kind.
var opts markdown.Options

// In the view:
markdown.View(readme, &opts)
```

`View` shows a finished document. `src` is a `string`, or a signal, memo, or
function returning one, which the view follows, parsing and updating only the
blocks that changed. `opts` may be `nil`.

## Streaming replies

`Stream` shows Markdown that is still being written until `done` becomes true.
Both `src` and `done` can be values, signals, memos, or functions:

```go
type Message struct {
	ID   int
	Text *ui.Signal[string]
	Done *ui.Signal[bool]
}

markdown.Stream(msg.Text, msg.Done, &opts)
```

Appending text parses only the outermost block still open before it, or only
the new lines when no block is open: a token costs the same at the end of a
long reply as at its start, and earlier blocks are neither recreated, shaped,
nor painted again.

While `done` is false, the end of the reply shows what its half-written syntax
will most likely become, without changing the text: `**bol` is bold, an
unclosed code span is code, `$$x_i` (and `$x_i` with `parser.ExtDollarMath`)
is math whose `_` and `*` stay TeX rather than emphasis,
`[the docs](https://ex` is a pending link (not clickable yet), and an open
code fence shows as code. Lines that could still turn into something else
(such as `-` or `==` under a paragraph, or a table header before its delimiter
row) wait for what follows. Once `done` is true, the view shows the document
exactly as `View` does, while finishing any text still revealing.

### Pace and fade

Tokens arrive in bursts. `Stream` reveals text at an even pace instead, a word
at a time, catching up within 250 ms, with each unit fading in over 300 ms.
`Options.Reveal` configures this:

```go
opts.Reveal = &markdown.Reveal{
	Unit:    markdown.ByLine,         // a line at a time, once complete
	CatchUp: 400 * time.Millisecond,  // text waits at most this long
	Fade:    500 * time.Millisecond,  // and fades in over this
}
```

`ByWord` (the default), `ByCharacter`, `BySentence`, `ByLine`, and
`ByParagraph` show one unit at a time, the last three only once complete: a
sentence ends at `.`, `!`, `?`, or `…` followed by a space or newline, an
ideographic full stop (`。`, `！`, `？`), or the end of a line. `AtOnce` shows
text immediately without pacing. A negative `Fade` turns fading off.

### Once a reply has shown

The last bytes of a reply arrive before its last words finish revealing and
fading in. `ViewElement.Revealed()` returns a `ui.Reader[bool]` that is true
once all received text is shown and done fading, so a chat can show a reply's
timestamp or actions after the fade finishes:

```go
md := markdown.Stream(msg.Text, msg.Done, &opts)
ui.Show(func() bool { return msg.Done.Get() && md.Revealed().Get() }, func() {
	ui.Text(msg.Time).Style(ui.Style{TextColor: s.Palette.TextMuted})
})
```

Text shown at once (`AtOnce`, `View`, or an edit) is revealed immediately;
without a fade, once its last unit shows. More text makes it false again. For
a `Stream`, also check `msg.Done.Get()` so actions wait until the stream ends.

## A chat

Show each message as a row of a [list](list.md) and scroll to the end as
tokens arrive when the user is already at the bottom. See
[`examples/markdown-chat`](../../examples/markdown-chat) for a complete
streaming chat example.

## Selecting and copying

A view's text is one selection across its blocks, as in a browser. Copy
puts the selected text on the clipboard, with blank lines between
paragraphs, a list's items on lines of their own and a table's cells
separated by tabs; as HTML, so that it pastes with its formatting into a
[rich text editor](rich-text-editor.md), mail or a word processor; and as
Markdown (`transfer.Markdown`). The context menu's Copy as Markdown, and
Shift+Cmd+C (Shift+Ctrl+C on Linux and Windows), copy the source of the
selection, completing the emphasis, code and links it cuts through, or the
whole document when nothing is selected. Text keeps its selection as a
reply streams in.

`ShareSelection` leaves the selection to a `Selectable` container around
the view, as one across a chat's messages. A view sharing the selection
within another, as one a `Code` hook makes of a block of Markdown, shares
that view's, whose Copy as Markdown copies its text as the Markdown of its
own source.

## Links, mentions, and images

By default, links to `http`, `https`, and `mailto` addresses open in the
system browser, and links of other schemes (such as `javascript:`) do nothing.
`OnLink` handles every link click instead:

```go
opts.OnLink = func(url string) { openLink(url) }
```

- `LinkColor` colors a link's text by its destination (including mentions,
  references, and code links) in place of `Theme.Link` when it returns true:

  ```go
  opts.LinkColor = func(dest string) (markdown.Color, bool) {
  	return s.Hex("#6b7280"), isCitation(dest)
  }
  ```

- `Resolve` turns mentions (`@octocat`) and references (`#123`) into links by
  returning `(dest, true)`.
- `CodeLink` turns inline code spans (such as `` `src/app.go:12` ``) into
  links by returning `(dest, true)`.
- `markdown.Slug(text)` returns GitHub's heading anchor slug for a heading's
  text.

Images show their description until `LoadImage` loads them on a background
goroutine; without `LoadImage`, views load nothing from the network or disk.
`markdown.FileImages(dir)` loads PNG, JPEG, GIF, and SVG files relative to
`dir`. A paragraph containing only images displays them at their natural size,
up to the width of the view:

```go
opts.LoadImage = markdown.FileImages(filepath.Dir(docPath))
```

## Task lists

Task list items (`- [ ]` and `- [x]`) show check boxes. Without `OnTask`, they
are display-only. With `OnTask`, clicking a box (or pressing Space or Enter
while it has focus) calls `OnTask(line, checked)` with the 1-based line number
in the source and the requested state. The box reflects the source, so update
the Markdown signal in `OnTask`:

```go
opts.OnTask = func(line int, checked bool) {
	lines := strings.SplitAfter(note.Peek(), "\n")
	mark := "[ ]"
	if checked {
		mark = "[x]"
	}
	l := lines[line-1]
	i := strings.Index(l, "[")
	lines[line-1] = l[:i] + mark + l[i+3:]
	note.Set(strings.Join(lines, ""))
}
```

## Code

Fenced code is highlighted with the tokenizers of package `ui/syntax`, one
line at a time from the previous line's state, laid out in 32-line chunks so
streaming code updates only its last chunk. Each block shows its language and
a Copy button (disabled while the fence is still open), and scrolls sideways
unless `Options.WrapCode` is true.

`CodeBlock` replaces `markdown.DefaultCodeBlock` for every code block, and
`Code` replaces blocks of specific languages (such as `"mermaid"`). Both run
once when the block appears; read `b.Code()` and `b.Open()` inside bindings or
`ui.Dynamic` to follow a streaming block:

```go
opts.Code = map[string]func(*markdown.CodeBlockView){
	"mermaid": func(b *markdown.CodeBlockView) {
		ui.Show(b.Open, func() {
			markdown.DefaultCodeBlock(b) // still streaming
		}, func() {
			ui.Image(renderDiagram(b.Code()))
		})
	},
}
opts.CodeBlock = func(b *markdown.CodeBlockView) {
	ui.Column().Style(ui.Style{Gap: 4}).Children(func() {
		ui.Text(b.Language).Style(ui.Style{FontWeight: s.Bold})
		b.Body()       // highlighted, selectable code
		b.CopyButton() // copy button
	})
}
```

## Math and HTML

Math between `$$…$$`, `\[…\]`, or `\(…\)` shows as its TeX in the code font
(`$…$` too with `parser.ExtDollarMath`, excluding currency). `Options.Math`
renders display math blocks instead, re-running in a `ui.Dynamic` as the TeX
changes.

Raw HTML blocks show as text by default so replies cannot hide content.
`Options.HTML` renders HTML blocks instead (such as `<details>` or `<think>`).
Within inline text, formatting tags (`<b>`, `<i>`, `<u>`, `<s>`, `<code>`,
`<kbd>`, `<mark>`, `<sub>`, `<sup>`, and `<br>`) apply automatically.

## Styling

A view inherits the window's theme and appearance (light and dark). `Theme`
overrides only the non-zero fields over `markdown.DefaultTheme(c.Theme())`:

```go
opts.Theme = &markdown.Theme{
	FontSize:     15,
	Link:         s.Hex("#7c3aed"),
	CodeFont:     "JetBrains Mono",
	BlockSpacing: 1,
	Headings: [6]markdown.HeadingStyle{
		{Size: 1.8, Weight: s.Bold, Rule: true},
		{Size: 1.4, Rule: true},
	},
}
```

A `Theme` configures fonts and line heights (`Font`, `FontSize`, `LineHeight`,
`CodeFont`, `CodeLineHeight`), colors (`Text`, `Muted`, `Link`, `Strong`,
`Code`, `CodeBackground`, `Rule`, `Mark`, `Checkbox`), weights
(`StrongWeight`, `LinkWeight`), code sizes (`CodeSize`, `InlineCodeSize`),
spacing (`BlockSpacing`, `ItemSpacing`, `ListIndent`), headings (`Headings`),
block quotes and GitHub alerts (`QuoteBar`, `QuoteText`, `QuoteBarWidth`,
`Alerts`), code blocks (`CodeBlockBackground`, `CodeBlockBorder`,
`CodeBlockRadius`, `CodeBlockPadding`, `CodeColors` /
`markdown.DefaultCodeColors()`), and tables (`TableBorder`, `TableHeader`,
`TableStripe`, `TableCellPadding`, `TableMaxColumn`). Lengths in ems scale
with `FontSize`.

## Not yet in MyGo 1.0

The following features from pre-1.0 are not yet in MyGo 1.0:

- `LinkMenu`, `LinkIcon`, `Anchor`, and `AnchorBlock` heading scrolling;
- `InlineMath` and custom `Block` render hooks;
- `EnableFrontmatter` collapsible UI (`parser.ExtFrontmatter` parses front
  matter and hides the block in the view);
- `CodeBlockView.SourceLine` and Reduce Motion for the reveal fade.

## Accessibility

Lists and items have `RoleList` and `RoleListItem`, tables have `RoleTable`,
`RoleRow`, `RoleColumnHeader`, and `RoleCell`, task boxes have `RoleCheckBox`
with checked state (focusable and interactive when `OnTask` is set), images
are named by their alt text (`RoleImage`), and code blocks are groups named by
their language with a Copy code button.

## The parser

The parser is a standalone package, `ui/markdown/parser`, with no `ui` or
third-party dependencies. `Parse` parses a string, `Append` appends text, and
`Edit` edits a range, re-parsing only what changed:

```go
d := parser.Parse(src)
d.Append(token)
for i := range d.Children(0) { // top-level blocks
	b := d.Block(i)
	if b.Kind == parser.CodeBlock {
		fmt.Println(b.Language(), d.Lines(i))
	}
}
html := d.HTML()
```

Blocks and inlines are flat slices in document order, each with byte bounds
(`Start`, `End`) and `Next`. `Inlines` parses a block's inlines lazily on
first read. `parser.New(ext)` selects extensions (including
`parser.ExtFrontmatter`, `parser.ExtDollarMath`, and `parser.ExtTagFilter`,
which escapes raw `<script>`, `<style>`, `<iframe>`, etc. in `HTML()`), and
`SetStreaming` enables streaming completion.

It passes all 652 examples of the CommonMark 0.31.2 specification and GitHub's
extensions in linear time, and relaxes `*` and `~~` emphasis rules next to CJK
characters and full-width punctuation so `**结论。**后文` renders bold.

<!-- repository-only:start -->

## Run the benchmarks and tests

```sh
CGO_ENABLED=0 GOMAXPROCS=1 go test ./ui/markdown/... -run '^$' -bench . -benchmem
go test ./ui/markdown/... -v
```

<!-- repository-only:end -->
