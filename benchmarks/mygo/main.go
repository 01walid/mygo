// Command mygo is MyGo's app for the comparison of benchmarks/README.md, with
// the scenes the other frameworks' apps have.
//
// It is written as 1.0 apps are: the views run once, and what a scene
// changes each frame is a signal that the elements showing it follow. A
// recorder element asks for a frame after each, as long as the run goes,
// and has the scene take its step before the next.
package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// recorder times frames and says on standard output how the run goes.
type recorder struct {
	warmup, frames int
	seen           int
	last, started  time.Time
	intervals      []time.Duration
	out            io.Writer
	// now is the clock the frames are timed by: the wall clock, but in
	// tests.
	now func() time.Time
}

func newRecorder() *recorder {
	return &recorder{warmup: env("BENCH_WARMUP", 120), frames: env("BENCH_FRAMES", 600), out: os.Stdout, now: time.Now}
}

func env(name string, fallback int) int {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil {
		return n
	}
	return fallback
}

// view makes the recorder's element, which paints nothing and counts the
// frames it is painted in: while the run wants more, it asks for the next
// and has step take the scene's step before it (Context.Post), so that
// every frame of the run shows a change.
func (r *recorder) view(c *ui.Context, step func()) {
	ui.Box(c).Style(ui.Style{Position: ui.Absolute, Left: ui.Px(0), Top: ui.Px(0), Width: 1, Height: 1}).
		Draw(func(p *ui.Painter, _ ui.Rect) {
			if r.tick() {
				p.AnimationFrame()
				c.Post(step)
			}
		})
}

// tick counts a frame, and reports whether the run wants another.
func (r *recorder) tick() bool {
	now := r.now()
	r.seen++
	switch {
	case r.seen == r.warmup:
		fmt.Fprintln(r.out, "start")
		r.started = now
	case r.seen > r.warmup && r.seen <= r.warmup+r.frames:
		r.intervals = append(r.intervals, now.Sub(r.last))
		if len(r.intervals) == r.frames {
			slices.Sort(r.intervals)
			fmt.Fprintf(r.out, `done {"frames":%d,"wallUs":%d,"p50Us":%d,"p99Us":%d,"maxUs":%d}`+"\n",
				r.frames, now.Sub(r.started).Microseconds(),
				r.intervals[r.frames/2].Microseconds(), r.intervals[r.frames*99/100].Microseconds(), r.intervals[r.frames-1].Microseconds())
		}
	}
	r.last = now
	return r.seen <= r.warmup+r.frames
}

var wordList = [...]string{
	"window", "button", "layout", "render", "scroll", "update", "shadow", "cursor",
	"memory", "thread", "signal", "bitmap", "stroke", "column", "editor", "kernel",
	"packet", "vector", "syntax", "buffer", "format", "cipher", "socket", "module",
	"branch", "commit", "server", "client", "screen", "pointer", "display", "palette",
}

// words is the text of a seed, the same in every framework's app.
func words(seed, n int) string {
	x := uint32(seed)
	var b []byte
	for i := range n {
		x = x*1103515245 + 12345
		if i > 0 {
			b = append(b, ' ')
		}
		b = append(b, wordList[(x>>16)%uint32(len(wordList))]...)
	}
	return string(b)
}

func cellValue(cell, frame int) float64 {
	return float64((cell*7919+frame*31)%100000) / 100
}

func inc(n int) int { return n + 1 }
func dec(n int) int { return n - 1 }

var (
	fill   = ui.Style{Width: ui.Fill, Height: ui.Fill}
	center = ui.Style{Width: ui.Fill, Height: ui.Fill, Align: ui.Center, Justify: ui.JustifyCenter, Gap: 16}
	big    = ui.Style{FontSize: 56, FontWeight: ui.Bold}
	row    = ui.Style{Direction: ui.Horizontal, Gap: 8}
	square = ui.Style{Width: 44}
)

// counter: the smallest app, for starting and idling.
func counter(c *ui.Context) {
	n := ui.NewSignal(0)
	ui.Column(c).Style(center).Children(func() {
		ui.Textf(c, "%d", n).Style(big)
		ui.Row(c).Style(row).Children(func() {
			ui.Button(c, "−").Label("Decrement").Style(square).OnClick(func() { n.Update(dec) })
			ui.Button(c, "Reset").OnClick(func() { n.Set(0) })
			ui.Button(c, "+").Label("Increment").Style(square).OnClick(func() { n.Update(inc) })
		})
	})
}

var (
	listRow  = ui.Style{Direction: ui.Horizontal, Height: 40, Padding: ui.Pad(0, 12), Gap: 12, Align: ui.Center}
	grow     = ui.Style{Grow: 1}
	itemText = ui.Style{FontSize: 13, NoWrap: true}
	itemSub  = ui.Style{FontSize: 11, TextColor: ui.Palette.TextMuted, NoWrap: true}
	listRows = ui.Style{Padding: ui.Pad(0), Radius: 0, Gap: 0}
	bare     = ui.Style{Width: ui.Fill, Height: ui.Fill, Padding: ui.Pad(0)}
)

// list: 100,000 rows of text, scrolling 8 DIPs a frame. The list makes
// only the rows in view, and as it scrolls, those that come into it.
func list(rec *recorder) func(c *ui.Context) {
	items := make([]int, 100_000)
	for i := range items {
		items[i] = i
	}
	return func(c *ui.Context) {
		var l *ui.ListElement[int, int]
		ui.Box(c).Style(fill).Children(func() {
			l = ui.List(c, items, func(i int) int { return i }, func(c *ui.Context, i int, _ ui.ListRow) {
				ui.Row(c).Style(listRow).Children(func() {
					ui.Column(c).Style(grow).Children(func() {
						ui.Textf(c, "Item %d", i).Style(itemText)
						ui.Text(c, words(i+1, 6)).Style(itemSub)
					})
					ui.Textf(c, "%.2f", cellValue(i, 0)).Style(itemText)
				})
			}).RowHeight(40).RowStyle(listRows).Style(bare)
		})
		rec.view(c, func() { l.ScrollBy(8) })
	}
}

var (
	cell     = ui.Style{Width: 40, Height: 20, Align: ui.Center, Justify: ui.JustifyCenter}
	cellText = ui.Style{FontSize: 11, TextColor: ui.RGB(0x10, 0x10, 0x10), NoWrap: true}
	cellRow  = ui.Style{Direction: ui.Horizontal}
	low      = cell.With(ui.Style{Background: ui.RGB(0xf6, 0xc9, 0xc4)})
	mid      = cell.With(ui.Style{Background: ui.RGB(0xf4, 0xe8, 0xb8)})
	high     = cell.With(ui.Style{Background: ui.RGB(0xc6, 0xe9, 0xc8)})
)

// grid: 600 cells of a live dashboard, each changing every frame. Each
// cell's text and color follow the frame's signal: a frame runs their
// bindings, which change those two properties alone.
func grid(rec *recorder) func(c *ui.Context) {
	return func(c *ui.Context) {
		frame := ui.NewSignal(0)
		ui.Column(c).Style(fill).Children(func() {
			for r := range 30 {
				ui.Row(c).Style(cellRow).Children(func() {
					for col := range 20 {
						i := r*20 + col
						v := ui.NewMemo(func() float64 { return cellValue(i, frame.Get()) })
						ui.Box(c).Style(func() ui.Style { return cellStyle(v.Get()) }).Children(func() {
							ui.Textf(c, "%.2f", v).Style(cellText)
						})
					}
				})
			}
		})
		rec.view(c, func() { frame.Update(inc) })
	}
}

func cellStyle(v float64) ui.Style {
	switch {
	case v < 333:
		return low
	case v < 666:
		return mid
	}
	return high
}

var (
	page      = ui.Style{Gap: 8, Padding: ui.Pad(12)}
	paragraph = ui.Style{FontSize: 13}
)

// document: 40 paragraphs wrapping to a width that changes every frame, as
// when a window of text is resized. The column's width follows the frame;
// its paragraphs keep their shaping and break their lines anew.
func document(rec *recorder, paragraphs []string) func(c *ui.Context) {
	return func(c *ui.Context) {
		frame := ui.NewSignal(0)
		ui.ScrollView(c).Style(fill).Children(func() {
			ui.Column(c).Style(func() ui.Style {
				width := float32(math.Round(600 + 150*math.Sin(float64(frame.Get())/30)))
				return page.With(ui.Style{Width: ui.Length(width)})
			}).Children(func() {
				for _, p := range paragraphs {
					ui.Text(c, p).Style(paragraph)
				}
			})
		})
		rec.view(c, func() { frame.Update(inc) })
	}
}

func paragraphs() []string {
	var ps []string
	for i := range 40 {
		ps = append(ps, words(i+1, 70))
	}
	return ps
}

func main() {
	scene := "counter"
	if len(os.Args) > 1 {
		scene = os.Args[1]
	}
	var content mygo.Content
	width, height := 800, 600
	switch scene {
	case "counter":
		width, height = 360, 260
		content = ui.View(counter)
	case "list":
		content = ui.View(list(newRecorder()))
	case "grid":
		content = ui.View(grid(newRecorder()))
	case "document":
		content = ui.View(document(newRecorder(), paragraphs()))
	default:
		log.Fatalf("no scene %q", scene)
	}
	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{Title: "Benchmark", Width: width, Height: height, UseContentSize: true, Content: content})
		// Called once the first frame is drawn. Windows show from here too.
		w.OnReadyToShow(func() { fmt.Println("ready") })
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
