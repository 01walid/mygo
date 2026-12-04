package ui

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestForRowPanicGoes(t *testing.T) {
	items := NewSignalFunc([]string{"a", "bad", "c"}, slices.Equal)
	cleanups := 0
	tt := NewTester(func() {
		Errored(func(err error, _ func()) { Text("failed: " + err.Error()) }, func() {
			For(items, func(s string) string { return s }, func(s string) {
				OnCleanup(func() { cleanups++ })
				Text(s)
				if s == "bad" {
					panic("bad row")
				}
			})
		})
	}, 200, 200)
	if want := []string{"failed: bad row"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts %q, want %q", tt.Texts(), want)
	}
	if cleanups != 1 {
		t.Errorf("%d cleanups ran as the row that panicked went, want 1", cleanups)
	}
	items.Set([]string{"a", "c"})
	tt.Frame()
	if want := []string{"a", "c"}; !slices.Equal(tt.Texts(), want) {
		t.Errorf("texts %q once the bad row went, want %q", tt.Texts(), want)
	}
}

func TestShowBranchPanicReset(t *testing.T) {
	bad := true
	on := NewSignal(true)
	var reset func()
	tt := NewTester(func() {
		Errored(func(err error, r func()) { reset = r; Text("failed") }, func() {
			Show(on, func() {
				Text("half")
				if bad {
					panic("boom")
				}
				Text("whole")
			})
		})
	}, 200, 200)
	if want := []string{"failed"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts %q, want %q", tt.Texts(), want)
	}
	bad = false
	reset()
	tt.Frame()
	if want := []string{"half", "whole"}; !slices.Equal(tt.Texts(), want) {
		t.Errorf("texts %q after reset, want %q", tt.Texts(), want)
	}
}

func TestShowKeptOnRecovery(t *testing.T) {
	f := newFetcher()
	key := NewSignal("a")
	made := 0
	tt := NewTester(func() {
		Errored(func(err error, _ func()) { Text("failed") }, func() {
			a := NewAsync(key.Get, f.fetch)
			Show(func() bool { return a.Get() != "" }, func() {
				made++
				Text("shown")
			})
		})
	}, 200, 200)
	land(t, tt, f.next(t), fetchReply{v: "x"})
	key.Set("b")
	tt.Frame()
	land(t, tt, f.next(t), fetchReply{err: errors.New("boom")})
	if want := []string{"failed"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts %q, want %q", tt.Texts(), want)
	}
	key.Set("c")
	tt.Frame()
	land(t, tt, f.next(t), fetchReply{v: "y"})
	if want := []string{"shown"}; !slices.Equal(tt.Texts(), want) || made != 1 {
		t.Errorf("texts %q, made %d times; want %q, once", tt.Texts(), made, want)
	}
}

func TestAsyncInHandlerPanics(t *testing.T) {
	f := newFetcher()
	var got string
	tt := NewTester(func() {
		Button("load").OnClick(func() { got = panicText(func() { NewAsync(nil, f.fetch) }) })
	}, 200, 200)
	tt.Click("load")
	if !strings.Contains(got, "outside a component") {
		t.Errorf("panic %q, want it to say outside a component", got)
	}
	f.none(t)
}

func TestLoadingInsideErroredRetries(t *testing.T) {
	f := newFetcher()
	var reset func()
	tt := NewTester(func() {
		Errored(func(err error, r func()) { reset = r; Text("failed: " + err.Error()) }, func() {
			Loading(func() { Text("loading") }, func() {
				a := NewAsync(nil, f.fetch)
				Text(a.Get)
			})
		})
	}, 200, 200)
	land(t, tt, f.next(t), fetchReply{err: errors.New("boom")})
	if want := []string{"failed: boom"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts %q, want %q", tt.Texts(), want)
	}
	reset()
	tt.Frame()
	c := f.next(t)
	if want := []string{"loading"}; !slices.Equal(tt.Texts(), want) {
		t.Errorf("texts %q while retrying, want %q", tt.Texts(), want)
	}
	land(t, tt, c, fetchReply{v: "ok"})
	if want := []string{"ok"}; !slices.Equal(tt.Texts(), want) {
		t.Errorf("texts %q once it landed, want %q", tt.Texts(), want)
	}
}

func TestErroredResetAsksOnce(t *testing.T) {
	f := newFetcher()
	var reset func()
	tt := NewTester(func() {
		Errored(func(err error, r func()) { reset = r; Text("failed") }, func() {
			a := NewAsync(nil, f.fetch)
			m := NewMemo(func() string { return strings.ToUpper(a.Get()) })
			Text(m.Get)
			Text(func() string { return a.Get() + "!" })
		})
	}, 200, 200)
	land(t, tt, f.next(t), fetchReply{err: errors.New("boom")})
	reset()
	tt.Frame()
	c := f.next(t)
	f.none(t)
	land(t, tt, c, fetchReply{v: "x"})
	if want := []string{"X", "x!"}; !slices.Equal(tt.Texts(), want) {
		t.Errorf("texts %q, want %q", tt.Texts(), want)
	}
}

func TestDialogHiddenWithContent(t *testing.T) {
	n := NewSignal(1)
	open := NewSignal(true)
	clicked := 0
	tt := NewTester(func() {
		Errored(func(err error, _ func()) {
			Button("retry").OnClick(func() { clicked++ })
		}, func() {
			Text(func() string {
				if n.Get() < 0 {
					panic("negative")
				}
				return "content"
			})
			Dialog(open, func(panel Element) { Text("dialog") })
		})
	}, 300, 300)
	if !tt.HasText("dialog") {
		t.Fatalf("texts %q, want the dialog", tt.Texts())
	}
	n.Set(-1)
	tt.Frame()
	if tt.HasText("dialog") {
		t.Errorf("texts %q: the dialog shows over the fallback", tt.Texts())
	}
	if err := tt.Click("retry"); err != nil {
		t.Fatal(err)
	}
	if clicked != 1 {
		t.Error("the fallback's button did not take the click")
	}
	if !open.Peek() {
		t.Error("the click dismissed the hidden dialog")
	}
	n.Set(2)
	tt.Frame()
	if want := []string{"content", "dialog"}; !slices.Equal(tt.Texts(), want) {
		t.Errorf("texts %q once healed, want %q", tt.Texts(), want)
	}
}

func TestRefreshBeforeKey(t *testing.T) {
	f := newFetcher()
	keyF := newFetcher()
	var a *Async[string]
	tt := NewTester(func() {
		key := NewAsync(nil, keyF.fetch)
		a = NewAsync(key.Get, f.fetch)
		Button("reload").OnClick(func() { Refresh(a) })
		Button("nil").OnClick(func() { Refresh[string](nil); Refresh(&Async[string]{}) })
	}, 200, 200)
	tt.Click("reload")
	f.none(t)
	tt.Click("nil")
	land(t, tt, keyF.next(t), fetchReply{v: "k"})
	if c := f.next(t); c.key != "k" {
		t.Errorf("fetched %q, want k", c.key)
	}
	f.none(t)
}

func TestErroredResetAfterUnmount(t *testing.T) {
	show := NewSignal(true)
	var reset func()
	made := 0
	tt := NewTester(func() {
		Show(show, func() {
			Errored(func(err error, r func()) { reset = r; Text("failed") }, func() {
				made++
				panic("boom")
			})
		})
	}, 200, 200)
	show.Set(false)
	tt.Frame()
	reset()
	tt.Frame()
	if made != 1 || len(tt.Texts()) != 0 {
		t.Errorf("made %d times, texts %q; want once and none", made, tt.Texts())
	}
}

func TestLoadingFallbackPanicRetry(t *testing.T) {
	f := newFetcher()
	bad := true
	var reset func()
	tt := NewTester(func() {
		Errored(func(err error, r func()) { reset = r; Text("failed") }, func() {
			Loading(func() {
				Text("loading")
				if bad {
					panic("fallback")
				}
			}, func() {
				a := NewAsync(nil, f.fetch)
				Text(a.Get)
			})
		})
	}, 200, 200)
	if want := []string{"failed"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts %q, want %q", tt.Texts(), want)
	}
	bad = false
	reset()
	tt.Frame()
	if want := []string{"loading"}; !slices.Equal(tt.Texts(), want) {
		t.Errorf("texts %q after reset, want %q", tt.Texts(), want)
	}
	f.next(t)
}
