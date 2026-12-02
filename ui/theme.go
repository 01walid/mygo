package ui

import (
	"runtime"
	"time"
)

// Theme holds the colors and metrics of a window. Styles name its colors
// through Palette, so that they follow the theme the window shows.
type Theme struct {
	Dark bool
	// Background fills the window.
	Background Color
	// Surface is the face of buttons, inputs and other controls;
	// SurfaceHover and SurfacePressed while hovered or pressed.
	Surface        Color
	SurfaceHover   Color
	SurfacePressed Color
	// Border outlines controls.
	Border Color
	// Text and TextMuted color text.
	Text      Color
	TextMuted Color
	// Accent colors primary buttons, checked controls and focus rings;
	// AccentText is text on it.
	Accent        Color
	AccentHover   Color
	AccentPressed Color
	AccentText    Color
	Danger        Color
	Warning       Color
	Success       Color
	// Selection highlights selected text, Focus rings the control with the
	// keyboard focus.
	Selection Color
	Focus     Color
	// Scrollbar colors the thumbs of scroll bars.
	Scrollbar Color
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

// Palette names the colors of the window's theme: a style that sets
// Background: ui.Palette.Surface shows the theme's Surface, light or
// dark.
var Palette = Theme{
	Background: tok(1), Surface: tok(2), SurfaceHover: tok(3), SurfacePressed: tok(4),
	Border: tok(5), Text: tok(6), TextMuted: tok(7), Accent: tok(8), AccentHover: tok(9),
	AccentPressed: tok(10), AccentText: tok(11), Danger: tok(12), Warning: tok(13),
	Success: tok(14), Selection: tok(15), Focus: tok(16), Scrollbar: tok(17),
}

func tok(i uint8) Color { return Color{token: i, A: 255, set: true} }

// token returns the theme's color of a token.
func (t *Theme) token(i uint8) Color {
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
	}
	return Color{}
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
		Background:     Hex("#ffffff"),
		Surface:        Hex("#f4f4f5"),
		SurfaceHover:   Hex("#e9e9ec"),
		SurfacePressed: Hex("#dddde1"),
		Border:         Hex("#d9d9de"),
		Text:           Hex("#18181b"),
		TextMuted:      Hex("#71717a"),
		Accent:         Hex("#2563eb"),
		AccentHover:    Hex("#1d4ed8"),
		AccentPressed:  Hex("#1e40af"),
		AccentText:     Hex("#ffffff"),
		Danger:         Hex("#dc2626"),
		Warning:        Hex("#d97706"),
		Success:        Hex("#16a34a"),
		Selection:      RGBA(37, 99, 235, 0.25),
		Focus:          RGBA(37, 99, 235, 0.55),
		Scrollbar:      RGBA(0, 0, 0, 0.32),
		Radius:         6,
		FontSize:       defaultFontSize(),
	}
}

// DarkTheme returns the theme of a dark appearance.
func DarkTheme() *Theme {
	return &Theme{
		Dark:           true,
		Background:     Hex("#18181b"),
		Surface:        Hex("#27272a"),
		SurfaceHover:   Hex("#323236"),
		SurfacePressed: Hex("#3c3c41"),
		Border:         Hex("#3f3f46"),
		Text:           Hex("#f4f4f5"),
		TextMuted:      Hex("#a1a1aa"),
		Accent:         Hex("#3b82f6"),
		AccentHover:    Hex("#60a5fa"),
		AccentPressed:  Hex("#2563eb"),
		AccentText:     Hex("#ffffff"),
		Danger:         Hex("#ef4444"),
		Warning:        Hex("#f59e0b"),
		Success:        Hex("#22c55e"),
		Selection:      RGBA(59, 130, 246, 0.4),
		Focus:          RGBA(96, 165, 250, 0.6),
		Scrollbar:      RGBA(255, 255, 255, 0.35),
		Radius:         6,
		FontSize:       defaultFontSize(),
	}
}
