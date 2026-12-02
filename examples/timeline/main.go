// Timeline shows what a timeline is for: several tweens on one playhead,
// arranged and controlled together.
//
//	go run ./examples/timeline
//
// The card slides in from the left as it grows to its size, its title
// follows it, the rows come one after another, and the card bounces a
// little as it lands. One playhead drives all of it, so Play, Pause,
// Reverse, Restart and the scrubber move the whole intro together. The
// playhead moves with the window's clock only while it plays.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const windowW, windowH = 520, 480

// app is the window's state: what the intro's controls set.
type app struct {
	paused  *ui.Signal[bool]
	reverse *ui.Signal[bool]
	// runs counts the plays Restart started.
	runs int
}

func newApp() *app { return &app{paused: ui.NewSignal(false), reverse: ui.NewSignal(false)} }

func main() {
	s := newApp()
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Timeline",
			Width:   windowW,
			Height:  windowH,
			Content: ui.View(s.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

var (
	page      = ui.Style{Width: s.Fill, Height: s.Fill, Align: s.Center, Justify: s.Center, Gap: 18, Padding: s.Pad(24)}
	cardStyle = ui.Style{Width: 300, Padding: s.Pad(22), Gap: 10, Radius: 16, Background: s.Palette.Surface}
	titleText = ui.Style{FontSize: 20, FontWeight: s.Bold, TextColor: s.Palette.Text}
	rowStyle  = ui.Style{Direction: s.Horizontal, Gap: 8, TextColor: s.Palette.TextMuted}
	controls  = ui.Style{Direction: s.Horizontal, Gap: 8}
	scrubRow  = ui.Style{Direction: s.Horizontal, Gap: 10, Align: s.Center, Width: 300}
	timeText  = ui.Style{FontSize: 12, TextColor: s.Palette.TextMuted, Width: 96}
)

// view arranges the intro on one timeline, and its controls.
func (a *app) view(c *ui.Context) {
	tl := newTimeline()
	ms := 450 * time.Millisecond
	slide := tl.tween(tween{From: -420, To: 0, Duration: ms})
	grow := tl.tween(tween{From: 0.9, To: 1, Duration: ms}, withPrevious(0))
	fade := tl.tween(tween{From: 0, To: 1, Duration: 300 * time.Millisecond, Ease: ui.Linear}, atTime(150*time.Millisecond))
	tl.label("rows") // where the card lands, at 450ms
	names := [3]string{"Plan", "Build", "Ship"}
	var rows [3]func() float32
	for i := range rows {
		rows[i] = tl.tween(tween{From: 0, To: 1, Duration: 240 * time.Millisecond, Ease: ui.Linear},
			atLabel("rows", time.Duration(i)*90*time.Millisecond))
	}
	bounce := tl.tween(tween{From: 10, To: 0, Duration: 360 * time.Millisecond, Ease: ui.Bounce(ui.EaseOut)}, atTime(ms))
	p := &player{tl: tl, paused: a.paused, reverse: a.reverse, c: c}
	p.start()

	// Each moving element's style reads the playhead: as it plays, these
	// bindings alone run, and the frames only paint.
	ui.Column(c).Style(page).Children(func() {
		ui.Column(c).Style(func() ui.Style {
			return cardStyle.With(ui.Style{Pose: s.Pose{X: slide() + bounce(), Scale: grow()}})
		}).Children(func() {
			ui.Text(c, "A timeline").Style(func() ui.Style {
				f := fade()
				return titleText.With(ui.Style{Opacity: s.Frac(f), Pose: s.Pose{Y: (1 - f) * 12}})
			})
			for i, name := range names {
				ui.Row(c).Style(func() ui.Style {
					r := rows[i]()
					return rowStyle.With(ui.Style{Opacity: s.Frac(r), Pose: s.Pose{Y: (1 - r) * 14}})
				}).Children(func() { ui.Text(c, name) })
			}
		})
		ui.Row(c).Style(controls).Children(func() {
			ui.PrimaryButton(c, "Restart").OnClick(func() {
				a.runs++
				if a.reverse.Peek() {
					p.seek(tl.duration())
				} else {
					p.seek(0)
				}
			})
			ui.Button(c, "Pause").Disabled(a.paused).OnClick(func() { a.paused.Set(true); p.start() })
			ui.Button(c, "Play").Disabled(func() bool { return !a.paused.Get() }).OnClick(func() { a.paused.Set(false); p.start() })
			ui.Button(c, "Reverse").OnClick(func() { a.reverse.Set(!a.reverse.Peek()); p.start() })
		})
		ui.Row(c).Style(scrubRow).Children(func() {
			// The scrubber shows the playhead, and moving it puts the
			// playhead there, from where the intro goes on.
			scrub := ui.NewSignal(0.0)
			ui.Effect(func() { scrub.Set(float64(tl.at.Get()) / float64(tl.duration())) })
			ui.Effect(func() {
				v := scrub.Get()
				// The playhead moving the scrubber comes back here
				// within rounding: only a move of the user's seeks.
				if at := time.Duration(v * float64(tl.duration())); (at - tl.at.Peek()).Abs() > time.Millisecond {
					p.seek(at)
				}
			})
			ui.Slider(c, scrub, 0, 1).Label("Playhead").Style(ui.Style{Grow: 1})
			ui.Text(c, func() string {
				return fmt.Sprintf("%d / %d ms", tl.at.Get().Milliseconds(), tl.duration().Milliseconds())
			}).Style(timeText)
		})
	})
}
