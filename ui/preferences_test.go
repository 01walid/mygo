package ui

import (
	"testing"

	sty "github.com/egoist/mygo/style"
)

// sameTheme reports whether a and b look the same, whatever they followed.
func sameTheme(a, b *Theme) bool {
	x, y := *a, *b
	x.followed, y.followed = nil, nil
	return x == y
}

// A theme that follows the desktop follows it again from what it was:
// the same settings twice change nothing, settings turned off go back,
// and what the app set in between stays.
func TestThemeWithPreferencesAgain(t *testing.T) {
	p := Preferences{Accent: sty.RGB(219, 39, 119), HighContrast: true, TextScale: 1.5}
	usual := Preferences{TextScale: 1}
	for _, base := range []*Theme{LightTheme(), DarkTheme()} {
		once := base.WithPreferences(p)
		if twice := once.WithPreferences(p); !sameTheme(twice, once) {
			t.Errorf("dark %v: twice %+v, once %+v", base.Dark, twice, once)
		}
		// Every field following changes goes back.
		if off := once.WithPreferences(usual); !sameTheme(off, base) {
			t.Errorf("dark %v: turned off %+v, not %+v", base.Dark, off, base)
		}
		edited := *once
		edited.Background, edited.Border = sty.Hex("#18181b"), sty.Hex("#3f3f46")
		again := edited.WithPreferences(p)
		if again.Background != edited.Background || again.Border != sty.Hex("#3f3f46").Mix(again.Resolve(again.Text), 0.45) || again.FontSize != once.FontSize {
			t.Errorf("dark %v: edited then followed %+v", base.Dark, again)
		}
	}
}
