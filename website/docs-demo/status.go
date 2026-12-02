package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Icons of the status demos.
var (
	statusInbox = icon(`<path d="M22 12h-6l-2 3h-4l-2-3H2"/><path d="M5.5 5.1 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.5-6.9A2 2 0 0 0 16.8 4H7.2a2 2 0 0 0-1.7 1.1z"/>`)
	statusSend  = icon(`<path d="m22 2-7 20-4-9-9-4z"/><path d="M22 2 11 13"/>`)
	statusDraft = icon(`<path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"/>`)
	statusHeart = icon(`<path d="M19 14c1.5-1.5 3-3.2 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.8 0-3 .5-4.5 2-1.5-1.5-2.7-2-4.5-2A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4 3 5.5l7 7z"/>`)
)

// statusArt is an illustration in its own colors, with currentColor for
// its ground.
var statusArt = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 80">
<defs><linearGradient id="sky" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#38BDF8"/><stop offset="1" stop-color="#E0F2FE"/></linearGradient>
<clipPath id="card"><rect width="120" height="80" rx="10"/></clipPath></defs>
<g clip-path="url(#card)">
<rect width="120" height="80" fill="url(#sky)"/>
<circle cx="88" cy="24" r="10" fill="#FACC15"/>
<path d="M0 62 30 30l22 22 14-12 26 22H0z" fill="#16A34A"/>
<path d="M30 30l8 8-8 4-8-4z" fill="#F0FDF4"/>
<rect y="62" width="120" height="18" fill="currentColor" opacity=".25"/>
</g>
</svg>`))

// statusMix mixes a and b, t of the way to b.
func statusMix(a, b color.RGBA, t float64) color.RGBA {
	t = max(0, min(1, t))
	m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 255}
}

// statusPhoto draws a sunset over hills, a photo of 320×180 pixels.
func statusPhoto() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 320, 180))
	statusSunset(img, 112)
	return img
}

// statusSunset draws a sunset over hills into img, of 320×180 pixels, its
// sun's center sunY pixels from the top.
func statusSunset(img *image.RGBA, sunY float64) {
	const w, h = 320, 180
	top, mid, low := color.RGBA{30, 41, 99, 255}, color.RGBA{219, 39, 119, 255}, color.RGBA{251, 146, 60, 255}
	sun := color.RGBA{254, 240, 138, 255}
	far, near := color.RGBA{88, 28, 135, 255}, color.RGBA{30, 27, 75, 255}
	for y := range h {
		for x := range w {
			fy := float64(y) / 120
			c := statusMix(top, mid, fy*1.6)
			if fy > 0.6 {
				c = statusMix(mid, low, (fy-0.6)/0.4)
			}
			// The sun, with a soft edge.
			d := math.Hypot(float64(x)-210, float64(y)-sunY) - 30
			c = statusMix(c, sun, 0.5-d)
			if glow := 1 - math.Hypot(float64(x)-210, float64(y)-sunY)/110; glow > 0 {
				c = statusMix(c, sun, glow*glow*0.35)
			}
			// Two hills, the far one first.
			fx := float64(x)
			if hy := 128 + 14*math.Sin(fx/38) + 6*math.Sin(fx/13); float64(y) > hy {
				c = statusMix(c, far, float64(y)-hy)
			}
			if hy := 148 + 12*math.Sin(fx/52+2) + 4*math.Sin(fx/17); float64(y) > hy {
				c = statusMix(c, near, float64(y)-hy)
			}
			img.SetRGBA(x, y, c)
		}
	}
}

// statusPortrait draws a person's silhouette on a gradient, 96 pixels
// square.
func statusPortrait() *image.RGBA {
	const n = 96
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	a, b := color.RGBA{45, 212, 191, 255}, color.RGBA{59, 130, 246, 255}
	skin := color.RGBA{255, 237, 213, 255}
	for y := range n {
		for x := range n {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			c := statusMix(a, b, (fx+fy)/(2*n))
			head := 20 - math.Hypot(fx-48, fy-38)
			body := 34 - math.Hypot((fx-48)*0.8, fy-100)
			c = statusMix(c, skin, max(head, body)+0.5)
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

// statusLogo draws a logo, a ring on a diagonal gradient, 128 pixels
// square.
func statusLogo() *image.RGBA {
	const n = 128
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	a, b := color.RGBA{99, 102, 241, 255}, color.RGBA{236, 72, 153, 255}
	white := color.RGBA{255, 255, 255, 255}
	for y := range n {
		for x := range n {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			c := statusMix(a, b, (fx+fy)/(2*n))
			ring := 9 - math.Abs(math.Hypot(fx-64, fy-64)-34)
			c = statusMix(c, white, ring+0.5)
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

var (
	statusPhotoBitmap    = ui.NewBitmap(statusPhoto())
	statusPortraitBitmap = ui.NewBitmap(statusPortrait())
	statusLogoBitmap     = ui.NewBitmap(statusLogo())
)

var (
	progressBox = ui.Style{Width: 320, Gap: 8}
	meterBox    = ui.Style{Width: 320, Gap: 6}
	meterHead   = ui.Style{Direction: s.Horizontal, Padding: s.Pad(4, 0, 0, 0)}
	mailboxes   = ui.Style{Width: 200, Height: 130, Radius: 8, Background: s.Palette.Surface}
	newBadge    = ui.Style{Background: s.Palette.Accent, TextColor: s.Palette.AccentText}
	actions     = ui.Style{Gap: 8, Align: s.Start}
	logo        = ui.Style{Width: 64, Height: 64, Radius: 12, Overflow: s.Clip}
	photoBox    = ui.Style{Width: 200, Height: 130, Radius: 8, Overflow: s.Clip, Background: s.Palette.Surface}
	art         = ui.Style{Width: 120}
	big         = ui.Style{FontSize: 24}
)

func init() {
	demo("progress", func(c *ui.Context) {
		done, total := ui.NewSignal(2), 5
		ui.Column(c).Style(progressBox).Children(func() {
			ui.Text(c, func() string { return fmt.Sprintf("Uploaded %d of %d files", done.Get(), total) }).Style(ui.Style{FontSize: 12})
			ui.ProgressBar(c, func() float64 { return float64(done.Get()) / float64(total) }).Label("Uploading")
		})
		ui.Row(c).Style(row).Children(func() {
			ui.Button(c, "Upload a file").Disabled(func() bool { return done.Get() == total }).OnClick(func() { done.Update(inc) })
			ui.Button(c, "Reset").Disabled(func() bool { return done.Get() == 0 }).OnClick(func() { done.Set(0) })
		})
		status(c, "A bar of unknown progress is not yet in MyGo 1.0")
	})

	notYet("spinner", "Spinner")

	demo("meter", func(c *ui.Context) {
		const size = 500
		used, battery := ui.NewSignal(430.0), ui.NewSignal(64.0)
		ui.Column(c).Style(meterBox).Children(func() {
			ui.Row(c).Style(meterHead).Children(func() {
				ui.Text(c, "Disk").Style(ui.Style{FontSize: 12})
				ui.Spacer(c)
				ui.Text(c, func() string { return fmt.Sprintf("%.0f of %d GB", used.Get(), size) }).Style(small)
			})
			ui.Meter(c, used, 0, size, &ui.MeterLevels{Warning: 0.8 * size, Critical: 0.95 * size}).Label("Disk")
			ui.Slider(c, used, 0, size).Label("Disk used")
			ui.Row(c).Style(meterHead).Children(func() {
				ui.Text(c, "Battery").Style(ui.Style{FontSize: 12})
				ui.Spacer(c)
				ui.Text(c, func() string { return fmt.Sprintf("%.0f%%", battery.Get()) }).Style(small)
			})
			ui.Meter(c, battery, 0, 100, &ui.MeterLevels{Warning: 20, Critical: 10}).Label("Battery")
			ui.Slider(c, battery, 0, 100).Label("Battery charge")
		})
	})

	demo("badge", func(c *ui.Context) {
		mailbox, unread := ui.NewSignal("drafts"), ui.NewSignal(3)
		// Opening the inbox reads its messages.
		ui.Effect(func() {
			if mailbox.Get() == "inbox" {
				unread.Set(0)
			}
		})
		ui.Row(c).Style(row.With(ui.Style{Gap: 24})).Children(func() {
			ui.Sidebar(c, mailbox, func() {
				ui.SidebarSection(c, "Mailboxes", nil, func() {
					ui.SidebarItem(c, "inbox", statusInbox, "Inbox").Children(func() {
						ui.Show(c, func() bool { return unread.Get() > 0 }, func() {
							ui.Badge(c, func() string { return fmt.Sprint(unread.Get()) })
						})
					})
					ui.SidebarItem(c, "drafts", statusDraft, "Drafts").Children(func() {
						ui.Badge(c, "New").Style(newBadge)
					})
					ui.SidebarItem(c, "sent", statusSend, "Sent")
				})
			}).Label("Mailboxes").Style(mailboxes)
			ui.Column(c).Style(actions).Children(func() {
				ui.Button(c, "Receive a message").OnClick(func() { unread.Update(inc) })
				status(c, func() string {
					if n := unread.Get(); n > 0 {
						return fmt.Sprintf("%d unread: open the inbox to read them", n)
					}
					return "No unread messages"
				})
			})
		})
	})

	fits := []ui.Fit{ui.Contain, ui.Cover, ui.FillBox, ui.ScaleDown, ui.NaturalSize}
	demo("image", func(c *ui.Context) {
		fit := ui.NewSignal(0)
		ui.Row(c).Style(row.With(ui.Style{Gap: 20})).Children(func() {
			ui.Image(c, statusLogoBitmap).Fit(ui.Contain).Style(logo)
			ui.Box(c).Style(photoBox).Children(func() {
				ui.Dynamic(c, func() {
					ui.Image(c, statusPhotoBitmap).Fit(fits[fit.Get()]).Style(ui.Style{Width: s.Fill, Height: s.Fill})
				})
			})
			ui.Image(c, statusArt).Style(art)
		})
		ui.Segmented(c, fit, "Contain", "Cover", "Fill box", "Scale down", "Natural size").Label("Fit")
	})

	notYet("video", "Video and VideoPlayer (package ui/video)")

	demo("icon", func(c *ui.Context) {
		ui.Row(c).Style(row.With(ui.Style{Gap: 6})).Children(func() {
			ui.Icon(c, iconSave)
			ui.Text(c, "Save")
		})
		ui.Row(c).Style(row.With(ui.Style{Gap: 16})).Children(func() {
			ui.Icon(c, iconSave).Style(big.With(ui.Style{TextColor: s.Palette.Danger}))
			ui.Icon(c, iconStar).Style(big.With(ui.Style{TextColor: s.Palette.Warning}))
			ui.Icon(c, statusHeart).Style(big.With(ui.Style{TextColor: s.Palette.Accent}))
			ui.Icon(c, iconBell).Style(big.With(ui.Style{TextColor: s.Palette.Success}))
		})
		ui.PrimaryButton(c, "").Label("Save").Children(func() {
			ui.Icon(c, iconSave)
			ui.Text(c, "Save").Style(noWrap)
		})
	})

	people := []string{"Grace Hopper", "Alan Turing", "Margaret Hamilton", "Linus"}
	demo("avatar", func(c *ui.Context) {
		name := ui.NewSignal("Ada Lovelace")
		ui.Row(c).Style(row).Children(func() {
			ui.Avatar(c, "Katherine Johnson", statusPortraitBitmap)
			for _, p := range people {
				ui.Avatar(c, p, nil)
			}
		})
		ui.Row(c).Style(row).Children(func() {
			// The avatar's initials and color follow the name.
			ui.Dynamic(c, func() { ui.Avatar(c, name.Get(), nil) })
			ui.TextInput(c, name).Placeholder("A name").Label("Name").Style(ui.Style{Width: 200})
		})
	})
}
