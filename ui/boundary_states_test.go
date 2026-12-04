package ui

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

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
