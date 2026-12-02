//go:build !mygo_noinspector

package ui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/internal/surface"
)

// Under mygo dev, a change of the code restarts the app, and Go can't
// carry a running program across: so each window writes down what it can
// tell of itself, as it goes, and the next run takes it back as its
// elements come. How far its scroll containers are scrolled and what its
// Routers show bring the view back as the developer left it. Elements are
// known by their place in the tree, the indexes of the children leading
// to them, and the locations of the routers' pages, which a change of the
// code elsewhere keeps. Nothing of this is
// in release builds (mygo_noinspector).

// devStateEvery is how far behind the app the last words before a restart
// may be.
const devStateEvery = 300 * time.Millisecond

// devWindows numbers the windows of a run, whose order the restart keeps.
var devWindows atomic.Int32

// keptScroll is how far a scroll container was scrolled.
type keptScroll struct {
	X float32 `json:"x,omitempty"`
	Y float32 `json:"y,omitempty"`
}

// keptRouter is what a router showed: its history's locations, and the
// one shown.
type keptRouter struct {
	Locs []string `json:"locs"`
	At   int      `json:"at"`
}

// keptWindow is what a window writes down, by the places of elements.
type keptWindow struct {
	Scrolls map[string]keptScroll  `json:"scrolls,omitempty"`
	Routers map[string]*keptRouter `json:"routers,omitempty"`
}

// devState is a window's, under mygo dev.
type devState struct {
	// kept is what the last run wrote, until the elements come.
	kept *keptWindow
	// routers are the routers on show, by the element of their View.
	routers map[*Router]Element
	// firsts are where the routers brought back would have started, had
	// they not come back, until their first frame.
	firsts map[*Router]devFirstRoute
}

// devFirstRoute is where a router would have started.
type devFirstRoute struct {
	entries []*routeEntry
	at      int
}

func init() {
	devAttach = attachDevState
}

func devStatePath(n int32) (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "mygo-dev-state", fmt.Sprintf("%s-%d.json", filepath.Base(exe), n)), nil
}

// attachDevState takes back what the last run wrote, and goes on writing
// it, for a window mygo dev launched.
func attachDevState(h *windowHost) {
	if !surface.DevLaunched || h.conn.Post == nil {
		return
	}
	path, err := devStatePath(devWindows.Add(1))
	if err != nil {
		return
	}
	e := h.e
	var last []byte
	if data, err := os.ReadFile(path); err == nil {
		last = data
	}
	e.startDevState(last)
	if os.MkdirAll(filepath.Dir(path), 0o755) != nil {
		return
	}
	go func() {
		// A window closed drops what's posted to it, which ends this.
		var waiting atomic.Int32
		for range time.Tick(devStateEvery) {
			if waiting.Add(1) > 16 {
				return
			}
			h.conn.Post(func() {
				waiting.Store(0)
				if e.closed {
					return
				}
				data := e.keptNow()
				if data == nil || bytes.Equal(data, last) {
					return
				}
				last = data
				// Off the main thread, whole or not at all, as the end comes
				// without a word.
				go func() {
					tmp := path + ".tmp"
					if os.WriteFile(tmp, data, 0o600) == nil {
						os.Rename(tmp, path)
					}
				}()
			})
		}
	}()
}

// startDevState readies the window to take back data, what the last run
// wrote (nil for nothing), as its elements come.
func (e *engine) startDevState(data []byte) {
	d := &devState{routers: map[*Router]Element{}, firsts: map[*Router]devFirstRoute{}}
	if data != nil {
		var k keptWindow
		if json.Unmarshal(data, &k) == nil {
			d.kept = &k
		}
	}
	e.dev = d
	devRouter = noteDevRouter
	done := false
	e.afterFrame(func() {
		if done {
			return
		}
		done = true
		e.restoreDev()
	})
}

// placeSep separates the steps of a place, which no location holds.
const placeSep = "\x1f"

// step names c, the index-th child of its parent, in a place: by its
// index, or, for a page of a Router, by the location it shows, as the
// pages a router keeps beside it come and go.
func (e *engine) step(c nodeID, index int) string {
	if x := e.ext[c]; x != nil {
		if pg, ok := x.widget.(*routePage); ok {
			return "@" + pg.loc.Peek()
		}
	}
	return strconv.Itoa(index)
}

// placeOf returns where id is in the tree: the steps leading to it from
// the root, "" for the root, or false for a node outside the view (in a
// layer).
func (e *engine) placeOf(id nodeID) (string, bool) {
	var steps []string
	for id != e.root {
		n := e.n(id)
		if n.parent == 0 {
			return "", false
		}
		i := 0
		for c := e.n(n.parent).first; c != id; c = e.n(c).next {
			i++
		}
		steps = append(steps, e.step(id, i))
		id = n.parent
	}
	slices.Reverse(steps)
	return strings.Join(steps, placeSep), true
}

// nodeAt returns the node at place, 0 for none.
func (e *engine) nodeAt(place string) nodeID {
	id := e.root
	if place == "" {
		return id
	}
	for _, s := range strings.Split(place, placeSep) {
		i, c := 0, e.n(id).first
		for ; c != 0 && e.step(c, i) != s; c = e.n(c).next {
			i++
		}
		if c == 0 {
			return 0
		}
		id = c
	}
	return id
}

// keptNow writes the window down.
func (e *engine) keptNow() []byte {
	k := keptWindow{}
	var walk func(id nodeID, place string)
	walk = func(id nodeID, place string) {
		if x := e.ext[id]; x != nil && (x.scrollX != 0 || x.scrollY != 0) {
			if k.Scrolls == nil {
				k.Scrolls = map[string]keptScroll{}
			}
			k.Scrolls[place] = keptScroll{x.scrollX, x.scrollY}
		}
		i := 0
		for c := e.n(id).first; c != 0; c = e.n(c).next {
			p := e.step(c, i)
			if place != "" {
				p = place + placeSep + p
			}
			walk(c, p)
			i++
		}
	}
	walk(e.root, "")
	for r, el := range e.dev.routers {
		id := el.node()
		if id == 0 {
			delete(e.dev.routers, r)
			continue
		}
		place, ok := e.placeOf(id)
		if !ok {
			continue
		}
		kr := &keptRouter{At: r.at}
		for _, en := range r.entries {
			kr.Locs = append(kr.Locs, en.loc)
		}
		if k.Routers == nil {
			k.Routers = map[string]*keptRouter{}
		}
		k.Routers[place] = kr
	}
	data, err := json.Marshal(&k)
	if err != nil {
		return nil
	}
	return data
}

// noteDevRouter brings a router back to where it was as its View is
// made, the first time it shows.
func noteDevRouter(r *Router, box Element) {
	e := box.c.e
	d := e.dev
	if d == nil {
		return
	}
	if _, ok := d.routers[r]; ok {
		return
	}
	d.routers[r] = box
	if d.kept == nil {
		return
	}
	place, ok := e.placeOf(box.id)
	if !ok {
		return
	}
	k := d.kept.Routers[place]
	if k == nil || len(k.Locs) == 0 || k.At < 0 || k.At >= len(k.Locs) {
		return
	}
	delete(d.kept.Routers, place) // taken once
	d.firsts[r] = devFirstRoute{slices.Clone(r.entries), r.at}
	r.entries = r.entries[:0]
	for _, loc := range k.Locs {
		r.entries = append(r.entries, &routeEntry{loc: loc})
	}
	r.at, r.base = k.At, 0
}

// restoreDev scrolls the scroll containers back, once the first frame
// laid out what they hold, and takes back to where they would have
// started the routers brought back to a page that shows nothing: the
// change of the code removed its route, and it would write the blank page
// down for the next run too.
func (e *engine) restoreDev() {
	d := e.dev
	for r, first := range d.firsts {
		if box := d.routers[r].node(); box != 0 && e.blank(box) {
			r.entries, r.at = first.entries, first.at
			e.handle(r.changed)
		}
	}
	d.firsts = nil
	if d.kept == nil {
		return
	}
	for place, s := range d.kept.Scrolls {
		id := e.nodeAt(place)
		if id == 0 {
			continue
		}
		if sx, sy := e.style(id).scrolls(); !sx && !sy {
			continue
		}
		e.scrollBy(id, s.X-e.x(id).scrollX, s.Y-e.x(id).scrollY)
	}
	d.kept = nil
}

// blank reports whether nothing shows inside id: no text, and no element
// that assistive technology would read.
func (e *engine) blank(id nodeID) bool {
	for c := e.n(id).first; c != 0; c = e.n(c).next {
		if e.n(c).flags&(flagHidden|flagExiting|flagRemoved) != 0 {
			continue
		}
		if e.n(c).kind != kindGroup && e.says(c) || !e.blank(c) {
			return false
		}
	}
	return true
}
