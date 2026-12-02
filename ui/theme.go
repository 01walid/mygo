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
	Danger        style.Color
	Warning       style.Color
	Success       style.Color
	// Selection highlights selected text, Focus rings the control with the
	// keyboard focus.
	Selection style.Color
	Focus     style.Color
	// Scrollbar colors the thumbs of scroll bars.
	Scrollbar style.Color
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
		Background:     style.Hex("#ffffff"),
		Surface:        style.Hex("#f4f4f5"),
		SurfaceHover:   style.Hex("#e9e9ec"),
		SurfacePressed: style.Hex("#dddde1"),
		Border:         style.Hex("#d9d9de"),
		Text:           style.Hex("#18181b"),
		TextMuted:      style.Hex("#71717a"),
		Accent:         style.Hex("#2563eb"),
		AccentHover:    style.Hex("#1d4ed8"),
		AccentPressed:  style.Hex("#1e40af"),
		AccentText:     style.Hex("#ffffff"),
		Danger:         style.Hex("#dc2626"),
		Warning:        style.Hex("#d97706"),
		Success:        style.Hex("#16a34a"),
		Selection:      style.RGBA(37, 99, 235, 0.25),
		Focus:          style.RGBA(37, 99, 235, 0.55),
		Scrollbar:      style.RGBA(0, 0, 0, 0.32),
		Radius:         6,
		FontSize:       defaultFontSize(),
	}
}

// DarkTheme returns the theme of a dark appearance.
func DarkTheme() *Theme {
	return &Theme{
		Dark:           true,
		Background:     style.Hex("#18181b"),
		Surface:        style.Hex("#27272a"),
		SurfaceHover:   style.Hex("#323236"),
		SurfacePressed: style.Hex("#3c3c41"),
		Border:         style.Hex("#3f3f46"),
		Text:           style.Hex("#f4f4f5"),
		TextMuted:      style.Hex("#a1a1aa"),
		Accent:         style.Hex("#3b82f6"),
		AccentHover:    style.Hex("#60a5fa"),
		AccentPressed:  style.Hex("#2563eb"),
		AccentText:     style.Hex("#ffffff"),
		Danger:         style.Hex("#ef4444"),
		Warning:        style.Hex("#f59e0b"),
		Success:        style.Hex("#22c55e"),
		Selection:      style.RGBA(59, 130, 246, 0.4),
		Focus:          style.RGBA(96, 165, 250, 0.6),
		Scrollbar:      style.RGBA(255, 255, 255, 0.35),
		Radius:         6,
		FontSize:       defaultFontSize(),
	}
}
