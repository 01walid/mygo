// Video plays video in native UI, as a launcher's store page does: a
// short GIF loops behind the window's content, and a trailer with sound
// plays over it, with controls to pause it, seek and mute it.
//
//	go run ./examples/video
//
// The GIF decodes in Go (ui.NewGIFDecoder), on every system: its frames
// decode on a goroutine a few ahead, and each reaches the screen as it
// comes due, so the window draws one frame for each of the clip's and none
// between. It stands still while the window is out of sight, and shows its
// first frame while the desktop asks for less motion.
//
// The trailer, an MP4 of H.264 and AAC embedded in the app, plays with the
// system's media framework (package ui/video): AVFoundation on macOS,
// Media Foundation on Windows, GStreamer on Linux and the video element in
// browsers, which decode it in hardware where they can and play its sound
// in sync. Its pictures reach the window's renderer where the decoder left
// them, on the GPU.
package main

import (
	_ "embed"
	"fmt"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/video"
)

var (
	//go:embed waves.gif
	wavesGIF []byte
	//go:embed trailer.mp4
	trailerMP4 []byte
)

// app is the state the window shows.
type app struct {
	waves *ui.VideoPlayer
	// trailer is the trailer's player once opened, and trailerErr what
	// stopped it from opening, as a system without a media framework.
	trailer    *ui.Signal[*ui.VideoPlayer]
	trailerErr *ui.Signal[string]
	openErr    error
	muted      *ui.Signal[bool]
	seek       *ui.Signal[float64]
}

func newApp() (*app, error) {
	d, err := ui.NewGIFDecoder(wavesGIF)
	if err != nil {
		return nil, err
	}
	waves, err := ui.NewVideoPlayer(d)
	if err != nil {
		return nil, err
	}
	return &app{
		waves:   waves.SetLoop(true).SetMuted(true),
		trailer: ui.NewSignal[*ui.VideoPlayer](nil), trailerErr: ui.NewSignal(""),
		muted: ui.NewSignal(false), seek: ui.NewSignal(0.0),
	}, nil
}

// watch opens the trailer, which plays once a Video shows it.
func (s *app) watch() {
	p, err := video.OpenData(trailerMP4)
	if s.openErr = err; err != nil {
		s.trailerErr.Set(err.Error())
		return
	}
	s.muted.Set(false)
	s.trailer.Set(p)
	// The background holds still while the trailer plays.
	s.waves.Pause()
}

// closeTrailer stops the trailer and its sound.
func (s *app) closeTrailer() {
	s.trailer.Peek().Close()
	s.trailer.Set(nil)
	s.waves.Play()
}

var (
	white   = ui.RGB(255, 255, 255)
	fill    = ui.Style{Width: ui.Fill, Height: ui.Fill}
	overlay = ui.Style{Position: ui.Absolute, Top: ui.Px(0), Left: ui.Px(0), Right: ui.Px(0), Bottom: ui.Px(0),
		Align: ui.Center, Justify: ui.JustifyCenter, Gap: 16}
	title = ui.Style{FontSize: 44, FontWeight: ui.Bold, TextColor: white}
	panel = ui.Style{Width: ui.Px(480), Gap: 8, Padding: ui.Pad(12), Background: ui.RGBA(0, 0, 0, 0.8), Radius: 12}
)

// view makes the interface, once: what changes follows the signals.
func (s *app) view(c *ui.Context) {
	ui.Box(c).Style(fill).Children(func() {
		ui.Video(c, s.waves).Fit(ui.Cover).Style(fill)
		// Over the clip, which takes the window.
		ui.Column(c).Style(overlay).Children(func() {
			ui.Show(c, func() bool { return s.trailer.Get() != nil }, func() {
				s.trailerView(c, s.trailer.Peek())
			}, func() {
				ui.Text(c, "Wavelength").Style(title)
				ui.Row(c).Style(ui.Style{Gap: 8}).Children(func() {
					ui.Button(c, func() string {
						if s.waves.IsPlaying() {
							return "Pause"
						}
						return "Play"
					}).Style(ui.Style{Width: ui.Px(96)}).OnClick(func() {
						if s.waves.Playing() {
							s.waves.Pause()
						} else {
							s.waves.Play()
						}
					})
					ui.Button(c, "Watch the trailer").OnClick(s.watch)
				})
				ui.Text(c, s.trailerErr).Style(ui.Style{TextColor: white})
			})
		})
	})
}

// trailerView shows the trailer and its controls.
func (s *app) trailerView(c *ui.Context, p *ui.VideoPlayer) {
	ui.Column(c).Style(panel).Children(func() {
		ui.Box(c).Style(ui.Style{Width: ui.Px(456), Height: ui.Px(256), Align: ui.Center, Justify: ui.JustifyCenter}).Children(func() {
			ui.Video(c, p).Fit(ui.Contain).Label("Trailer").Style(ui.Style{Width: ui.Px(456), Height: ui.Px(256), Radius: 6})
			ui.Text(c, func() string {
				switch err := p.Err(); {
				case err != nil:
					return err.Error()
				case !p.Ready() || p.Buffering():
					return "Loading…"
				}
				return ""
			}).Style(ui.Style{Position: ui.Absolute, TextColor: white})
		})
		ui.Row(c).Style(ui.Style{Gap: 8}).Children(func() {
			ui.Button(c, func() string {
				if p.IsPlaying() {
					return "Pause"
				}
				return "Play"
			}).Style(ui.Style{Width: ui.Px(72)}).OnClick(func() {
				if p.Playing() {
					p.Pause()
				} else {
					p.Play()
				}
			})
			// The slider follows the video, and seeks it as it is dragged.
			ui.Effect(func() { s.seek.Set(p.Position().Seconds()) })
			ui.Effect(func() {
				if v := s.seek.Get(); ui.Untrack(func() bool { return abs(v-p.Position().Seconds()) > 0.3 }) {
					p.Seek(time.Duration(v * float64(time.Second)))
				}
			})
			ui.Dynamic(c, func() {
				// Made again once the video's length is known.
				ui.Slider(c, s.seek, 0, max(p.Duration().Seconds(), 0.001)).Label("Position").Style(ui.Style{Grow: 1})
			})
			ui.Text(c, func() string { return clock(p.Position()) + " / " + clock(p.Duration()) }).Style(ui.Style{TextColor: white})
			ui.Button(c, func() string {
				if s.muted.Get() {
					return "Unmute"
				}
				return "Mute"
			}).Style(ui.Style{Width: ui.Px(92)}).OnClick(func() {
				s.muted.Set(!s.muted.Peek())
				p.SetMuted(s.muted.Peek())
			})
			ui.Button(c, "Close").OnClick(s.closeTrailer)
		})
	})
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// clock is a time as minutes and seconds.
func clock(d time.Duration) string {
	sec := int(d.Round(time.Second) / time.Second)
	return fmt.Sprintf("%d:%02d", sec/60, sec%60)
}

func main() {
	s, err := newApp()
	if err != nil {
		log.Fatal(err)
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Video",
			Width:   640,
			Height:  400,
			Content: ui.View(s.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
