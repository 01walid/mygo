package ui

// linkStyle is the look of a Link.
var linkStyle = Style{TextColor: Palette.Accent, Cursor: CursorPointer, Hover: &Style{Underline: true}}

// Link returns a text that opens url in the browser when clicked, or
// activated from the keyboard (Enter or Space while it has the focus). In
// the theme's accent, it is underlined while the pointer is on it. With
// an empty url, it does what its OnClick says:
//
//	ui.Link(c, "Learn more", "https://example.com")
//	ui.Link(c, "Undo", "").OnClick(undo)
//
// A link within a sentence is a run of a RichText (Span.Link).
func Link[V StringValue](c *Context, label V, url string) Element {
	el := Text(c, label).baseStyle(linkStyle).Focusable().Role(RoleLink)
	if url != "" {
		e := c.e
		el.OnClick(func() { e.openURL(url) })
	}
	return el
}

// urlOpener is a host that opens URLs: a window's, or a Tester's.
type urlOpener interface{ openURL(url string) }

// openURL opens url in the browser.
func (e *engine) openURL(url string) {
	if o, ok := e.host.(urlOpener); ok && url != "" {
		o.openURL(url)
	}
}

func (h *windowHost) openURL(url string) {
	if h.conn.OpenURL != nil {
		h.conn.OpenURL(url, nil)
	}
}
