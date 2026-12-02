//go:build !js

// Package e2e drives the real native backend. It needs a desktop session,
// so it only runs with MYGO_E2E=1:
//
//	MYGO_E2E=1 go test ./internal/e2e
package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/wait"
)

type Greeter struct{}

func (Greeter) Greet(name string) string { return "Hello, " + name + "!" }

func (Greeter) Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func (Greeter) WindowID(ctx context.Context) int { return mygo.CallerWindow(ctx).ID() }

type Probe struct{ n atomic.Int32 }

func (p *Probe) Touch() { p.n.Add(1) }

var probe = &Probe{}

type Tick struct {
	N int `json:"n"`
}

type Streams struct{ stopped chan error }

func (Streams) Count(n int, ch *mygo.Channel[int]) error {
	for i := range n {
		if err := ch.Send(i); err != nil {
			return err
		}
	}
	return nil
}

func (s *Streams) Forever(ctx context.Context, ch *mygo.Channel[int]) error {
	for i := 0; ; i++ {
		if err := ch.Send(i); err != nil {
			s.stopped <- ctx.Err()
			return err
		}
	}
}

var streams = &Streams{stopped: make(chan error, 1)}

var ticked = mygo.NewEvent[Tick]("ticked")

const page = `<!doctype html><html><head><title>E2E</title></head>
<body style="margin:0;background:#1e90ff"><h1 id="h">MyGo</h1>
<script>
window.results = [];
mygo.on('ticked', (t) => results.push('tick' + t.n));
window.run = async () => {
  results.push(await mygo.call('Greeter.Greet', 'e2e'));
  results.push(await mygo.call('Greeter.Divide', 10, 4));
  try { await mygo.call('Greeter.Divide', 1, 0) } catch (e) { results.push(e.name + ':' + e.message) }
  results.push(await mygo.call('Greeter.WindowID') === mygo.windowId);
  const r = await fetch('/echo', { method: 'POST', body: 'ping' });
  results.push(r.status + ':' + await r.text());
  return results;
};
</script></body></html>`

func TestMain(m *testing.M) {
	if os.Getenv("MYGO_E2E") == "" {
		fmt.Println("skipping e2e tests; set MYGO_E2E=1 to run them in a desktop session")
		os.Exit(0)
	}
	if mode := os.Getenv("MYGO_E2E_CLIPBOARD_PEER"); mode != "" {
		clipboardPeer(mode)
		return
	}
	if os.Getenv("MYGO_E2E_FAKE_PORTAL") == "1" {
		fakePortal()
		return
	}
	if os.Getenv("MYGO_E2E_QUIT_DURING_DIALOG") == "1" {
		quitDuringDialog()
		return
	}
	if s := os.Getenv("MYGO_E2E_BEFORE_RUN"); s != "" {
		beforeRun(mygo.ThemeSource(s))
		return
	}
	if os.Getenv("MYGO_E2E_COOKIES_WHILE_OPENING") == "1" {
		cookiesWhileOpening()
		return
	}
	if os.Getenv("MYGO_E2E_WEBVIEW_OFF_MAIN") == "1" {
		webViewOffMain()
		return
	}
	if os.Getenv("MYGO_E2E_PROGRAM_NAME") == "1" {
		programName()
		return
	}
	mygo.Bind(Greeter{}, probe, streams, Bench{})
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, page)
	})
	mux.HandleFunc("/report.bin", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="report.bin"`)
		io.WriteString(w, "binary report")
	})
	mux.HandleFunc("/big.bin", func(w http.ResponseWriter, r *http.Request) {
		serveBigDownload(w)
	})
	mux.HandleFunc("/capture", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, capturePage)
	})
	mux.HandleFunc("/pip", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, pipPage)
	})
	mux.HandleFunc("/session/", sessionPage)
	mux.HandleFunc("/cross-origin-frame", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, crossOriginFramePage)
	})
	mux.HandleFunc("POST /echo", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		fmt.Fprintf(w, "echo:%s", b)
	})
	usePlugins(mux)
	useBench(mux)
	useSchemeStreams(mux)
	if err := mygo.Protocol.Handle("app", mux); err != nil {
		panic(err)
	}
	// Another scheme, so another origin than app:// (TestSchemeCORS).
	assets := http.NewServeMux()
	assets.HandleFunc("GET /data", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Count", "3")
		io.WriteString(w, "asset data")
	})
	assets.HandleFunc("POST /data", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		fmt.Fprintf(w, "posted:%s", b)
	})
	// An iframe's document of another host, which loads its script and
	// fetches through the scheme (TestSchemeCrossOriginFrame).
	assets.HandleFunc("GET /frame.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, `<!doctype html><script>parent.postMessage("inline", "*")</script><script src="/frame.js" onerror="parent.postMessage('no script', '*')"></script>`)
	})
	assets.HandleFunc("GET /frame.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		io.WriteString(w, `fetch("/data").then(r => r.text()).then(t => parent.postMessage("script, " + t, "*"), e => parent.postMessage("fetch failed: " + e, "*"))`)
	})
	if err := mygo.Protocol.Handle("assets", assets); err != nil {
		panic(err)
	}
	mygo.App.OnWindowAllClosed(func() {})
	// A window requested from a goroutine before Run waits for the app to
	// be ready (TestEarlyWindow).
	go func() {
		earlyWindow <- mygo.NewWindow(mygo.WindowOptions{Hidden: true, Title: "early", Page: firstPages()})
	}()
	code := 1
	mygo.App.WhenReady(func() {
		go func() {
			warmUp()
			code = m.Run()
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(code)
}

func warmUp() {
	start := time.Now()
	w := mygo.NewWindow(mygo.WindowOptions{Hidden: true, Title: "warm-up", Page: firstPages()})
	defer w.Destroy()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if _, err := w.Page().EvalContext(ctx, "1"); err != nil {
		fmt.Printf("e2e: the webview did not start in %v: %v\n", time.Since(start).Round(time.Millisecond), err)
	} else if d := time.Since(start); d > 3*time.Second {
		fmt.Printf("e2e: the webview took %v to start\n", d.Round(time.Millisecond))
	}
}

func firstPages() mygo.PageOptions {
	var o mygo.PageOptions
	if os.Getenv("MYGO_E2E_UNTHROTTLED") != "" {
		o.BackgroundThrottling = mygo.ThrottlingOff
	}
	if os.Getenv("MYGO_E2E_AUTOPLAY") != "" {
		o.Autoplay = mygo.AutoplayAllow
	}
	return o
}

func quitDuringDialog() {
	mygo.App.WhenReady(func() {
		go func() {
			res, err := mygo.Dialog.Message(mygo.MessageOptions{Message: "Quitting soon", Buttons: []string{"OK", "Cancel"}})
			fmt.Printf("dialog: %d %v\n", res.Button, err)
		}()
		go func() {
			time.Sleep(500 * time.Millisecond)
			mygo.App.Quit()
		}()
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("run returned")
}

func TestQuitDuringDialog(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), "MYGO_E2E_QUIT_DURING_DIALOG=1")
	var out strings.Builder
	cmd.Stdout = &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil || !strings.Contains(out.String(), "run returned") {
			t.Errorf("exit: %v, output %q", err, out.String())
		}
		// The dialog was dismissed with its cancel button.
		if strings.Contains(out.String(), "dialog:") && !strings.Contains(out.String(), "dialog: 1 <nil>") {
			t.Errorf("dialog result: %q", out.String())
		}
	case <-time.After(10 * time.Second):
		cmd.Process.Kill()
		t.Fatalf("the app did not quit while a dialog was open; output %q", out.String())
	}
}

var beforeRunCalls = []struct {
	name string
	call func()
}{
	{"Clipboard.ReadText", func() { mygo.Clipboard.ReadText() }},
	{"Theme.IsDark", func() { mygo.Theme.IsDark() }},
	{"Theme.Preferences", func() { mygo.Theme.Preferences() }},
	{"Dialog.Message", func() { mygo.Dialog.Message(mygo.MessageOptions{Message: "Too early"}) }},
	{"NewTray", func() { mygo.NewTray(mygo.TrayOptions{}) }},
}

func beforeRun(source mygo.ThemeSource) {
	mygo.Theme.SetSource(source)
	clicked := make(chan struct{}, 1)
	mygo.App.Dock.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: "New Window", Click: func(*mygo.MenuItem, *mygo.Window) { clicked <- struct{}{} }},
	}))
	fmt.Println("locale:", mygo.App.Locale() != "")
	// Asked before the first window, which may then show native UI.
	fmt.Println("webview:", mygo.WebViewAvailable())
	mygo.Power.IsOnBattery()
	styled := gtkCSSBeforeRun()
	for _, c := range beforeRunCalls {
		func() {
			defer func() { fmt.Printf("%s: %v\n", c.name, recover()) }()
			c.call()
		}()
	}
	mygo.App.WhenReady(func() {
		fmt.Println("dark:", mygo.Theme.IsDark())
		fmt.Println("gtk css:", styled())
		go func() {
			defer mygo.App.Quit()
			titles, ok := dockMenu(0)
			if !ok {
				return
			}
			select {
			case <-clicked:
				fmt.Printf("dock menu: %q clicked\n", titles)
			case <-time.After(3 * time.Second):
				fmt.Printf("dock menu: %q\n", titles)
			}
		}()
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func TestBeforeRun(t *testing.T) {
	for _, source := range []mygo.ThemeSource{mygo.ThemeDark, mygo.ThemeLight} {
		ctx, cancel := context.WithTimeout(t.Context(), wait.Guard)
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^$")
		cmd.Env = append(os.Environ(), "MYGO_E2E_BEFORE_RUN="+string(source))
		b, err := cmd.CombinedOutput()
		cancel()
		out := string(b)
		if err != nil {
			t.Errorf("%s: %v:\n%s", source, err, out)
			continue
		}
		wants := []string{"locale: true\n", "webview: true\n", fmt.Sprintf("dark: %v\n", source == mygo.ThemeDark), "gtk css: true\n"}
		for _, c := range beforeRunCalls {
			wants = append(wants, c.name+": mygo: "+c.name+" called before ")
		}
		if runtime.GOOS == "darwin" {
			wants = append(wants, `dock menu: ["New Window"] clicked`)
		}
		for _, want := range wants {
			if !strings.Contains(out, want) {
				t.Errorf("%s: no %q in the output:\n%s", source, want, out)
			}
		}
	}
}

func TestIframeCannotCall(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Hidden: true})
	forged := `{"t":"call","id":1,"k":"x","m":"Probe.Touch","a":[]}`
	frame := `<script>
const h = window.webkit && webkit.messageHandlers && webkit.messageHandlers.mygo;
if (h) h.postMessage(` + "`" + forged + "`" + `);
parent.postMessage(h ? "posted" : "no handler", "*");
</script>`
	src, _ := json.Marshal(frame)
	w.Page().LoadHTML(`<p>main</p><script>
addEventListener("message", (e) => { window.frameResult = e.data });
const f = document.createElement("iframe");
f.src = "data:text/html," + encodeURIComponent(`+string(src)+`);
document.body.append(f);
</script>`, "app://localhost/")
	waitFor(t, w, "window.frameResult")
	result, _ := mygo.EvalAs[string](w.Page(), "window.frameResult")
	if result != "posted" {
		t.Skipf("the iframe had no message handler (%q)", result)
	}
	time.Sleep(200 * time.Millisecond)
	if n := probe.n.Load(); n != 0 {
		t.Fatalf("a call forged by an iframe ran %d times", n)
	}
	if _, err := w.Page().Eval("mygo.call('Probe.Touch')"); err != nil || probe.n.Load() != 1 {
		t.Errorf("the page's own call: %v, count %d", err, probe.n.Load())
	}
	probe.n.Store(0)
}

func TestPopupMenu(t *testing.T) {
	if _, ok := dismissPopups(); !ok {
		t.Skip("popup automation not available on this platform")
	}
	clicks := make(chan *mygo.Window, 1)
	menu := mygo.NewMenu([]*mygo.MenuItem{{Label: "One", Click: func(_ *mygo.MenuItem, win *mygo.Window) {
		clicks <- win
	}}, {Label: "Two"}})
	popup := func(show func()) (shown int) {
		t.Helper()
		done := make(chan struct{})
		go func() { show(); close(done) }()
		time.Sleep(300 * time.Millisecond)
		shown, _ = dismissPopups()
		select {
		case <-done:
		case <-time.After(wait.Guard):
			t.Fatal("the popup did not return")
		}
		return shown
	}
	// Without a window GTK cannot place the menu: it must not block.
	if n := popup(func() { menu.Popup(nil) }); n != 0 {
		t.Errorf("popup without a window: %d menus shown", n)
	}
	w := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200})
	w.Page().LoadHTML("<p>menu</p>", "")
	waitFor(t, w, "document.readyState === 'complete'")
	if n := popup(func() { menu.PopupAt(w, 20, 20) }); n != 1 {
		t.Errorf("PopupAt: %d menus shown", n)
	}
	if runtime.GOOS != "linux" {
		return
	}
	done := make(chan struct{})
	go func() { menu.PopupAt(w, 20, 20); close(done) }()
	t.Cleanup(func() { dismissPopups() })
	eventually(t, "the context menu", func() bool {
		menus, _ := popupMenus()
		return len(menus) == 1
	})
	if !choosePopupItem("One") {
		t.Fatal("the context menu has no item One")
	}
	select {
	case got := <-clicks:
		if got != w {
			t.Errorf("context menu window = %v, want window %d", got, w.ID())
		}
	case <-time.After(wait.Guard):
		t.Fatal("the context menu click was not delivered")
	}
	select {
	case <-done:
	case <-time.After(wait.Guard):
		t.Fatal("the context menu did not return after choosing an item")
	}
}

var (
	earlyWindow  = make(chan *mygo.Window, 1)
	earlyChecked atomic.Bool
)

func TestEarlyWindow(t *testing.T) {
	// The window is requested once per process, before Run.
	if earlyChecked.Swap(true) {
		t.Skip("the window requested before Run was checked in the first run")
	}
	select {
	case w := <-earlyWindow:
		defer w.Destroy()
		if w.Title() != "early" {
			t.Errorf("title = %q", w.Title())
		}
	case <-time.After(wait.Guard):
		t.Fatal("the window requested before Run was not created")
	}
}

func waitFor(t testing.TB, w *mygo.Window, expr string) {
	t.Helper()
	waitForPage(t, w.Page(), expr)
}

func waitForPage(t testing.TB, p *mygo.Page, expr string) {
	t.Helper()
	check := "!!(" + expr + ")"
	start := time.Now()
	first, cancel := context.WithTimeout(t.Context(), wait.Guard)
	v, err := p.EvalContext(first, check)
	late := err != nil && first.Err() != nil
	cancel()
	answered := time.Since(start)
	if late {
		t.Fatalf("waiting for %s: the page did not answer in %v: %v; %s", expr, answered.Round(time.Millisecond), err, pageState(p))
	}
	ctx := wait.Context(t)
	for v != true {
		select {
		case <-ctx.Done():
			msg := fmt.Sprintf("%s never became true, %v after the page first answered (in %v)", expr, wait.Guard, answered.Round(time.Millisecond))
			if err != nil {
				msg += "; the last check failed: " + err.Error()
			}
			t.Fatalf("%s; %s", msg, pageState(p))
		case <-time.After(20 * time.Millisecond):
		}
		v, err = p.EvalContext(ctx, check)
	}
}

func pageState(p *mygo.Page) string {
	s := fmt.Sprintf("the webview is at %q (loading: %v)", p.URL(), p.IsLoading())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	v, err := p.EvalContext(ctx, "[location.href, document.title, document.readyState]")
	if err != nil {
		return s + ", and the page did not answer: " + err.Error()
	}
	a, _ := v.([]any)
	if len(a) != 3 {
		return fmt.Sprintf("%s, and the page answered %v", s, v)
	}
	return fmt.Sprintf("%s; location.href %q, document.title %q, document.readyState %q", s, a[0], a[1], a[2])
}

func newWindow(t *testing.T, opts mygo.WindowOptions) *mygo.Window {
	t.Helper()
	// Registered first, it runs last, with the test's own cleanups and
	// this window's Destroy done.
	check := watchLeftBehind()
	t.Cleanup(func() { check(t.Errorf) })
	w := mygo.NewWindow(opts)
	t.Cleanup(w.Destroy)
	return w
}

func TestIPCAndProtocol(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Title: "IPC", Width: 400, Height: 300})
	var dom atomic.Bool
	w.Page().OnDOMReady(func() { dom.Store(true) })
	if err := w.Page().LoadURL("app://localhost/"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, "window.run")
	got, err := mygo.EvalAs[[]any](w.Page(), "run()")
	if err != nil {
		t.Fatal(err)
	}
	want := "[Hello, e2e! 2.5 CallError:division by zero true 200:echo:ping]"
	if fmt.Sprint(got) != want {
		t.Errorf("results = %v, want %v", got, want)
	}
	if !dom.Load() {
		t.Error("OnDOMReady not called")
	}
	for i := 1; i <= 3; i++ {
		if err := ticked.Emit(w, Tick{N: i}); err != nil {
			t.Fatal(err)
		}
	}
	waitFor(t, w, "results.includes('tick3')")
	ticks, _ := mygo.EvalAs[string](w.Page(), "results.filter(r => String(r).startsWith('tick')).join(',')")
	if ticks != "tick1,tick2,tick3" {
		t.Errorf("events arrived as %q", ticks)
	}
	if title := w.Title(); title != "E2E" {
		t.Errorf("window title should follow the page, got %q", title)
	}
	if u := w.Page().URL(); u != "app://localhost/" {
		t.Errorf("URL = %q", u)
	}
}

func TestUserAgentSuffix(t *testing.T) {
	const suffix = "MyApp/1.2"
	check := func(name, want string, opts mygo.PageOptions) {
		t.Helper()
		opts.UserAgentSuffix = " " + suffix + " "
		w := newWindow(t, mygo.WindowOptions{Hidden: true, URL: "app://localhost/", Page: opts})
		waitFor(t, w, "document.readyState === 'complete'")
		ua, err := mygo.EvalAs[string](w.Page(), "navigator.userAgent")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !strings.HasSuffix(ua, " "+suffix) {
			t.Errorf("%s: navigator.userAgent = %q, want the suffix %q", name, ua, suffix)
		}
		if want != "" && ua != want {
			t.Errorf("%s: navigator.userAgent = %q, want %q", name, ua, want)
		}
		if got := w.Page().UserAgent(); !strings.HasSuffix(got, " "+suffix) {
			t.Errorf("%s: Page.UserAgent() = %q, want the suffix %q", name, got, suffix)
		}
	}
	check("default user agent", "", mygo.PageOptions{})
	check("UserAgent", "MyAgent/2 "+suffix, mygo.PageOptions{UserAgent: "MyAgent/2"})
}

func TestChannels(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Hidden: true})
	if err := w.Page().LoadURL("app://localhost/"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, "window.run")
	start := time.Now()
	got, err := mygo.EvalAs[string](w.Page(), `(async () => {
		const ch = mygo.channel();
		const done = mygo.call("Streams.Count", 100000, ch);
		let n = 0, sum = 0;
		for await (const v of ch) {
			if (v !== n++) throw new Error("out of order: " + v);
			sum += v;
		}
		await done;
		return n + ":" + sum;
	})()`)
	if err != nil || got != "100000:4999950000" {
		t.Fatalf("streamed %q, %v", got, err)
	}
	t.Logf("100000 values in %v", time.Since(start))

	// Leaving the loop stops the method: Send fails, the context is canceled.
	got, err = mygo.EvalAs[string](w.Page(), `(async () => {
		const ch = mygo.channel();
		const done = mygo.call("Streams.Forever", ch);
		for await (const v of ch) if (v === 50000) break;
		return await done.then(() => "resolved", (e) => e.message);
	})()`)
	if err != nil || got != mygo.ErrChannelClosed.Error() {
		t.Errorf("stopped stream: %q, %v", got, err)
	}
	select {
	case err := <-streams.stopped:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("context of the stopped call: %v", err)
		}
	case <-time.After(wait.Guard):
		t.Fatal("the method did not stop")
	}
}

func TestReloadLoadHTML(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Hidden: true})
	reloads := []struct {
		name   string
		reload func()
	}{
		{"Reload", w.Page().Reload},
		{"location.reload()", func() { w.Page().Eval("setTimeout(() => location.reload())") }},
	}
	for _, base := range []string{"", "about:blank", "app://localhost/"} {
		w.Page().LoadHTML(fmt.Sprintf("<p id=html data-base=%q>html</p>", base), base)
		shown := fmt.Sprintf("document.getElementById('html')?.dataset.base === %q", base)
		for _, r := range reloads {
			t.Logf("base URL %q, %s", base, r.name)
			waitFor(t, w, shown)
			if _, err := w.Page().Eval("window.before = true"); err != nil {
				t.Fatal(err)
			}
			r.reload()
			waitFor(t, w, "!window.before && "+shown)
		}
	}
}

func TestEvalForms(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Hidden: true})
	w.Page().LoadHTML("<p>eval</p>", "")
	waitFor(t, w, "document.querySelector('p')")
	cases := []struct{ code, want string }{
		{"1 + 1", "2"},
		{"document.querySelector('p').textContent;", "eval"},
		{"const xs = [1, 2]; return xs.map(x => x * 3)", "[3 6]"},
		{"new Promise(r => setTimeout(() => r({ok: true}), 10))", "map[ok:true]"},
		{"undefined", "<nil>"},
	}
	for _, c := range cases {
		v, err := w.Page().Eval(c.code)
		if err != nil || fmt.Sprint(v) != c.want {
			t.Errorf("Eval(%q) = %v, %v; want %s", c.code, v, err, c.want)
		}
	}
	var evalErr *mygo.EvalError
	if _, err := w.Page().Eval("throw new Error('boom')"); !errors.As(err, &evalErr) || evalErr.Message != "boom" {
		t.Errorf("Eval(throw) = %v", err)
	}
}

func TestThemePreferencesReachThePage(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Hidden: true})
	w.Page().LoadHTML("<p>preferences</p>", "")
	read := func(name string) string {
		t.Helper()
		v, err := mygo.EvalAs[string](w.Page(), `getComputedStyle(document.documentElement).getPropertyValue("`+name+`").trim()`)
		if err != nil {
			t.Fatalf("reading %s: %v; %s", name, err, pageState(w.Page()))
		}
		return v
	}
	waitFor(t, w, `getComputedStyle(document.documentElement).getPropertyValue("--mygo-text-scale").trim()`)
	p := mygo.Theme.Preferences()
	if got, want := read("--mygo-text-scale"), fmt.Sprint(p.TextScale); got != want {
		t.Errorf("--mygo-text-scale = %q, want %q", got, want)
	}
	want, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := mygo.EvalAs[string](w.Page(), `JSON.stringify(window.mygo.preferences)`)
	if err != nil || got != string(want) {
		t.Errorf("mygo.preferences = %s, %v, want %s", got, err, want)
	}
	accent := ""
	if a := p.Accent; a.A != 0 {
		accent = fmt.Sprintf("#%02x%02x%02x", a.R, a.G, a.B)
	}
	if got := read("--mygo-accent"); got != accent {
		t.Errorf("--mygo-accent = %q, want %q", got, accent)
	}
}

func TestVibrancy(t *testing.T) {
	for _, material := range []mygo.Vibrancy{mygo.VibrancySidebar, mygo.VibrancyMica, "no-such-material"} {
		w := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200, Vibrancy: material, Transparent: true})
		w.Page().LoadHTML("<p>vibrancy</p>", "")
		waitFor(t, w, "document.readyState === 'complete'")
		if attached, ok := webViewAttached(w); ok && !attached {
			t.Errorf("vibrancy %q: the page is not in the window", material)
		}
	}
}

func TestVibrancyWindowControls(t *testing.T) {
	prev := mygo.App.Menu()
	defer mygo.App.SetMenu(prev)
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{{Label: "App", Submenu: []*mygo.MenuItem{{Label: "Item"}}}}))
	// Transparency also selects the no-redirection path on Windows 10. Ask for
	// the material alone so the check below tests whether backdrops are supported.
	opts := mygo.WindowOptions{X: 40, Y: 40, Width: 360, Height: 200, TitleBarStyle: mygo.TitleBarHidden,
		Vibrancy: mygo.VibrancyMica}
	a := newWindow(t, opts)
	opts.X = 440
	b := newWindow(t, opts)
	noRedirect, _, ok := composition(a)
	if !ok {
		t.Skip("only Windows windows have redirection bitmaps")
	}
	if !noRedirect {
		t.Skip("no system backdrops before Windows 11 22H2, or no DirectComposition")
	}
	composed := func(when string) {
		t.Helper()
		for _, w := range []*mygo.Window{a, b} {
			eventually(t, "the window controls through DirectComposition "+when, func() bool {
				_, composed, _ := composition(w)
				return composed
			})
		}
	}
	composed("in new windows")
	if names, _ := titleButtons(a); fmt.Sprint(names) != "[minimize maximize close]" {
		t.Errorf("the window controls are %q", names)
	}

	// What the user sees: the close button red under the pointer, as in a
	// window without a material, unless the screen cannot be read.
	red := func(w *mygo.Window) bool {
		r, g, bl, _ := titleButtonColor(w, "close")
		return r == 0xC4 && g == 0x2B && bl == 0x1C || r == 0xE8 && g == 0x11 && bl == 0x23
	}
	plain := newWindow(t, mygo.WindowOptions{X: 40, Y: 280, Width: 360, Height: 200, TitleBarStyle: mygo.TitleBarHidden})
	readable := false
	for deadline := time.Now().Add(3 * time.Second); !readable && time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		readable = red(plain)
	}
	if readable {
		eventually(t, "the close button red under the pointer, through DirectComposition", func() bool { return red(b) })
	} else {
		t.Log("the screen does not show the close button of a window without a material: not comparing")
	}

	if loseComposition(false) {
		composed("after their device failed")
	}
	if loseComposition(true) {
		composed("after the GPU device was removed")
	}

	w := newWindow(t, mygo.WindowOptions{X: 440, Y: 280, Width: 360, Height: 200, Vibrancy: mygo.VibrancyMica})
	if shown, _ := menuBarShown(w); shown {
		t.Error("a window with a material has a menu bar, which would not show")
	}
	w.Focus()
	time.Sleep(200 * time.Millisecond)
	if openMenus(w, 0) {
		var menus [][]string
		eventually(t, "Alt to open the menus in a popup", func() bool {
			menus, _ = popupMenus()
			return len(menus) > 0
		})
		if fmt.Sprint(menus) != "[[App]]" {
			t.Errorf("Alt opened %q, want the menus of the bar", menus)
		}
		closeMenus()
		eventually(t, "the menus to close", func() bool { menus, _ = popupMenus(); return len(menus) == 0 })
	}
}

func TestFullScreenToolbar(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200, TitleBarStyle: mygo.TitleBarHiddenInset})
	hides, ok := fullScreenHidesToolbar(w)
	if !ok {
		t.Skip("only macOS windows have a toolbar")
	}
	if !hides {
		t.Error("the toolbar of an inset title bar stays in full screen")
	}
}

func TestTrafficLightPosition(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 240, TitleBarStyle: mygo.TitleBarHidden,
		TrafficLightPosition: &mygo.Point{X: 18, Y: 19}})
	if _, _, ok := trafficLights(w); !ok {
		t.Skip("only macOS windows have traffic lights")
	}
	placed := func(when string) {
		t.Helper()
		eventually(t, "the close button at (18, 19) "+when, func() bool {
			x, y, _ := trafficLights(w)
			return x == 18 && y == 19
		})
	}
	placed("in a new window")
	w.Page().LoadHTML("<title>Traffic lights</title>", "")
	eventually(t, "the page's title", func() bool { return w.Title() == "Traffic lights" })
	placed("once the window takes the page's title")
	// The title bar leaves as much room below the lights as above them, and
	// the page hears where they end.
	v, _ := mygo.EvalAs[[]float64](w.Page(), `(() => {
		const s = getComputedStyle(document.documentElement);
		return ["height", "controls-bottom"].map((k) => parseFloat(s.getPropertyValue("--mygo-titlebar-" + k)) || 0);
	})()`)
	if len(v) != 2 || v[1] == 0 || v[1] != v[0]-19 {
		t.Errorf("title bar height and controls bottom %v, want the lights to end 19 above its bottom", v)
	}
	defer mygo.Theme.SetSource(mygo.Theme.Source())
	if mygo.Theme.IsDark() {
		mygo.Theme.SetSource(mygo.ThemeLight)
	} else {
		mygo.Theme.SetSource(mygo.ThemeDark)
	}
	placed("after the appearance changed")
	setWindowAppearance(w, !mygo.Theme.IsDark())
	placed("after the window took an appearance of its own")
}

func TestFramelessResizeEdges(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Frameless: true, X: 60, Y: 60, Width: 320, Height: 240})
	if _, ok := resizeCursor(w); !ok {
		t.Skip("frameless windows keep native resize borders on this platform")
	}
	w.Page().LoadHTML(`<body style="margin:0;height:100vh" onmousedown="window.pressed=(window.pressed||0)+1"></body>`, "")
	waitFor(t, w, "document.readyState === 'complete'")
	cursor := func(want string) {
		t.Helper()
		eventually(t, fmt.Sprintf("the cursor %q", want), func() bool { c, _ := resizeCursor(w); return c == want })
	}
	// Window managers grab the pointer a moment after the press.
	drag := func(x, y int) {
		pressButton(true)
		time.Sleep(100 * time.Millisecond)
		movePointer(x, y)
		time.Sleep(100 * time.Millisecond)
		pressButton(false)
	}

	b := w.Bounds()
	if !movePointer(b.X+b.Width-2, b.Y+b.Height/2) {
		t.Skip("moving the pointer needs an X server")
	}
	cursor("e-resize")
	drag(b.X+b.Width+58, b.Y+b.Height/2)
	eventually(t, "the right edge to follow the pointer", func() bool { return w.Bounds().Width == b.Width+60 })

	// Corners reach further along the edges.
	b = w.Bounds()
	movePointer(b.X+b.Width-10, b.Y+b.Height-2)
	cursor("se-resize")
	drag(b.X+b.Width-40, b.Y+b.Height-22)
	eventually(t, "the corner to follow the pointer", func() bool {
		r := w.Bounds()
		return r.Width == b.Width-30 && r.Height == b.Height-20
	})

	// Elsewhere the page gets the mouse and shows its own cursor; it saw
	// none of the presses on the edges.
	movePointer(b.X+100, b.Y+100)
	cursor("")
	pressButton(true)
	pressButton(false)
	waitFor(t, w, "window.pressed === 1")
}

func TestCaptionlessContentSize(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("only Windows keeps borders around the page of a window without a caption")
	}
	for name, opts := range map[string]mygo.WindowOptions{
		"frameless":          {Frameless: true},
		"fixed frameless":    {Frameless: true, DisableResize: true},
		"hidden title bar":   {TitleBarStyle: mygo.TitleBarHidden},
		"fixed hidden title": {TitleBarStyle: mygo.TitleBarHidden, DisableResize: true},
	} {
		t.Run(name, func(t *testing.T) {
			opts.Width, opts.Height, opts.UseContentSize = 400, 300, true
			w := newWindow(t, opts)
			if width, height := w.ContentSize(); width != 400 || height != 300 {
				t.Errorf("new window: content size = %dx%d, want 400x300", width, height)
			}
			want := mygo.Rectangle{X: 200, Y: 180, Width: 360, Height: 240}
			w.SetContentBounds(want)
			eventually(t, "the content where it was put", func() bool { return w.ContentBounds() == want })
			w.SetContentSize(420, 280)
			if width, height := w.ContentSize(); width != 420 || height != 280 {
				t.Errorf("SetContentSize: content size = %dx%d, want 420x280", width, height)
			}
		})
	}
}

func TestDockedDevTools(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Title: "DevTools", Width: 800, Height: 600, Page: mygo.PageOptions{DevTools: mygo.DevToolsEnabled}})
	w.Page().LoadHTML("<p>inspect me</p>", "")
	waitFor(t, w, "document.readyState === 'complete'")
	if !dockDevTools(w) {
		t.Skip("docking the inspector is not automated here")
	}
	defer w.Page().CloseDevTools()
	eventually(t, "the inspector to open", w.Page().IsDevToolsOpened)
	// Docked anywhere else in the window, it breaks the title bar.
	if place := dockedDevToolsPlace(w); place != "content" {
		t.Errorf("docked inspector place = %q, want %q", place, "content")
	}
}

func TestMinimizedWindowIsVisible(t *testing.T) {
	if runtime.GOOS == "linux" {
		t.Skip("Xvfb has no window manager to minimize windows")
	}
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300})
	w.Minimize()
	eventually(t, "the window minimized", w.IsMinimized)
	if !w.IsVisible() {
		t.Error("a minimized window is not visible")
	}
	w.Hide()
	if w.IsVisible() {
		t.Error("Hide left a minimized window visible")
	}
	w.Show()
	eventually(t, "the window shown again", w.IsVisible)
	w.Restore()
	eventually(t, "the window restored", func() bool { return !w.IsMinimized() && w.IsVisible() })
}

func TestWindowGeometryAndState(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 500, Height: 400, X: 100, Y: 120})
	b := w.Bounds()
	if b.Width != 500 || b.Height != 400 || b.X != 100 || b.Y != 120 {
		t.Errorf("bounds = %+v", b)
	}
	w.SetBounds(mygo.Rectangle{X: 150, Y: 160, Width: 420, Height: 320})
	if b := w.Bounds(); b != (mygo.Rectangle{X: 150, Y: 160, Width: 420, Height: 320}) {
		t.Errorf("SetBounds -> %+v", b)
	}
	cw, ch := w.ContentSize()
	widthOK := cw == 420
	if runtime.GOOS != "darwin" {
		widthOK = cw > 380 && cw <= 420 // the bounds include the borders
	}
	if !widthOK || ch > 320 || (runtime.GOOS != "linux" && ch == 320) {
		t.Errorf("content size = %dx%d, expected the title bar to be excluded", cw, ch)
	}
	w.SetTitle("Renamed")
	if w.Title() != "Renamed" {
		t.Errorf("title = %q", w.Title())
	}
	if !w.IsVisible() {
		t.Error("window should be visible")
	}
	w.Hide()
	if w.IsVisible() {
		t.Error("Hide")
	}
	w.Show()
	w.SetAlwaysOnTop(true)
	if !w.IsAlwaysOnTop() {
		t.Error("SetAlwaysOnTop")
	}
	w.SetOpacity(0.5)
	if o := w.Opacity(); o < 0.49 || o > 0.51 {
		t.Errorf("opacity = %v", o)
	}
	w.Page().SetZoomFactor(1.5)
	if z := w.Page().ZoomFactor(); z != 1.5 {
		t.Errorf("zoom = %v", z)
	}
}

func TestPageProcessID(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200})
	w.Page().LoadHTML(`<p>process</p>`, "")
	waitFor(t, w, "document.readyState === 'complete'")
	pid := w.Page().ProcessID()
	if runtime.GOOS == "linux" {
		if pid != 0 {
			t.Errorf("ProcessID = %d on Linux, want 0", pid)
		}
		return
	}
	if pid <= 0 || pid == os.Getpid() {
		t.Errorf("ProcessID = %d, want another process than the app's (%d)", pid, os.Getpid())
	}
}

const gpuPage = `<canvas id=c width=64 height=64></canvas><script>
const g = c.getContext('2d'); g.fillStyle = 'red'; g.fillRect(0, 0, 64, 64);
const gl = document.createElement('canvas').getContext('webgl'); if (gl) gl.clear(gl.COLOR_BUFFER_BIT);
const n = 8000, wav = new Uint8Array(44 + n).fill(128), v = new DataView(wav.buffer);
const tag = (at, s) => [...s].forEach((ch, i) => v.setUint8(at + i, ch.charCodeAt(0)));
tag(0, 'RIFF'); v.setUint32(4, 36 + n, true); tag(8, 'WAVEfmt '); v.setUint32(16, 16, true);
v.setUint16(20, 1, true); v.setUint16(22, 1, true); v.setUint32(24, 8000, true); v.setUint32(28, 8000, true);
v.setUint16(32, 1, true); v.setUint16(34, 8, true); tag(36, 'data'); v.setUint32(40, n, true);
const a = new Audio(URL.createObjectURL(new Blob([wav], {type: 'audio/wav'}))); a.load(); document.body.append(a);
</script>`

func TestPageGPUProcessID(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200})
	w.Page().LoadHTML(gpuPage, "")
	waitFor(t, w, "document.readyState === 'complete'")
	if runtime.GOOS == "linux" {
		if pid := w.Page().GPUProcessID(); pid != 0 {
			t.Errorf("GPUProcessID = %d on Linux, want 0", pid)
		}
		return
	}
	var pid int
	wait.Until(t, "a GPU process", func() bool { pid = w.Page().GPUProcessID(); return pid != 0 })
	if pid < 0 || pid == os.Getpid() || pid == w.Page().ProcessID() {
		t.Errorf("GPUProcessID = %d, want another process than the app's (%d) and ProcessID's (%d)", pid, os.Getpid(), w.Page().ProcessID())
	}
	switch runtime.GOOS {
	case "darwin":
		out, err := exec.Command("ps", "-o", "comm=", "-p", strconv.Itoa(pid)).Output()
		if err != nil || !strings.Contains(string(out), "com.apple.WebKit.GPU") {
			t.Errorf("GPUProcessID %d is %q (%v), want com.apple.WebKit.GPU", pid, strings.TrimSpace(string(out)), err)
		}
	case "windows":
		if procs := webViewProcesses(); !slices.Contains(procs, pid) {
			t.Errorf("GPUProcessID %d is none of WebView2's processes %v", pid, procs)
		}
	}
}

func TestContentBounds(t *testing.T) {
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{{Label: "App", Submenu: []*mygo.MenuItem{{Label: "Item"}}}}))
	defer mygo.App.SetMenu(nil)
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300, X: 120, Y: 140})
	w.Page().LoadHTML(`<body style="margin:0;height:100vh" onmousedown="window.at=[event.clientX,event.clientY]"></body>`, "")
	waitFor(t, w, "document.readyState === 'complete'")
	check := func(what string) {
		t.Helper()
		b, c := w.Bounds(), w.ContentBounds()
		if c.X < b.X || c.Y < b.Y || c.X+c.Width > b.X+b.Width || c.Y+c.Height > b.Y+b.Height {
			t.Fatalf("%s: content %+v not inside the window %+v", what, c, b)
		}
		page := func() [2]int {
			got, _ := mygo.EvalAs[[2]int](w.Page(), "[innerWidth, innerHeight]")
			return got
		}
		eventually(t, what+": the page as large as the content", func() bool { return page() == [2]int{c.Width, c.Height} })
		// A press at the content's top-left corner lands there in the page.
		if !movePointer(c.X+3, c.Y+2) {
			return
		}
		pressButton(true)
		pressButton(false)
		waitFor(t, w, "window.at")
		if at, _ := mygo.EvalAs[[2]int](w.Page(), "window.at"); at != [2]int{3, 2} {
			t.Errorf("%s: a press at the content's (3, 2), content %+v in the window %+v, reached the page at %v", what, c, b, at)
		}
		w.Page().Eval("window.at = undefined")
	}
	check("a new window")
	want := mygo.Rectangle{X: 200, Y: 180, Width: 360, Height: 240}
	w.SetContentBounds(want)
	eventually(t, "the content where it was put", func() bool { return w.ContentBounds() == want })
	check("after SetContentBounds")
}

func TestResizeFixedWindow(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 500, Height: 400, UseContentSize: true, DisableResize: true})
	w.Page().LoadHTML("<p>fixed</p>", "")
	for _, size := range [][2]int{{360, 240}, {540, 420}} {
		w.SetContentSize(size[0], size[1])
		eventually(t, fmt.Sprintf("a %dx%d page", size[0], size[1]), func() bool {
			got, _ := mygo.EvalAs[[2]int](w.Page(), "[innerWidth, innerHeight]")
			return got == size
		})
	}
	if w.IsResizable() {
		t.Error("the window became resizable")
	}
}

func TestStrictCSP(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200})
	w.Page().LoadHTML(`<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'nonce-e2e'">
<script nonce="e2e">
window.results = [];
(async () => {
  results.push(await mygo.call("Greeter.Greet", "csp"));
  const values = [];
  await mygo.call("Streams.Count", 3, mygo.channel((v) => values.push(v)));
  results.push(values.join(","));
})().catch((e) => results.push("error: " + e.message));
</script>`, "")
	waitFor(t, w, "window.results && results.length === 2")
	got, err := mygo.EvalAs[[]string](w.Page(), "results")
	if err != nil || fmt.Sprint(got) != "[Hello, csp! 0,1,2]" {
		t.Errorf("results = %q, %v", got, err)
	}
}

func TestEmptyWindowMenu(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200})
	if _, supported := menuBarShown(w); !supported {
		t.Skip("the menu bar belongs to the application")
	}
	prev := mygo.App.Menu()
	defer mygo.App.SetMenu(prev)
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{{Label: "App", Submenu: []*mygo.MenuItem{{Label: "Item"}}}}))
	if shown, _ := menuBarShown(w); !shown {
		t.Fatal("the window has no menu bar of the application")
	}
	w.SetMenu(mygo.NewMenu(nil))
	if shown, _ := menuBarShown(w); shown {
		t.Error("an empty menu left the menu bar")
	}
	w.SetMenu(nil)
	if shown, _ := menuBarShown(w); !shown {
		t.Error("SetMenu(nil) did not bring back the menu bar of the application")
	}
}

func TestFullScreenMenuBar(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("the macOS menu bar belongs to the application")
	}
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300})
	prev := mygo.App.Menu()
	defer mygo.App.SetMenu(prev)
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{{Label: "App", Submenu: []*mygo.MenuItem{{Label: "Item"}}}}))
	if shown, _ := menuBarShown(w); !shown {
		t.Fatal("the window has no menu bar of the application")
	}
	width, height := w.ContentSize()
	var heard []string // the content sizes of OnResize, on the main thread
	w.OnResize(func() {
		width, height := w.ContentSize()
		heard = append(heard, fmt.Sprintf("%dx%d", width, height))
	})
	// Windows lays the window out at each step of SetFullScreen, which runs
	// on the main thread: the app hears of the last only.
	heardOnce := func(when string) {
		t.Helper()
		var got []string
		mygo.RunOnMain(func() { got, heard = heard, nil })
		width, height := w.ContentSize()
		want := fmt.Sprintf("%dx%d", width, height)
		if runtime.GOOS == "windows" && slices.ContainsFunc(got, func(s string) bool { return s != want }) {
			t.Errorf("%s, the app heard of the sizes %q, want %s only", when, got, want)
		}
	}

	w.SetFullScreen(true)
	for deadline := time.Now().Add(5 * time.Second); !w.IsFullScreen(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Skip("full screen needs a window manager, which Xvfb lacks")
		}
	}
	if shown, _ := menuBarShown(w); shown {
		t.Error("the menu bar shows in full screen")
	}
	eventually(t, "the page to fill the window in full screen", func() bool {
		_, h := w.Size()
		_, ch := w.ContentSize()
		return ch == h
	})
	heardOnce("entering full screen")
	w.Focus()
	time.Sleep(200 * time.Millisecond)
	if openMenus(w, 0) { // Windows: in a popup
		var menus [][]string
		eventually(t, "Alt to open the menus in full screen", func() bool {
			menus, _ = popupMenus()
			return len(menus) > 0
		})
		if fmt.Sprint(menus) != "[[App]]" {
			t.Errorf("Alt opened %q, want the menus of the bar", menus)
		}
		closeMenus()
		eventually(t, "the menus to close", func() bool { menus, _ = popupMenus(); return len(menus) == 0 })
	} else if during, after, ok := enterMenuBar(w, "Alt_L"); ok { // Linux: in the bar
		if !during {
			t.Error("Alt did not open the menus in full screen")
		}
		if after {
			t.Error("the menu bar still shows in full screen once its menus closed")
		}
	}

	w.SetFullScreen(false)
	eventually(t, "the window out of full screen", func() bool { return !w.IsFullScreen() })
	eventually(t, "the menu bar back after full screen", func() bool { shown, _ := menuBarShown(w); return shown })
	eventually(t, "the size from before full screen", func() bool {
		cw, ch := w.ContentSize()
		return cw == width && ch == height
	})
	heardOnce("leaving full screen")
}

func TestMenuBarAppearance(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300})
	prev := mygo.App.Menu()
	defer mygo.App.SetMenu(prev)
	mygo.App.SetMenu(mygo.NewMenu([]*mygo.MenuItem{{Label: "App", Submenu: []*mygo.MenuItem{{Label: "Item"}}}}))
	if _, _, supported := menuBarColors(w); !supported {
		t.Skip("the menu bar is not the window's to draw")
	}
	defer mygo.Theme.SetSource(mygo.Theme.Source())
	dark := func(c uint32) bool { return c&0xFF+c>>8&0xFF+c>>16&0xFF < 3*0x60 }
	for _, source := range []mygo.ThemeSource{mygo.ThemeDark, mygo.ThemeLight, mygo.ThemeDark} {
		mygo.Theme.SetSource(source)
		want := source == mygo.ThemeDark
		eventually(t, fmt.Sprintf("the menu bar and its line %s", source), func() bool {
			bar, line, _ := menuBarColors(w)
			return dark(bar) == want && dark(line) == want
		})
	}
}

func TestCenterThenResize(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300, X: 10, Y: 10})
	w.SetSize(380, 280)
	w.Center()
	w.SetSize(360, 260)
	eventually(t, "a centered window", func() bool {
		b := w.Bounds()
		return b.X > 60 && b.Y > 60 && b.Width == 360 && b.Height == 260
	})
}

func TestNewWindowBounds(t *testing.T) {
	steady := func(w *mygo.Window, what string, want mygo.Rectangle) {
		t.Helper()
		for end := time.Now().Add(200 * time.Millisecond); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
			if b := w.Bounds(); b != want {
				t.Fatalf("%s: bounds = %+v, want %+v", what, b, want)
			}
		}
	}
	for i := range 4 {
		want := mygo.Rectangle{X: 100 + 20*i, Y: 120 + 10*i, Width: 400, Height: 300}
		w := newWindow(t, mygo.WindowOptions{X: want.X, Y: want.Y, Width: want.Width, Height: want.Height})
		steady(w, fmt.Sprintf("window %d", i), want)
		w.Hide()
		steady(w, fmt.Sprintf("hidden window %d", i), want)
		w.Show()
		steady(w, fmt.Sprintf("window %d shown again", i), want)
	}
	w := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200})
	steady(w, "centered window", w.Bounds())
}

func TestWindowOnEveryDisplay(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows puts displays of different scales in one space of DIPs")
	}
	displays := mygo.Screen.Displays()
	for i, a := range displays {
		for j, b := range displays[i+1:] {
			p, q := a.Bounds, b.Bounds
			if max(p.X, q.X) < min(p.X+p.Width, q.X+q.Width) && max(p.Y, q.Y) < min(p.Y+p.Height, q.Y+q.Height) {
				t.Errorf("displays %d %+v and %d %+v overlap", i, a.Bounds, i+1+j, b.Bounds)
			}
		}
	}
	at := func(d mygo.Display, dx, dy int) mygo.Rectangle {
		return mygo.Rectangle{X: d.WorkArea.X + dx, Y: d.WorkArea.Y + dy, Width: min(400, d.WorkArea.Width-2*dx), Height: min(300, d.WorkArea.Height-2*dy)}
	}
	for i, d := range displays {
		want := at(d, 40, 30)
		w := newWindow(t, mygo.WindowOptions{X: want.X, Y: want.Y, Width: want.Width, Height: want.Height})
		if b := w.Bounds(); b != want {
			t.Errorf("a window created on display %d (scale %v): bounds %+v, want %+v", i, d.ScaleFactor, b, want)
		}
		if on := mygo.Screen.DisplayMatching(w.Bounds()); on.ID != d.ID {
			t.Errorf("a window created on display %d is on display %+v", i, on)
		}
		for j, e := range displays {
			want := at(e, 60, 50)
			w.SetBounds(want)
			var b mygo.Rectangle
			if !wait.Poll(func() bool { b = w.Bounds(); return b == want }) {
				t.Errorf("a window moved from display %d (scale %v) to %d (scale %v): bounds %+v, want %+v", i, d.ScaleFactor, j, e.ScaleFactor, b, want)
			}
			w.SetBounds(at(d, 40, 30))
		}
	}
}

func TestSmallFixedWindow(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300, UseContentSize: true, DisableResize: true})
	w.Page().LoadHTML("<p>small</p>", "")
	for _, size := range [][2]int{{300, 150}, {300, 100}, {280, 80}} {
		w.SetContentSize(size[0], size[1])
		page := func() [2]int {
			got, _ := mygo.EvalAs[[2]int](w.Page(), "[innerWidth, innerHeight]")
			return got
		}
		eventually(t, fmt.Sprintf("a %dx%d page", size[0], size[1]), func() bool { return page() == size })
		time.Sleep(300 * time.Millisecond) // and it stays so
		width, height := w.ContentSize()
		if got := page(); got != size || width != size[0] || height != size[1] {
			t.Errorf("asked for %v: the page is %v, the content size %dx%d", size, got, width, height)
		}
	}
}

func TestResizeBelowMinimum(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("GTK keeps windows within their minimum size")
	}
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300, MinWidth: 320, MinHeight: 240, UseContentSize: true})
	w.Page().LoadHTML("<p>minimum</p>", "")
	w.SetContentSize(200, 100)
	if width, height := w.ContentSize(); width != 320 || height != 240 {
		t.Errorf("content size = %dx%d, want the minimum", width, height)
	}
	eventually(t, "a 320x240 page", func() bool {
		got, _ := mygo.EvalAs[[2]int](w.Page(), "[innerWidth, innerHeight]")
		return got == [2]int{320, 240}
	})
	w.SetContentSize(320, 200) // the window already has the size GTK gives
	if width, height := w.ContentSize(); width != 320 || height != 240 {
		t.Errorf("content size = %dx%d, want the minimum", width, height)
	}
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	wait.Until(t, what, cond)
}

var windowStateRuns atomic.Int32

func TestWindowState(t *testing.T) {
	run := strconv.Itoa(int(windowStateRuns.Add(1)))
	mygo.App.SetPath(mygo.PathUserData, t.TempDir())
	defer mygo.App.SetPath(mygo.PathUserData, "")
	closeWindow := func(w *mygo.Window) {
		closed := make(chan struct{})
		w.OnClosed(func() { close(closed) })
		w.Close()
		<-closed
	}

	w := mygo.NewWindow(mygo.WindowOptions{StateKey: "e2e-" + run, X: 140, Y: 160, Width: 480, Height: 360})
	want := mygo.Rectangle{X: 170, Y: 180, Width: 520, Height: 380}
	w.SetBounds(want)
	closeWindow(w)
	w = newWindow(t, mygo.WindowOptions{StateKey: "e2e-" + run, Width: 300, Height: 200})
	if b := w.Bounds(); b != want {
		t.Errorf("restored bounds = %+v, want %+v", b, want)
	}

	if runtime.GOOS == "linux" {
		t.Skip("maximizing needs a window manager, which Xvfb lacks")
	}
	w = mygo.NewWindow(mygo.WindowOptions{StateKey: "e2e-max-" + run, Maximized: true, Width: 500, Height: 400})
	eventually(t, "a maximized window", w.IsMaximized)
	closeWindow(w)
	w = newWindow(t, mygo.WindowOptions{StateKey: "e2e-max-" + run})
	eventually(t, "a restored maximized window", w.IsMaximized)
	w.Unmaximize()
	eventually(t, "the normal size", func() bool {
		b := w.Bounds()
		return b.Width == 500 && b.Height == 400
	})
}

func TestFileDrop(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Title: "Drop", Width: 400, Height: 300})
	drops := make(chan *mygo.FileDropEvent, 4)
	w.OnFileDrop(func(e *mygo.FileDropEvent) { drops <- e })
	w.Page().LoadHTML(`<body style="margin:0;height:300px"><div id=zone style="height:100px"></div><div id=item draggable=true>item</div><script>
window.log = [];
mygo.on("mygo:file-drop", (p) => log.push("event:" + p.paths.join(",") + "@" + p.x + "," + p.y));
zone.addEventListener("dragover", (e) => { e.preventDefault(); log.push("zone:dragover"); });
zone.addEventListener("drop", (e) => { e.preventDefault(); log.push("zone:drop:" + [...e.dataTransfer.files].map((f) => f.name)); });
document.addEventListener("dragover", (e) => log.push("document:dragover:" + e.defaultPrevented));
item.addEventListener("dragstart", () => log.push("item:dragstart"));
// Dispatches a drag event carrying a file at x, y and reports whether it
// was canceled.
window.drag = (target, type, x, y) => {
  const dt = new DataTransfer();
  dt.items.add(new File(["hi"], "dropped.txt"));
  return !target.dispatchEvent(new DragEvent(type, { dataTransfer: dt, bubbles: true, cancelable: true, clientX: x, clientY: y }));
};
</script></body>`, "")
	waitFor(t, w, "window.drag")
	expectDrop := func(want bool, what string) *mygo.FileDropEvent {
		t.Helper()
		select {
		case e := <-drops:
			if !want {
				t.Errorf("%s: unexpected OnFileDrop %+v", what, e)
			}
			return e
		case <-time.After(time.Second):
			if want {
				t.Fatalf("%s: OnFileDrop was not called", what)
			}
		}
		return nil
	}
	eval := func(js string) any {
		t.Helper()
		v, err := w.Page().Eval(js)
		if err != nil {
			t.Fatalf("%s: %v", js, err)
		}
		return v
	}
	if !setDroppedFiles(w, nil) {
		t.Skip("no drop hook on this platform")
	}

	// Dropped on the page's drop zone: the page handles it as usual, and Go
	// gets the path.
	path := filepath.Join(t.TempDir(), "dropped.txt")
	setDroppedFiles(w, []string{path})
	eval(`[drag(zone, "dragover", 20, 30), drag(zone, "drop", 20, 30)]`)
	if e := expectDrop(true, "drop zone"); len(e.Paths) != 1 || e.Paths[0] != path || e.X != 20 || e.Y != 30 {
		t.Errorf("drop zone: %+v", e)
	}
	waitFor(t, w, `log.includes("event:`+strings.ReplaceAll(path, `\`, `\\`)+`@20,30")`)
	if got := eval(`log.slice(0, 3).join(" ")`); got != "zone:dragover document:dragover:true zone:drop:dropped.txt" {
		t.Errorf("the page's drag and drop: %v", got)
	}

	// Elsewhere, the page's listeners see the events untouched, and the
	// bridge then accepts the files instead of letting the engine open them.
	setDroppedFiles(w, []string{path})
	if canceled := eval(`(log.length = 0, drag(document.body, "dragover", 50, 200))`); canceled != true {
		t.Error("an unhandled file drag was not accepted")
	}
	if got := eval(`log.join(" ")`); got != "document:dragover:false" {
		t.Errorf("the page saw %v", got)
	}
	if canceled := eval(`drag(document.body, "drop", 50, 200)`); canceled != true {
		t.Error("an unhandled file drop was not canceled")
	}
	expectDrop(true, "unhandled area")

	// A drag that starts in the page is left alone.
	setDroppedFiles(w, []string{path})
	eval(`item.dispatchEvent(new DragEvent("dragstart", { dataTransfer: new DataTransfer(), bubbles: true }))`)
	if canceled := eval(`drag(document.body, "dragover", 50, 200)`); canceled != false {
		t.Error("an in-page drag was accepted by the bridge")
	}
	if canceled := eval(`drag(document.body, "drop", 50, 200)`); canceled != false {
		t.Error("an in-page drop was canceled by the bridge")
	}
	expectDrop(false, "in-page drag")
	eval(`item.dispatchEvent(new DragEvent("dragend", { bubbles: true }))`)
	setDroppedFiles(w, nil)
}

func TestWindowExtras(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Title: "Extras", Width: 300, Height: 200, SkipTaskbar: true})
	for _, p := range []mygo.ProgressBar{{Value: 0.3}, {State: mygo.ProgressIndeterminate}, {State: mygo.ProgressError, Value: 0.8}, {}} {
		w.SetProgressBar(p)
	}
	if _, ok := dockTileImage(); ok {
		// The Dock draws the tile offscreen: the bar must show there.
		w.SetProgressBar(mygo.ProgressBar{Value: 0.5})
		data, _ := dockTileImage()
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("Dock tile: %v", err)
		}
		b := img.Bounds()
		blue := func(x, y int) bool {
			r, g, bl, _ := img.At(x, y).RGBA()
			return bl>>8 > 200 && r>>8 < 120 && g>>8 > 100 && g>>8 < 200
		}
		y := b.Max.Y - b.Dy()*13/128 // the middle of the bar
		if !blue(b.Min.X+b.Dx()/5, y) || blue(b.Max.X-b.Dx()/5, y) {
			t.Errorf("the Dock tile does not show half a progress bar")
		}
		w.SetProgressBar(mygo.ProgressBar{})
		if data, _ := dockTileImage(); data != nil {
			t.Error("the Dock tile still shows progress")
		}
	}
	w.FlashFrame(true)
	w.FlashFrame(false)
	w.SetSkipTaskbar(false)
	w.SetSkipTaskbar(true)
	w.SetVisibleOnAllWorkspaces(true)
	w.SetVisibleOnAllWorkspaces(false)
	var icon bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{200, 40, 40, 255}}, image.Point{}, draw.Src)
	if err := png.Encode(&icon, img); err != nil {
		t.Fatal(err)
	}
	if err := w.SetIcon(icon.Bytes()); err != nil {
		t.Errorf("SetIcon: %v", err)
	}
	if err := w.SetIcon(nil); err != nil {
		t.Errorf("SetIcon(nil): %v", err)
	}
	if err := w.SetIcon([]byte("not a png")); err == nil && runtime.GOOS != "darwin" {
		t.Error("SetIcon accepted a bad image")
	}
	if w.Title() != "Extras" {
		t.Error("the window broke")
	}
}

func TestVisibleOnAllWorkspacesWithoutFullScreen(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Title: "Overlay", Width: 300, Height: 120, AlwaysOnTop: true, DisableFullScreen: true})
	const auxiliary, none = 1 << 8, 1 << 9 // NSWindowCollectionBehaviorFullScreen…
	b, ok := collectionBehavior(w)
	if !ok {
		t.Skip("collection behaviors are macOS's")
	}
	if b&none == 0 {
		t.Fatalf("DisableFullScreen: behavior %#x lacks FullScreenNone", b)
	}
	w.SetVisibleOnAllWorkspaces(true)
	if b, _ = collectionBehavior(w); b&auxiliary == 0 || b&none != 0 {
		t.Errorf("visible on all workspaces: behavior %#x, want FullScreenAuxiliary without FullScreenNone", b)
	}
	w.SetFullScreen(true)
	time.Sleep(1500 * time.Millisecond) // longer than the full-screen animation
	if w.IsFullScreen() {
		w.SetFullScreen(false)
		t.Error("a window with DisableFullScreen went full screen")
	}
	w.SetVisibleOnAllWorkspaces(false)
	if b, _ = collectionBehavior(w); b&none == 0 || b&auxiliary != 0 {
		t.Errorf("no longer on all workspaces: behavior %#x, want FullScreenNone back", b)
	}
}

func TestURLScheme(t *testing.T) {
	const scheme = "mygo-e2e"
	switch runtime.GOOS {
	case "darwin":
		// The test binary has no Info.plist to declare the scheme in.
		if err := mygo.App.RegisterURLScheme(scheme); err == nil || !strings.Contains(err.Error(), "urlSchemes") {
			t.Errorf("RegisterURLScheme of an undeclared scheme: %v", err)
		}
		if mygo.App.IsURLSchemeRegistered(scheme) {
			t.Error("an undeclared scheme is registered")
		}
		return
	}
	// GLib reads the XDG directories once: it only sees the handler where
	// the runner points them, as the container of the GUI tests does.
	// Elsewhere the handler is kept out of the user's configuration.
	glib := os.Getenv("XDG_DATA_HOME") != "" && os.Getenv("XDG_CONFIG_HOME") != ""
	if runtime.GOOS == "linux" && !glib {
		t.Setenv("XDG_DATA_HOME", t.TempDir())
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	}
	if mygo.App.IsURLSchemeRegistered(scheme) {
		t.Fatal("registered before RegisterURLScheme")
	}
	if err := mygo.App.RegisterURLScheme(scheme); err != nil {
		t.Fatal(err)
	}
	defer mygo.App.UnregisterURLScheme(scheme)
	if !mygo.App.IsURLSchemeRegistered(scheme) {
		t.Error("not registered after RegisterURLScheme")
	}
	if runtime.GOOS == "linux" {
		entries, _ := filepath.Glob(filepath.Join(os.Getenv("XDG_DATA_HOME"), "applications", "*.url-handler.desktop"))
		mimeapps, _ := os.ReadFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "mimeapps.list"))
		if len(entries) != 1 || !strings.Contains(string(mimeapps), "x-scheme-handler/"+scheme+"="+filepath.Base(entries[0])) {
			t.Errorf("handler %q, mimeapps.list:\n%s", entries, mimeapps)
		} else if entry, _ := os.ReadFile(entries[0]); !strings.Contains(string(entry), "MimeType=x-scheme-handler/"+scheme+";") || !strings.Contains(string(entry), `" %u`) {
			t.Errorf("handler entry:\n%s", entry)
		} else if _, ok := defaultURLHandler(scheme); ok && glib {
			// GLib, like xdg-open, opens the scheme with the handler.
			eventually(t, "GLib to find the handler", func() bool {
				id, _ := defaultURLHandler(scheme)
				return id == filepath.Base(entries[0])
			})
		}
	}
	if err := mygo.App.UnregisterURLScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if mygo.App.IsURLSchemeRegistered(scheme) {
		t.Error("still registered after UnregisterURLScheme")
	}
}

func TestOpenAtLogin(t *testing.T) {
	if mygo.App.WasOpenedAtLogin() {
		t.Error("the tests were not opened at login")
	}
	if runtime.GOOS == "darwin" {
		// Only app bundles can be login items: nothing is registered.
		if err := mygo.App.SetOpenAtLogin(true); err == nil || !strings.Contains(err.Error(), "bundle") {
			t.Errorf("SetOpenAtLogin without a bundle: %v", err)
		}
		if mygo.App.OpenAtLogin() {
			t.Error("the test binary opens at login")
		}
		return
	}
	if runtime.GOOS == "linux" {
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	}
	if mygo.App.OpenAtLogin() {
		t.Fatal("opens at login before SetOpenAtLogin")
	}
	if err := mygo.App.SetOpenAtLogin(true); err != nil {
		t.Fatal(err)
	}
	defer mygo.App.SetOpenAtLogin(false)
	if !mygo.App.OpenAtLogin() {
		t.Error("does not open at login after SetOpenAtLogin")
	}
	if runtime.GOOS == "linux" {
		entries, _ := filepath.Glob(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "autostart", "*.desktop"))
		if len(entries) != 1 {
			t.Fatalf("autostart entries: %q", entries)
		}
		entry, _ := os.ReadFile(entries[0])
		if !strings.Contains(string(entry), `" --mygo-opened-at-login`) {
			t.Errorf("autostart entry:\n%s", entry)
		}
		// Turned off in the desktop's settings.
		if err := os.WriteFile(entries[0], append(entry, "Hidden=true\n"...), 0o644); err != nil {
			t.Fatal(err)
		}
		if mygo.App.OpenAtLogin() {
			t.Error("a hidden autostart entry opens the app")
		}
	}
	if err := mygo.App.SetOpenAtLogin(false); err != nil {
		t.Fatal(err)
	}
	if mygo.App.OpenAtLogin() {
		t.Error("still opens at login after SetOpenAtLogin(false)")
	}
}

func TestPower(t *testing.T) {
	off := mygo.Power.OnSuspend(func() {})
	defer off()
	const reason = "MyGo e2e keeps the display on"
	release := mygo.Power.KeepAwake(reason, true)
	assertions := func() string {
		out, _ := exec.Command("pmset", "-g", "assertions").Output()
		return string(out)
	}
	if runtime.GOOS == "darwin" && !strings.Contains(assertions(), reason) {
		t.Error("KeepAwake made no power assertion")
	}
	release()
	if runtime.GOOS == "darwin" {
		eventually(t, "the assertion to go", func() bool { return !strings.Contains(assertions(), reason) })
	}
	// KeepRunning keeps App Nap off, and the computer free to sleep: no
	// assertion keeps it awake.
	const running = "MyGo e2e keeps running"
	release = mygo.Power.KeepRunning(running)
	if runtime.GOOS == "darwin" && strings.Contains(assertions(), running) {
		t.Error("KeepRunning keeps the computer awake")
	}
	release()
	t.Logf("on battery: %v, idle: %v", mygo.Power.IsOnBattery(), mygo.Power.IdleTime())
	if idle := mygo.Power.IdleTime(); idle < 0 || runtime.GOOS == "darwin" && idle == 0 {
		t.Errorf("idle time = %v", idle)
	}
}

func TestDockMenu(t *testing.T) {
	clicked := make(chan struct{}, 1)
	mygo.App.Dock.SetMenu(mygo.NewMenu([]*mygo.MenuItem{
		{Label: "New Window", Click: func(*mygo.MenuItem, *mygo.Window) { clicked <- struct{}{} }},
		mygo.Separator(),
		{Label: "Settings"},
	}))
	defer mygo.App.Dock.SetMenu(nil)
	titles, ok := dockMenu(0)
	if !ok {
		t.Skip("no Dock on this platform")
	}
	if len(titles) != 3 || titles[0] != "New Window" || titles[2] != "Settings" {
		t.Errorf("Dock menu = %q", titles)
	}
	select {
	case <-clicked:
	case <-time.After(wait.Guard):
		t.Error("clicking the Dock menu item did not reach its handler")
	}
	mygo.App.Dock.SetMenu(nil)
	if titles, _ := dockMenu(-1); titles != nil {
		t.Errorf("Dock menu after SetMenu(nil) = %q", titles)
	}
}

func TestPrintToPDF(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Title: "PDF", Width: 400, Height: 300})
	w.Page().LoadHTML(`<style>p + p { page-break-before: always }</style><p>one</p><p>two</p><p>three</p>`, "")
	waitFor(t, w, `document.readyState === "complete" && document.querySelectorAll("p").length === 3`)
	pages := regexp.MustCompile(`/Type\s*/Page[^s]`)
	mediaBox := regexp.MustCompile(`/MediaBox\s*\[\s*0\s+0\s+([\d.]+)\s+([\d.]+)`)
	for _, landscape := range []bool{false, true} {
		pdf, err := w.Page().PrintToPDF(mygo.PDFOptions{PageSize: mygo.PageA4, Landscape: landscape})
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
			t.Fatalf("not a PDF: %.20q", pdf)
		}
		if n := len(pages.FindAll(pdf, -1)); n != 3 {
			t.Errorf("landscape=%v: %d pages, want 3", landscape, n)
		}
		m := mediaBox.FindSubmatch(pdf)
		if m == nil {
			t.Fatal("no page size in the PDF")
		}
		width, _ := strconv.ParseFloat(string(m[1]), 64)
		height, _ := strconv.ParseFloat(string(m[2]), 64)
		want := [2]float64{595, 842} // A4 in points
		if landscape {
			want = [2]float64{842, 595}
		}
		if math.Abs(width-want[0]) > 2 || math.Abs(height-want[1]) > 2 {
			t.Errorf("landscape=%v: page size %vx%v, want %v", landscape, width, height, want)
		}
	}
}

func TestSchemeCORS(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200})
	if err := w.Page().LoadURL("app://localhost/"); err != nil {
		t.Fatal(err)
	}
	origin, data := "app://localhost", "assets://localhost/data"
	if runtime.GOOS == "windows" { // how WebView2 serves custom schemes
		origin, data = "http://app.localhost", "http://assets.localhost/data"
	}
	// The origin too: right after LoadURL, the previous document may still
	// be the one that is complete, and its requests end with it.
	waitFor(t, w, `location.origin === "`+origin+`" && document.readyState === "complete"`)
	get := `const r = await fetch("` + data + `"); return (await r.text()) + "|" + r.headers.get("X-Count")`
	if got, err := mygo.EvalAs[string](w.Page(), get); err != nil || got != "asset data|3" {
		t.Errorf("GET from the app: %q, %v", got, err)
	}
	// A JSON body makes the request go through a preflight.
	post := `const r = await fetch("` + data + `", {method: "POST", headers: {"Content-Type": "application/json"}, body: '{"n":1}'}); return r.text()`
	if got, err := mygo.EvalAs[string](w.Page(), post); err != nil || got != `posted:{"n":1}` {
		t.Errorf("POST from the app: %q, %v", got, err)
	}

	other := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200})
	other.Page().LoadHTML("<p>another site</p>", "https://example.com/")
	waitFor(t, other, `document.readyState === "complete" && location.origin === "https://example.com"`)
	blocked := `try { await fetch("` + data + `"); return "read" } catch (e) { return "blocked" }`
	if got, err := mygo.EvalAs[string](other.Page(), blocked); err != nil || got != "blocked" {
		t.Errorf("another site: %q, %v", got, err)
	}
}

const crossOriginFramePage = `<!doctype html>
<script>
window.posted = [];
addEventListener("message", e => posted.push(e.data));
</script>
<iframe></iframe>
<script>
// On Windows, WebView2 serves assets://demo/ at http://demo.assets.localhost/.
document.querySelector("iframe").src = location.protocol === "http:" ? "http://demo.assets.localhost/frame.html" : "assets://demo/frame.html";
</script>`

func TestSchemeCrossOriginFrame(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200})
	if err := w.Page().LoadURL("app://localhost/cross-origin-frame"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, `window.posted && posted.length === 2`)
	if got := mustEval(t, w, `posted.join(" | ")`); got != "inline | script, asset data" {
		t.Errorf("the iframe posted %q, want %q", got, "inline | script, asset data")
	}
}

func TestPermissions(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Title: "Permissions", Width: 300, Height: 200})
	// A secure context: notifications are not for opaque origins.
	if err := w.Page().LoadURL("app://localhost/"); err != nil {
		t.Fatal(err)
	}
	origin := "app://localhost"
	if runtime.GOOS == "windows" {
		origin = "http://app.localhost" // how WebView2 serves custom schemes
	}
	waitFor(t, w, `location.origin === "`+origin+`" && document.readyState === "complete"`)
	// The app's own pages are secure contexts with a real origin, which
	// secure-context APIs (camera, Web Crypto) and storage need.
	if got := mustEval(t, w, `[window.isSecureContext, typeof crypto.subtle].join(" ")`); got != "true object" {
		t.Errorf("%s: %v", origin, got)
	}
	if ok, _ := mygo.EvalAs[bool](w.Page(), `typeof Notification !== "undefined" && !!Notification.requestPermission`); !ok {
		t.Skip("the engine has no Notification API")
	}
	asked := make(chan mygo.PermissionRequest, 4)
	w.Page().SetPermissionHandler(func(req mygo.PermissionRequest) bool {
		asked <- req
		return true
	})
	got, err := mygo.EvalAs[string](w.Page(), `Notification.requestPermission()`)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case req := <-asked:
		if len(req.Permissions) != 1 || req.Permissions[0] != mygo.PermissionNotifications {
			t.Errorf("request = %+v", req)
		}
		if got != "granted" {
			t.Errorf("the page got %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Skipf("the engine decided alone (%q)", got)
	}
}

func mustEval(t *testing.T, w *mygo.Window, js string) any {
	t.Helper()
	v, err := w.Page().Eval(js)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestDownloads(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Title: "Downloads", Width: 300, Height: 200})
	if err := w.Page().LoadURL("app://localhost/"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, `window.run`)
	dir := t.TempDir()
	started := make(chan *mygo.DownloadEvent, 2)
	done := make(chan *mygo.Download, 2)
	w.Page().OnWillDownload(func(e *mygo.DownloadEvent) {
		if e.Path == "" || filepath.Base(e.Path) != e.SuggestedName {
			t.Errorf("default path %q for %q", e.Path, e.SuggestedName)
		}
		e.Path = filepath.Join(dir, e.SuggestedName)
		started <- e
	})
	w.Page().OnDownloadDone(func(d *mygo.Download) { done <- d })
	check := func(what, name, content string) {
		t.Helper()
		select {
		case e := <-started:
			if e.SuggestedName != name {
				t.Errorf("%s: suggested name %q, want %q", what, e.SuggestedName, name)
			}
		case <-time.After(wait.Guard):
			t.Fatalf("%s: OnWillDownload was not called", what)
		}
		select {
		case d := <-done:
			if d.Err != nil {
				t.Fatalf("%s: %v", what, d.Err)
			}
			if b, err := os.ReadFile(d.Path); err != nil || string(b) != content {
				t.Errorf("%s: saved %q, %v", what, b, err)
			}
		case <-time.After(wait.Guard):
			t.Fatalf("%s: OnDownloadDone was not called", what)
		}
	}
	// A link with the download attribute.
	mustEval(t, w, `(() => { const a = document.createElement("a"); a.href = "data:text/csv,a%2Cb"; a.download = "report.csv"; document.body.append(a); a.click(); return true })()`)
	check("download link", "report.csv", "a,b")
	// A response sent as an attachment.
	mustEval(t, w, `(location.href = "report.bin", true)`)
	check("attachment", "report.bin", "binary report")
}

func TestClearBrowsingData(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Title: "Data", Width: 300, Height: 200})
	if err := w.Page().LoadURL("app://localhost/"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, `window.run`)
	observer := newWindow(t, mygo.WindowOptions{Hidden: true})
	if err := observer.Page().LoadURL("app://localhost/"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, observer, `window.run`)
	mustEval(t, observer, `(() => {
		localStorage.getItem("token");
		window.stored = false;
		addEventListener("storage", e => {
			if (e.key === "token" && e.newValue === "secret") window.stored = true;
		});
		return true;
	})()`)
	// Eval waits for JavaScript, not for the storage process to apply its
	// writes. Observe the write from another page before asking to delete it.
	mustEval(t, w, `(localStorage.removeItem("token"), localStorage.setItem("token", "secret"), window.oldPage = true)`)
	waitFor(t, observer, `window.stored`)
	if err := mygo.App.ClearBrowsingData(); err != nil {
		t.Fatal(err)
	}
	w.Page().Reload()
	waitFor(t, w, `window.run && !window.oldPage`)
	if got := mustEval(t, w, `localStorage.getItem("token")`); got != nil {
		t.Errorf("after ClearBrowsingData the token is %v", got)
	}
}

func TestFindInPage(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Title: "Find", Width: 400, Height: 300})
	w.Page().LoadHTML(`<p>MyGo is a framework. mygo apps are small.</p><p style="display:none">mygo hidden</p><p>Say mygo</p>`, "")
	waitFor(t, w, `document.readyState === "complete" && document.querySelectorAll("p").length === 3`)
	find := func(text string, opts mygo.FindOptions) mygo.FindResult {
		t.Helper()
		res, err := w.Page().FindInPage(text, opts)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	if res := find("mygo", mygo.FindOptions{}); res != (mygo.FindResult{Matches: 3, Active: 1}) {
		t.Errorf("find = %+v, want 3 visible matches", res)
	}
	if res := find("mygo", mygo.FindOptions{FindNext: true}); res.Active != 2 {
		t.Errorf("next = %+v", res)
	}
	if res := find("mygo", mygo.FindOptions{FindNext: true, Backward: true}); res.Active != 1 {
		t.Errorf("previous = %+v", res)
	}
	if res := find("mygo", mygo.FindOptions{FindNext: true, Backward: true}); res.Active != 3 {
		t.Errorf("previous wraps around: %+v", res)
	}
	if res := find("MyGo", mygo.FindOptions{MatchCase: true}); res.Matches != 1 {
		t.Errorf("match case = %+v", res)
	}
	if res := find("nothing", mygo.FindOptions{}); res != (mygo.FindResult{}) {
		t.Errorf("no match = %+v", res)
	}
	w.Page().StopFindInPage()
}

func TestGlobalShortcut(t *testing.T) {
	pressed := make(chan struct{}, 1)
	if err := mygo.GlobalShortcut.Register("Ctrl+Shift+K", func() { pressed <- struct{}{} }); err != nil {
		t.Fatal(err)
	}
	defer mygo.GlobalShortcut.Unregister("Ctrl+Shift+K")
	if !pressCtrlShiftK() {
		t.Skip("no keyboard automation on this platform")
	}
	select {
	case <-pressed:
	case <-time.After(wait.Guard):
		t.Fatal("the global shortcut was not reported")
	}
}

func TestGlobalShortcutPortal(t *testing.T) {
	restore, ok := usePortalShortcuts()
	if !ok {
		t.Skip("no GlobalShortcuts portal")
	}
	defer restore()
	pressed := make(chan string, 8)
	register := func(acc string) {
		t.Helper()
		if err := mygo.GlobalShortcut.Register(acc, func() { pressed <- acc }); err != nil {
			t.Fatal(err)
		}
	}
	// The desktop binds shortcuts after Register returns, in a new session
	// whenever they change.
	expect := func(acc string, keys ...string) {
		t.Helper()
		for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); {
			if !pressKeys(keys...) {
				t.Skip("no keyboard automation")
			}
			select {
			case got := <-pressed:
				if got != acc {
					t.Fatalf("pressing %v reported %s", keys, got)
				}
				return
			case <-time.After(500 * time.Millisecond):
			}
		}
		t.Fatalf("%s was not reported", acc)
	}
	// The desktop tells the keys it bound to a shortcut that asks.
	keys := make(chan string, 8)
	opts := mygo.GlobalShortcutOptions{Description: "Test the portal", OnKeys: func(k string) { keys <- k }}
	if err := mygo.GlobalShortcut.RegisterWith("Ctrl+Shift+K", opts, func() { pressed <- "Ctrl+Shift+K" }); err != nil {
		t.Fatal(err)
	}
	defer mygo.GlobalShortcut.UnregisterAll()
	expect("Ctrl+Shift+K", "Control_L", "Shift_L", "k")
	select {
	case k := <-keys:
		if k == "" {
			t.Error("the desktop bound Ctrl+Shift+K and told no keys for it")
		}
		t.Logf("the desktop bound Ctrl+Shift+K to %q", k)
	case <-time.After(wait.Guard):
		t.Error("the keys the desktop bound were not told")
	}
	register("Alt+Shift+J")
	expect("Alt+Shift+J", "Alt_L", "Shift_L", "j")
	expect("Ctrl+Shift+K", "Control_L", "Shift_L", "k")

	mygo.GlobalShortcut.Unregister("Ctrl+Shift+K")
	expect("Alt+Shift+J", "Alt_L", "Shift_L", "j")
	pressKeys("Control_L", "Shift_L", "k")
	select {
	case got := <-pressed:
		t.Fatalf("%s was reported after it was unregistered", got)
	case <-time.After(time.Second):
	}
}

func TestCloseEvents(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Hidden: true})
	var prevent atomic.Bool
	prevent.Store(true)
	closed := make(chan struct{})
	w.OnClose(func(e *mygo.CloseEvent) {
		if prevent.Load() {
			e.PreventDefault()
		}
	})
	w.OnClosed(func() { close(closed) })
	w.Close()
	if w.IsDestroyed() {
		t.Fatal("close was not prevented")
	}
	prevent.Store(false)
	w.Close()
	select {
	case <-closed:
	case <-time.After(wait.Guard):
		t.Fatal("OnClosed not called")
	}
}

func TestCapturePage(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 320, Height: 240})
	w.Page().LoadHTML(`<body style="margin:0;background:rgb(255,0,0)"></body>`, "")
	waitFor(t, w, "document.readyState === 'complete'")
	time.Sleep(200 * time.Millisecond)
	png, err := w.CapturePage()
	if err != nil {
		t.Fatal(err)
	}
	if len(png) < 100 || !strings.HasPrefix(string(png), "\x89PNG") {
		t.Fatalf("not a PNG (%d bytes)", len(png))
	}
	if out := os.Getenv("MYGO_E2E_SNAPSHOT"); out != "" {
		_ = os.WriteFile(out, png, 0o644)
	}
}

type callEnd struct {
	name string
	err  error
}

func pageCalls(w *mygo.Window) <-chan callEnd {
	ended := make(chan callEnd, 3)
	call := func(name string, fn func() error) {
		go func() { ended <- callEnd{name, fn()} }()
	}
	call("Eval", func() error { _, err := w.Page().Eval("1"); return err })
	call("CapturePage", func() error { _, err := w.CapturePage(); return err })
	call("PrintToPDF", func() error { _, err := w.Page().PrintToPDF(mygo.PDFOptions{}); return err })
	return ended
}

func waitCalls(t *testing.T, ended <-chan callEnd, what string) map[string]error {
	t.Helper()
	got := map[string]error{}
	for range 3 {
		select {
		case e := <-ended:
			got[e.name] = e.err
		case <-time.After(time.Minute):
			t.Fatalf("%s: only these calls ended: %v", what, got)
		}
	}
	return got
}

func TestCallsEndWithTheWindow(t *testing.T) {
	w := mygo.NewWindow(mygo.WindowOptions{Hidden: true})
	ended := pageCalls(w)
	time.Sleep(20 * time.Millisecond)
	mygo.RunOnMain(func() {}) // the calls reached the window
	w.Destroy()
	waitCalls(t, ended, "after Destroy")
}

func TestWebViewFails(t *testing.T) {
	if !failWebViews(1) {
		t.Skip("only WebView2 creates webviews after their windows")
	}
	t.Cleanup(func() { failWebViews(0) })
	const reason = "creating the WebView2 controller"
	w := newWindow(t, mygo.WindowOptions{Hidden: true})
	got := waitCalls(t, pageCalls(w), "after a failure")
	for name, err := range got {
		if err != nil && strings.Contains(err.Error(), reason) {
			t.Errorf("after a failure, %s: %v", name, err)
		}
	}
	if got["Eval"] != nil {
		t.Errorf("after a failure, Eval: %v", got["Eval"])
	}

	failWebViews(1 << 10)
	w = newWindow(t, mygo.WindowOptions{Hidden: true})
	for _, when := range []string{"waiting", "later"} {
		for name, err := range waitCalls(t, pageCalls(w), when) {
			if err == nil || !strings.Contains(err.Error(), reason) {
				t.Errorf("%s, %s: %v", when, name, err)
			}
		}
	}
}

func TestMenuAndClipboard(t *testing.T) {
	clicked := make(chan string, 1)
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "Test", Submenu: []*mygo.MenuItem{
			{ID: "ping", Label: "Ping", Accelerator: "CmdOrCtrl+Shift+P", Click: func(item *mygo.MenuItem, _ *mygo.Window) { clicked <- item.ID }},
			{ID: "check", Label: "Check", Type: mygo.MenuItemCheckbox},
		}},
		{Role: mygo.RoleEditMenu},
	})
	mygo.App.SetMenu(menu)
	defer mygo.App.SetMenu(nil)
	menu.ItemByID("check").SetChecked(true)
	if !menu.ItemByID("check").IsChecked() {
		t.Error("SetChecked")
	}
	mygo.Clipboard.WriteText("mygo clipboard ✓")
	if got := mygo.Clipboard.ReadText(); got != "mygo clipboard ✓" {
		t.Errorf("clipboard = %q", got)
	}
	if ds := mygo.Screen.Displays(); len(ds) == 0 || ds[0].Bounds.Width == 0 {
		t.Errorf("displays = %+v", ds)
	}
}

func TestWindowOpenHandler(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Hidden: true})
	opened := make(chan string, 1)
	w.Page().SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
		opened <- req.URL
		return nil
	})
	w.Page().LoadHTML(`<a id="l" href="https://example.com/x" target="_blank">x</a>`, "https://example.com/")
	waitFor(t, w, "document.getElementById('l')")
	if _, err := w.Page().Eval("window.open('https://example.com/popup')"); err != nil {
		t.Fatal(err)
	}
	select {
	case u := <-opened:
		if u != "https://example.com/popup" {
			t.Errorf("opened %q", u)
		}
	case <-time.After(wait.Guard):
		t.Fatal("window open handler not called")
	}
}

const userInitiatedPage = `<!doctype html><body style="margin:0">
<button style="position:absolute;left:0;top:0;width:200px;height:100px" onclick="window.open('https://example.com/clicked')">open</button>
<a href="https://example.com/link" target="_blank" style="position:absolute;left:0;top:100px;width:200px;height:100px;display:block">link</a>
<button style="position:absolute;left:200px;top:0;width:200px;height:100px" onclick="location.href = 'https://example.com/went'">go</button>
<script>setTimeout(() => { window.open('https://example.com/timer'); location.href = 'https://example.com/moved' }, 0)</script>
</body>`

func TestUserInitiated(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300})
	opens := make(chan mygo.WindowOpenRequest, 4)
	w.Page().SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
		opens <- req
		return nil
	})
	type navigation struct {
		url  string
		user bool
	}
	navs := make(chan navigation, 4)
	w.Page().OnWillNavigate(func(e *mygo.NavigateEvent) {
		navs <- navigation{e.URL, e.UserInitiated}
		e.PreventDefault() // the page stays
	})
	opened := func(url string, user bool) {
		t.Helper()
		select {
		case req := <-opens:
			if req.URL != url || req.UserInitiated != user {
				t.Errorf("window open request %q, UserInitiated %v; want %q, %v", req.URL, req.UserInitiated, url, user)
			}
		case <-time.After(wait.Guard):
			t.Fatalf("the window open handler was not asked about %s", url)
		}
	}
	navigated := func(url string, user bool) {
		t.Helper()
		select {
		case n := <-navs:
			if n.url != url || n.user != user {
				t.Errorf("navigation to %q, UserInitiated %v; want %q, %v", n.url, n.user, url, user)
			}
		case <-time.After(wait.Guard):
			t.Fatalf("OnWillNavigate was not told about %s", url)
		}
	}
	w.Page().LoadHTML(userInitiatedPage, "https://example.com/")
	if runtime.GOOS != "linux" {
		// WebKitGTK blocks a window.open() without a user's gesture
		// itself, before asking the app.
		opened("https://example.com/timer", false)
	}
	navigated("https://example.com/moved", false)

	// A user clicks the window of the app in front (see TestClick).
	w.Focus()
	eventually(t, "the window focused", w.IsFocused)
	if !clickPage(w, 100, 50) {
		t.Skip("clicking a page is not automated on this platform")
	}
	opened("https://example.com/clicked", true)
	clickPage(w, 100, 150)
	opened("https://example.com/link", true)
	clickPage(w, 300, 50)
	navigated("https://example.com/went", true)
}

func TestSrcdocIframes(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Hidden: true})
	var srcdoc atomic.Bool
	w.Page().OnWillNavigate(func(e *mygo.NavigateEvent) {
		if e.URL == "about:srcdoc" {
			srcdoc.Store(true)
		}
		e.PreventDefault()
	})
	w.Page().LoadHTML(`<iframe id=a srcdoc="<p id=x>unnamed</p>"></iframe><iframe id=b name=named srcdoc="<p id=x>named</p>"></iframe>`, "https://example.com/")
	for _, id := range []string{"a", "b"} {
		waitFor(t, w, `document.getElementById("`+id+`").contentDocument?.getElementById("x")`)
	}
	if srcdoc.Load() {
		t.Error("OnWillNavigate was asked about an iframe's about:srcdoc")
	}
}

func TestMenuActivation(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300})
	w.Page().LoadHTML("<p>menus</p>", "")
	clicks := make(chan string, 4)
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "Test", Submenu: []*mygo.MenuItem{
			{ID: "ping", Label: "Ping", Accelerator: "CmdOrCtrl+Shift+Y", Click: func(item *mygo.MenuItem, win *mygo.Window) {
				clicks <- item.ID
			}},
			{ID: "check", Label: "Check", Type: mygo.MenuItemCheckbox},
			{ID: "checked", Label: "Checked", Type: mygo.MenuItemCheckbox, Checked: true, Click: func(item *mygo.MenuItem, win *mygo.Window) {
				clicks <- item.ID
			}},
		}},
	})
	mygo.App.SetMenu(menu)
	defer mygo.App.SetMenu(nil)
	w.Focus()
	time.Sleep(100 * time.Millisecond)

	// Building the menu and changing state from code are not clicks.
	menu.ItemByID("checked").SetChecked(false)
	menu.ItemByID("checked").SetChecked(true)
	select {
	case id := <-clicks:
		t.Fatalf("%q clicked without user action", id)
	case <-time.After(300 * time.Millisecond):
	}
	if !menu.ItemByID("checked").IsChecked() {
		t.Fatal("checked item lost its state")
	}

	if err := activateMenu(w, "Test", "Ping"); err != nil {
		t.Fatal(err)
	}
	expectClick(t, clicks, "ping")
	if err := activateMenu(w, "Test", "Check"); err != nil {
		t.Fatal(err)
	}
	if !wait.Poll(menu.ItemByID("check").IsChecked) {
		t.Error("checkbox not toggled by activation")
	}
	// Command-Y is not Shift-Command-Y's (#2257).
	if handled, ok := pressShortcut("y", false); ok && handled {
		t.Error("the shortcut without Shift chose the item of Shift-Command-Y")
	}
	if handled, ok := pressShortcut("y", true); ok {
		if !handled {
			t.Error("key equivalent not handled by the menu")
		}
		expectClick(t, clicks, "ping")
	}
}

func TestMenuActivationWindow(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("menu bars belong to the application")
	}
	for _, ownMenu := range []bool{false, true} {
		name := "application"
		if ownMenu {
			name = "window"
		}
		t.Run(name, func(t *testing.T) {
			wins := []*mygo.Window{
				newWindow(t, mygo.WindowOptions{Hidden: true, Width: 400, Height: 300}),
				newWindow(t, mygo.WindowOptions{Hidden: true, Width: 400, Height: 300}),
			}
			if mygo.FocusedWindow() != nil {
				t.Fatal("a window has focus before activating the menu")
			}
			clicks := make(chan *mygo.Window, 1)
			menu := mygo.NewMenu([]*mygo.MenuItem{{Label: "Demo", Submenu: []*mygo.MenuItem{
				{Label: "Sizes", Submenu: []*mygo.MenuItem{
					{ID: "small", Label: "Small", Type: mygo.MenuItemRadio, Checked: true},
					{ID: "large", Label: "Large", Type: mygo.MenuItemRadio, Click: func(_ *mygo.MenuItem, win *mygo.Window) {
						if win != nil {
							win.SetSize(1000, 720)
						}
						clicks <- win
					}},
				}},
			}}})
			if ownMenu {
				for _, w := range wins {
					w.SetMenu(menu)
				}
			} else {
				mygo.App.SetMenu(menu)
				defer mygo.App.SetMenu(nil)
			}
			for _, w := range wins {
				menu.ItemByID("small").SetChecked(true)
				if err := activateMenu(w, "Demo", "Sizes", "Large"); err != nil {
					t.Fatal(err)
				}
				select {
				case got := <-clicks:
					if got != w {
						t.Fatalf("click window = %v, want window %d", got, w.ID())
					}
				case <-time.After(wait.Guard):
					t.Fatal("menu click was not delivered")
				}
				if width, height := w.Size(); width != 1000 || height != 720 {
					t.Errorf("size after click = %dx%d, want 1000x720", width, height)
				}
				if !menu.ItemByID("large").IsChecked() || menu.ItemByID("small").IsChecked() {
					t.Error("radio group was not updated")
				}
			}
		})
	}
}

func TestAutoHideMenuBar(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300, AutoHideMenuBar: true})
	w.Page().LoadHTML("<p>menu bar</p>", "")
	clicks := make(chan string, 4)
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "Test", Submenu: []*mygo.MenuItem{
			{ID: "ping", Label: "Ping", Accelerator: "CmdOrCtrl+Shift+J", Click: func(item *mygo.MenuItem, win *mygo.Window) {
				clicks <- item.ID
			}},
		}},
	})
	mygo.App.SetMenu(menu)
	defer mygo.App.SetMenu(nil)
	w.Focus()
	time.Sleep(200 * time.Millisecond)

	shown, supported := menuBarShown(w)
	if !supported {
		t.Skip("the menu bar belongs to the application")
	}
	if shown {
		t.Fatal("the menu bar shows before Alt")
	}
	if handled, _ := activateAccelerator(w, "CmdOrCtrl+Shift+J"); !handled {
		t.Error("the hidden menu bar lost its shortcut")
	} else {
		expectClick(t, clicks, "ping")
	}
	for _, key := range []string{"Alt_L", "F10"} {
		during, after, ok := enterMenuBar(w, key)
		if !ok {
			t.Logf("%s: the keyboard cannot reach the window", key)
			continue
		}
		if !during {
			t.Errorf("%s: the menu bar did not show", key)
		}
		if after {
			t.Errorf("%s: the menu bar still shows once its menus closed", key)
		}
	}

	w.SetAutoHideMenuBar(false)
	if shown, _ := menuBarShown(w); !shown {
		t.Error("SetAutoHideMenuBar(false) left the menu bar hidden")
	}
	w.SetAutoHideMenuBar(true)
	if shown, _ := menuBarShown(w); shown {
		t.Error("SetAutoHideMenuBar(true) left the menu bar shown")
	}
}

func TestHiddenTitleBar(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{X: 80, Y: 80, Width: 480, Height: 320,
		TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: 40})
	closing := make(chan struct{}, 1)
	w.OnClose(func(e *mygo.CloseEvent) {
		e.PreventDefault()
		closing <- struct{}{}
	})
	w.Page().LoadHTML("<p>hidden title bar</p>", "")
	waitFor(t, w, "document.querySelector('p')")
	room := func(win *mygo.Window) (r [4]string) {
		v, _ := mygo.EvalAs[[]string](win.Page(), `(() => {
			const s = getComputedStyle(document.documentElement);
			return ["height", "inset-left", "inset-right", "controls-bottom"].map((k) => s.getPropertyValue("--mygo-titlebar-" + k).trim());
		})()`)
		copy(r[:], v)
		return r
	}
	shown := room(w)
	switch runtime.GOOS {
	case "windows":
		if shown != [4]string{"40px", "0px", "138px", "40px"} {
			t.Errorf("room = %q, want the title bar's height and three buttons 46 wide at the right, as high as it", shown)
		}
	case "linux":
		if shown[0] != "40px" {
			t.Errorf("room = %q, want the title bar's height", shown)
		}
		if shown[3] != "0px" && shown[3] != shown[0] {
			t.Errorf("room = %q, want the bars as high as the title bar", shown)
		}
		if shown[1] == "0px" && shown[2] == "0px" {
			t.Log("the desktop's button layout names no buttons")
		}
	case "darwin":
		if shown[0] == "0px" || shown[1] == "0px" || shown[2] != "0px" || shown[3] == "0px" {
			t.Errorf("room = %q, want the traffic lights at the left of the title bar", shown)
		}
		height, _ := strconv.ParseFloat(strings.TrimSuffix(shown[0], "px"), 64)
		bottom, _ := strconv.ParseFloat(strings.TrimSuffix(shown[3], "px"), 64)
		if bottom > height {
			t.Errorf("room = %q, want the traffic lights to end within the title bar", shown)
		}
	}

	// The page of a window with its title bar hears nothing.
	plain := newWindow(t, mygo.WindowOptions{Width: 300, Height: 200})
	plain.Page().LoadHTML("<p>title bar</p>", "")
	waitFor(t, plain, "document.querySelector('p')")
	if r := room(plain); r != ([4]string{}) {
		t.Errorf("a window with its title bar: room = %q", r)
	}

	// Without any non-client area at its top, a window that is not maximized
	// gets no snap layouts over its maximize button on Windows 11, and
	// Windows 10 draws its title bar over a window that keeps any.
	if px, want, ok := topNonClient(w); ok && px != want {
		t.Errorf("non-client area at the top = %d px, want %d", px, want)
	}

	if names, ok := titleButtons(w); ok {
		if runtime.GOOS == "windows" && !slices.Equal(names, []string{"minimize", "maximize", "close"}) {
			t.Errorf("buttons = %q, want minimize, maximize and close", names)
		}
		// Maximizing needs a window manager, which Xvfb lacks.
		if runtime.GOOS != "linux" && pressTitleButton(w, "maximize") {
			eventually(t, "the maximize button to maximize the window", w.IsMaximized)
			pressTitleButton(w, "maximize")
			eventually(t, "the restore button to restore the window", func() bool { return !w.IsMaximized() })
		}
		if slices.Contains(names, "close") && pressTitleButton(w, "close") {
			select {
			case <-closing:
			case <-time.After(wait.Guard):
				t.Error("the close button did not ask to close the window")
			}
		}
	}

	// Full screen hides the controls, and the page gets their room back.
	if runtime.GOOS != "windows" {
		return // no window manager under Xvfb; the macOS animation is slow
	}
	w.SetFullScreen(true)
	eventually(t, "no room for the controls in full screen", func() bool { return room(w) == [4]string{"0px", "0px", "0px", "0px"} })
	w.SetFullScreen(false)
	eventually(t, "the room of the controls back", func() bool { return room(w) == shown })
}

func TestHiddenWindowButtons(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{X: 80, Y: 80, Width: 480, Height: 320,
		TitleBarStyle: mygo.TitleBarHidden, TitleBarHeight: 40, HideWindowButtons: true})
	w.Page().LoadHTML("<p>no window buttons</p>", "")
	waitFor(t, w, "document.querySelector('p')")
	v, _ := mygo.EvalAs[[]string](w.Page(), `(() => {
		const s = getComputedStyle(document.documentElement);
		return ["height", "inset-left", "inset-right"].map((k) => s.getPropertyValue("--mygo-titlebar-" + k).trim());
	})()`)
	if slices.ContainsFunc(v, func(s string) bool { return s != "" && s != "0px" }) {
		t.Errorf("room = %q, want none", v)
	}
	if names, ok := titleButtons(w); ok && len(names) > 0 {
		t.Errorf("buttons = %q, want none", names)
	}
	if px, want, ok := topNonClient(w); ok && px != want {
		t.Errorf("non-client area at the top = %d px, want %d", px, want)
	}
}

func expectClick(t *testing.T, clicks chan string, want string) {
	t.Helper()
	select {
	case got := <-clicks:
		if got != want {
			t.Errorf("clicked %q, want %q", got, want)
		}
	case <-time.After(wait.Guard):
		t.Fatalf("menu item %q was not clicked", want)
	}
}

func TestJavaScriptAlert(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300})
	w.Page().LoadHTML("<p>alert</p>", "")
	waitFor(t, w, "document.querySelector('p')")
	if _, ok := endSheet(w); !ok {
		t.Skip("dialog automation not available on this platform")
	}
	// alert() blocks the page until the sheet is dismissed, and WebKit
	// often answers the Eval that schedules it only after the timer ran:
	// dismiss the sheet without waiting for the Eval.
	evaluated := make(chan error, 1)
	go func() {
		_, err := w.Page().Eval("setTimeout(() => { alert('hello'); window.alertDone = true }, 0)")
		evaluated <- err
	}()
	// The sheet takes a while: beginSheetModalForWindow: animates it in
	// before it returns, and the main thread runs nothing else meanwhile.
	eventually(t, "the alert sheet", func() bool {
		ok, _ := endSheet(w)
		return ok
	})
	eventually(t, "the Eval to return after the alert was dismissed", func() bool { return len(evaluated) > 0 })
	if err := <-evaluated; err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, "window.alertDone")
}

func TestWindowOpenAllowed(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300})
	created := make(chan *mygo.Window, 1)
	off := mygo.App.OnWindowCreated(func(c *mygo.Window) { created <- c })
	defer off()
	w.Page().SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
		return &mygo.WindowOptions{Width: 320, Height: 240}
	})
	if err := w.Page().LoadURL("app://localhost/"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, "window.run")
	if _, err := w.Page().Eval("void window.open('app://localhost/?child=1')"); err != nil {
		t.Fatal(err)
	}
	var child *mygo.Window
	select {
	case child = <-created:
	case <-time.After(wait.Guard):
		t.Fatal("child window not created")
	}
	defer child.Destroy()
	waitFor(t, child, "window.run && location.search === '?child=1'")
	// The child has its own bridge: calls identify the child window.
	same, err := mygo.EvalAs[bool](child.Page(), "mygo.call('Greeter.WindowID').then(id => id === mygo.windowId)")
	if err != nil || !same {
		t.Errorf("call from child: %v, %v", same, err)
	}
	if id, _ := mygo.EvalAs[int](child.Page(), "mygo.windowId"); id != child.ID() {
		t.Errorf("child bridge reports window %d, want %d", id, child.ID())
	}
	// On Linux new windows are independent pages (see Page.SetWindowOpenHandler).
	if opener, _ := mygo.EvalAs[bool](child.Page(), "window.opener !== null"); !opener && (runtime.GOOS == "darwin" || runtime.GOOS == "windows") {
		t.Error("window.opener is not set")
	}
}

func TestClick(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300})
	w.Page().LoadHTML(`<body style="margin:0"><button id="b" style="width:200px;height:100px" onclick="window.clicked=(window.clicked||0)+1">x</button></body>`, "")
	waitFor(t, w, "document.getElementById('b')")
	// A user clicks the window of the app in front. A click in a window
	// that is not key yet, or of an app another app took the foreground
	// from, is a first click, which WebKit does not give the page.
	w.Focus()
	eventually(t, "the window focused", w.IsFocused)
	if !click(w, 50, 50) {
		t.Skip("click automation not available on this platform")
	}
	click(w, 60, 40)
	waitFor(t, w, "window.clicked === 2")

	// Clicking a drag region of a frameless window starts a native drag.
	f := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300, Frameless: true})
	f.Page().LoadHTML(`<body style="margin:0"><div id="bar" style="--app-region:drag;height:40px" onmousedown="window.pressed=true"></div></body>`, "")
	waitFor(t, f, "document.getElementById('bar')")
	f.Focus()
	eventually(t, "the frameless window focused", f.IsFocused)
	click(f, 100, 20)
	waitFor(t, f, "window.pressed === true")
	if !f.IsVisible() {
		t.Error("frameless window disappeared after a drag click")
	}
}

func TestFirstClick(t *testing.T) {
	w := newWindow(t, mygo.WindowOptions{Width: 400, Height: 300})
	w.Page().LoadHTML(`<body style="margin:0"><button id="b" style="width:200px;height:100px" onclick="window.clicked=(window.clicked||0)+1">x</button></body>`, "")
	waitFor(t, w, "document.getElementById('b')")
	other := newWindow(t, mygo.WindowOptions{Width: 200, Height: 150, X: 600, Y: 400})
	other.Focus()
	eventually(t, "the other window focused", other.IsFocused)
	if w.IsFocused() {
		t.Skip("the page's window stayed key")
	}
	if !appClick(w, 50, 50) {
		t.Skip("click automation not available on this platform")
	}
	waitFor(t, w, "window.clicked === 1")
}

func deviceScale(w *mygo.Window) float64 {
	b := w.Bounds()
	return mygo.Screen.DisplayNearestPoint(mygo.Point{X: b.X + b.Width/2, Y: b.Y + b.Height/2}).ScaleFactor
}

type accessNode struct{ role, label, value string }
