package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

func TestLightDark(t *testing.T) {
	amber := style.LightDark(style.Hex("#9a6700"), style.Hex("#d29922"))
	if again := style.LightDark(style.Hex("#9a6700"), style.Hex("#d29922")); again != amber {
		t.Error("the same pair made another color")
	}
	tt := NewTester(func(c *Context) {
		Text(c, "warn").Style(Style{TextColor: amber})
	}, 100, 40)
	if g := tt.scene().Glyphs[0].Color; g.R != 0x9a || g.G != 0x67 {
		t.Errorf("light: the text is %v", g)
	}
	before := tt.Stats()
	tt.e.setTheme(DarkTheme())
	tt.Frame()
	if g := tt.scene().Glyphs[0].Color; g.R != 0xd2 || g.G != 0x99 {
		t.Errorf("dark: the text is %v", g)
	}
	if d := diff(tt.Stats(), before); d.Shaped != 0 || d.Bindings != 0 {
		t.Errorf("the theme's change shaped %d and ran %d bindings", d.Shaped, d.Bindings)
	}
	muted := style.LightDark(style.Palette.TextMuted, style.Palette.Accent).Alpha(0.5)
	if c := LightTheme().Resolve(muted); c.R != LightTheme().TextMuted.R || c.A != 128 {
		t.Errorf("a pair of the palette's colors at half alpha shows %v", c)
	}
}

func TestAfterAndClipboard(t *testing.T) {
	copied := NewSignal(false)
	tt := NewTester(func(c *Context) {
		Button(c, func() string {
			if copied.Get() {
				return "Copied"
			}
			return "Copy"
		}).OnClick(func() {
			c.WriteClipboard("code")
			copied.Set(true)
			c.After(2*time.Second, func() { copied.Set(false) })
		})
	}, 200, 60)
	tt.Click("Copy")
	tt.Frame()
	if !tt.HasText("Copied") || tt.Clipboard() != "code" {
		t.Fatalf("after a click: %v, clipboard %q", tt.Texts(), tt.Clipboard())
	}
	tt.Advance(time.Second)
	if !tt.HasText("Copied") {
		t.Fatal("it went back within a second")
	}
	tt.Advance(time.Second)
	if !tt.HasText("Copy") {
		t.Fatalf("after two seconds: %v", tt.Texts())
	}
}

func TestRichTextNewColorsKeepShape(t *testing.T) {
	alpha := NewSignal(float32(0.2))
	tt := NewTester(func(c *Context) {
		RichText(c, func() []Span {
			return []Span{{Text: "Hello "}, {Text: "world", Style: Style{TextColor: style.RGB(0, 0, 0).Alpha(alpha.Get())}}}
		})
	}, 200, 40)
	before := tt.Stats()
	alpha.Set(1)
	tt.Frame()
	if d := diff(tt.Stats(), before); d.Shaped != 0 || d.Measured != 0 || d.Painted == 0 {
		t.Errorf("spans in new colors shaped %d, measured %d and painted %d", d.Shaped, d.Measured, d.Painted)
	}
}
