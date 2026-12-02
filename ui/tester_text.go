package ui

import "github.com/egoist/mygo/internal/platform"

// ClickCount presses and releases the pointer at p as the clicks-th click
// in a row: 2 for a double click, 3 for a triple click.
func (t *Tester) ClickCount(p Point, clicks int) {
	e := t.e
	e.event(platform.SurfaceEvent{Kind: platform.PointerMove, X: float64(p.X), Y: float64(p.Y)})
	e.event(platform.SurfaceEvent{Kind: platform.PointerDown, X: float64(p.X), Y: float64(p.Y), Clicks: clicks})
	e.event(platform.SurfaceEvent{Kind: platform.PointerUp, X: float64(p.X), Y: float64(p.Y)})
	t.Frame()
}

// Compose shows s as what an input method composes in the element with
// the focus, its caret caret runes in; Type commits it.
func (t *Tester) Compose(s string, caret int) {
	t.e.event(platform.SurfaceEvent{Kind: platform.TextComposition, Text: s, Caret: caret})
	t.Frame()
}

// TextInputState returns what the window last told input methods of the
// text being edited.
func (t *Tester) TextInputState() platform.TextInputState { return t.h.input }

// Clipboard returns the text on the Tester's clipboard.
func (t *Tester) Clipboard() string { return t.h.clip.text }

// SetClipboard puts s on the Tester's clipboard.
func (t *Tester) SetClipboard(s string) { t.h.clip.text = s }

// OpenedURLs returns the URLs that links opened, in order.
func (t *Tester) OpenedURLs() []string { return t.h.opened }

// openURL notes a URL a link opened.
func (h *testHost) openURL(url string) { h.opened = append(h.opened, url) }

// SetLocale sets the language of the window's interface, as a BCP 47 tag
// (Context.Locale).
func (t *Tester) SetLocale(tag string) {
	t.h.lang = tag
	t.Frame()
}

func (h *testHost) locale() string { return h.lang }
