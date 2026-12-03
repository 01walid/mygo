package main

import (
	"fmt"
	"math/rand/v2"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// app is the window's state: the texture, and the draft in the composer.
type app struct {
	tex *texture
	// draft is the composer's text: typing keeps the wind blowing.
	draft *ui.Signal[string]
	// name is the wind's look and seed, shown in the corner.
	name *ui.Signal[string]
	// pane draws the texture, and input is the composer: a press there is
	// its own, and blows no ripple.
	pane, input ui.Element
	c           *ui.Context
	// pending is when the texture's next frame is due, and cancel its
	// timer.
	pending time.Time
	cancel  func()
}

var (
	paneStyle = ui.Style{Width: s.Fill, Height: s.Fill, Align: s.Center, Padding: s.Pad(0, 24), Background: s.Palette.Background}
	card      = ui.Style{Width: s.Fill, MaxWidth: 640, Gap: 12}
	composer  = ui.Style{Padding: s.Pad(14, 16), Radius: 14, Background: s.Palette.Surface,
		Shadow: s.Shadow{Y: 4, Blur: 18, Color: s.Hex("#0000000f")}}
	hintStyle = ui.Style{FontSize: 12, TextColor: s.Palette.TextMuted, TextAlign: s.Center}
	corner    = ui.Style{Direction: s.Horizontal, AlignSelf: s.End, Padding: s.Pad(0, 0, 10, 0)}
	nameStyle = ui.Style{FontSize: 11, Font: family, TextColor: s.Palette.TextMuted}
)

func newApp(seed uint32) *app {
	a := &app{tex: newTexture(seed, nil), draft: ui.NewSignal("")}
	a.name = ui.NewSignal(a.tex.w.name())
	return a
}

func (a *app) view() {
	a.c = ui.Current()
	a.tex.after = a.after
	ui.Shortcut(ui.Cmd, ui.KeyR, func() {
		a.tex.reseed(rand.Uint32())
		a.name.Set(a.tex.w.name())
		a.pane.Repaint()
	})
	// Typing keeps the wind blowing.
	ui.Watch(a.draft.Get, func(_, _ string) { a.wake() })

	a.pane = ui.Column().Style(paneStyle).Draw(func(p *ui.Painter, r ui.Rect) {
		// While the desktop asks for less motion, the texture shows the
		// wind as it stands.
		a.tex.still = p.ReduceMotion()
		a.tex.draw(p, r, p.Theme().Dark)
	})
	// The pointer stirs the air wherever it is over the pane, but for the
	// composer, which takes it itself.
	a.pane.OnPointerMove(func(x, y float32) {
		a.tex.move(x, y, a.c.Now())
		a.wake()
	}).OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 0 && !a.onComposer(ev.Window) {
			a.tex.tap(ev.X, ev.Y, a.c.Now())
			a.wake()
		}
	}).OnKey(func(ui.KeyEvent) bool {
		a.wake()
		return false
	}).Children(func() {
		// The card's middle lies where the texture is calmest, 45% down.
		ui.Spacer().Style(ui.Style{Grow: 45})
		ui.Column().Style(card).Children(func() {
			a.input = ui.TextInput(a.draft).Placeholder("Describe a task or ask a question").Label("Task").Style(composer)
			ui.Text(fmt.Sprintf("Move the pointer to warm the air, click to blow a ripple (every third a heart), %s for another wind.",
				ui.ShortcutText(ui.Cmd, ui.KeyR))).Style(hintStyle)
		})
		ui.Spacer().Style(ui.Style{Grow: 55})
		ui.Row().Style(corner).Children(func() {
			ui.Text(a.name).Style(nameStyle)
		})
	})
}

// wake has the wind blow again for its whole budget, and the texture
// move on, if it rested.
func (a *app) wake() {
	calm := a.tex.calm
	a.tex.wake()
	if calm && a.pane.Valid() {
		a.pane.Repaint()
	}
}

// after paints the texture again in d, unless it paints sooner.
func (a *app) after(d time.Duration) {
	at := a.c.Now().Add(d)
	if a.cancel != nil {
		if !at.Before(a.pending) {
			return
		}
		a.cancel()
	}
	a.pending = at
	a.cancel = a.c.After(d, func() {
		a.cancel = nil
		a.pane.Repaint()
	})
}

// onComposer reports whether p, in the window, lies on the composer.
func (a *app) onComposer(p ui.Point) bool {
	return a.input.Bounds().Contains(p)
}
