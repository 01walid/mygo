package ui

import (
	"runtime"
	"time"

	"github.com/egoist/mygo/style"
)

// Theme holds the colors and metrics of a window. Styles name its colors
// through style.Palette, so that they follow the theme the window shows;
// Resolve gives a color as the theme shows it.
type Theme struct {
	Dark bool
	// Background fills the window.
	Background style.Color
	// Surface is the face of buttons, inputs and other controls;
	// SurfaceHover and SurfacePressed while hovered or pressed.
	Surface        style.Color
	SurfaceHover   style.Color
	SurfacePressed style.Color
	// Border outlines controls.
	Border style.Color
	// Text and TextMuted color text.
	Text      style.Color
	TextMuted style.Color
	// Accent colors primary buttons, checked controls and focus rings;
	// AccentText is text on it.
	Accent        style.Color
	AccentHover   style.Color
	AccentPressed style.Color
	AccentText    style.Color
	// InactiveAccent is what the accent fades to in a window not drawn
	// active (Context.WindowActive), as AppKit's controls turn gray:
	// checked boxes, filled bars and primary buttons, their hover and
	// press, and selections. The zero color keeps the accent.
	InactiveAccent style.Color
	Danger         style.Color
	Warning        style.Color
	Success        style.Color
	// Selection highlights selected text. Focus is the ring around the
	// control with the keyboard focus, FocusRingWidth DIPs wide (2 by
	// default; 0 is 2) and FocusRingOffset DIPs outside its edge (1 in
	// LightTheme and DarkTheme): 0 puts the ring on the edge, and a
	// negative offset inside it. Element.FocusRingOffset and
	// Element.FocusRingColor change them for one element.
	Selection       style.Color
	Focus           style.Color
	FocusRingWidth  float32
	FocusRingOffset float32
	// Scrollbar colors the thumbs of scroll bars.
	Scrollbar style.Color
	// BorderStrong outlines check boxes and radio buttons, which stand
	// out more than the borders of fields. The zero color is Border a
	// quarter of the way to Text.
	BorderStrong style.Color
	// Radius rounds the corners of controls, FontSize sizes text, and Font
	// is its family ("" is the system's).
	Radius   float32
	FontSize float32
	Font     string
	// TooltipDelay is how long the pointer rests on an element before its
	// tooltip shows: 0 is 0.6 seconds, and a negative delay shows it at
	// once. Within two thirds of it after a tip went, the next one shows
	// at once.
	TooltipDelay time.Duration
}

// token returns the theme's color of a token.
func (t *Theme) token(i int) style.Color {
	switch i {
	case 1:
		return t.Background
	case 2:
		return t.Surface
	case 3:
		return t.SurfaceHover
	case 4:
		return t.SurfacePressed
	case 5:
		return t.Border
	case 6:
		return t.Text
	case 7:
		return t.TextMuted
	case 8:
		return t.Accent
	case 9:
		return t.AccentHover
	case 10:
		return t.AccentPressed
	case 11:
		return t.AccentText
	case 12:
		return t.Danger
	case 13:
		return t.Warning
	case 14:
		return t.Success
	case 15:
		return t.Selection
	case 16:
		return t.Focus
	case 17:
		return t.Scrollbar
	case 18:
		if t.BorderStrong.IsSet() {
			return t.Resolve(t.BorderStrong)
		}
		return t.Resolve(t.Border).Mix(t.Resolve(t.Text), 0.25)
	}
	return style.Color{}
}

// defaultFontSize is the size of the system's interface text.
func defaultFontSize() float32 {
	if runtime.GOOS == "darwin" {
		return 13
	}
	return 14
}

// LightTheme returns the theme of a light appearance.
func LightTheme() *Theme {
	return &Theme{
		Background:      style.Hex("#ffffff"),
		Surface:         style.Hex("#f4f4f5"),
		SurfaceHover:    style.Hex("#e9e9ec"),
		SurfacePressed:  style.Hex("#dddde1"),
		Border:          style.Hex("#d9d9de"),
		Text:            style.Hex("#18181b"),
		TextMuted:       style.Hex("#71717a"),
		Accent:          style.Hex("#2563eb"),
		AccentHover:     style.Hex("#1d4ed8"),
		AccentPressed:   style.Hex("#1e40af"),
		AccentText:      style.Hex("#ffffff"),
		InactiveAccent:  style.Hex("#a1a1aa"),
		Danger:          style.Hex("#dc2626"),
		Warning:         style.Hex("#d97706"),
		Success:         style.Hex("#16a34a"),
		Selection:       style.RGBA(37, 99, 235, 0.25),
		Focus:           style.RGBA(37, 99, 235, 0.55),
		FocusRingWidth:  2,
		FocusRingOffset: 1,
		Scrollbar:       style.RGBA(0, 0, 0, 0.32),
		Radius:          6,
		FontSize:        defaultFontSize(),
	}
}

// DarkTheme returns the theme of a dark appearance.
func DarkTheme() *Theme {
	return &Theme{
		Dark:            true,
		Background:      style.Hex("#18181b"),
		Surface:         style.Hex("#27272a"),
		SurfaceHover:    style.Hex("#323236"),
		SurfacePressed:  style.Hex("#3c3c41"),
		Border:          style.Hex("#3f3f46"),
		Text:            style.Hex("#f4f4f5"),
		TextMuted:       style.Hex("#a1a1aa"),
		Accent:          style.Hex("#3b82f6"),
		AccentHover:     style.Hex("#60a5fa"),
		AccentPressed:   style.Hex("#2563eb"),
		AccentText:      style.Hex("#ffffff"),
		InactiveAccent:  style.Hex("#71717a"),
		Danger:          style.Hex("#ef4444"),
		Warning:         style.Hex("#f59e0b"),
		Success:         style.Hex("#22c55e"),
		Selection:       style.RGBA(59, 130, 246, 0.4),
		Focus:           style.RGBA(96, 165, 250, 0.6),
		FocusRingWidth:  2,
		FocusRingOffset: 1,
		Scrollbar:       style.RGBA(255, 255, 255, 0.35),
		Radius:          6,
		FontSize:        defaultFontSize(),
	}
}

// WithAccent returns a copy of the theme in the accent a, as the default
// themes take the desktop's: AccentHover, AccentPressed, Selection and
// Focus are shades of a for the theme's appearance, lighter in the dark,
// and AccentText is white, or near black on an accent as light as
// yellow. An unset a keeps the theme's accent.
//
//	c.SetTheme(ui.DarkTheme().WithAccent(c.Preferences().Accent))
func (t *Theme) WithAccent(a style.Color) *Theme {
	u := *t
	if a.IsSet() {
		u.setAccent(t.Resolve(a))
	}
	return &u
}

// setAccent sets the accent a and its shades.
func (t *Theme) setAccent(a style.Color) {
	a.A = 255
	black, white := style.RGB(0, 0, 0), style.RGB(255, 255, 255)
	t.Accent = a
	if t.Dark {
		t.AccentHover, t.AccentPressed = a.Mix(white, 0.2), a.Mix(black, 0.15)
		t.Selection, t.Focus = a.Alpha(0.4), a.Mix(white, 0.2).Alpha(0.6)
	} else {
		t.AccentHover, t.AccentPressed = a.Mix(black, 0.12), a.Mix(black, 0.25)
		t.Selection, t.Focus = a.Alpha(0.25), a.Alpha(0.55)
	}
	// Text on the accent is near black where white would not stand out,
	// as on yellow.
	t.AccentText = white
	if l := (299*int(a.R) + 587*int(a.G) + 114*int(a.B)) / 1000; l > 165 {
		t.AccentText = style.RGB(24, 24, 27)
	}
}

// WithPreferences returns a copy of the theme following the desktop's
// settings p as the default themes do: in p's accent (WithAccent), with
// borders and secondary text stronger and the focus ring opaque under
// HighContrast, and FontSize TextScale times larger.
//
//	c.SetTheme(myTheme.WithPreferences(c.Preferences()))
func (t *Theme) WithPreferences(p Preferences) *Theme {
	u := t.WithAccent(p.Accent)
	if p.HighContrast {
		text := t.Resolve(t.Text)
		u.Border = t.Resolve(t.Border).Mix(text, 0.45)
		u.BorderStrong = t.Resolve(style.Palette.BorderStrong).Mix(text, 0.45)
		u.TextMuted = t.Resolve(t.TextMuted).Mix(text, 0.4)
		u.Focus.A = 255
		u.Scrollbar = t.Resolve(t.Scrollbar).Alpha(1.6)
	}
	if s := p.TextScale; s > 0 && s != 1 {
		u.FontSize *= s
	}
	return u
}
