package ui

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/internal/wait"
)

type fakeFetchReq[K, T any] struct {
	key   K
	ctx   context.Context
	reply chan fakeFetchRes[T]
}

type fakeFetchRes[T any] struct {
	val T
	err error
}

// A resource loads off the main thread, shows Loading while in flight,
// keeps the previous value while reloading, cancels the prior fetch on
// source change, and ignores stale results.
func TestResourceLoadCancelAndStale(t *testing.T) {
	started := make(chan fakeFetchReq[int, string], 4)
	id := NewSignal(1)
	var res *Resource[string]
	tt := NewTester(func() {
		res = NewResource(id.Get, func(ctx context.Context, k int) (string, error) {
			req := fakeFetchReq[int, string]{key: k, ctx: ctx, reply: make(chan fakeFetchRes[string], 1)}
			started <- req
			r := <-req.reply
			return r.val, r.err
		})
		Show(res.Loading, func() { Text("loading") })
		Show(res.Ready, func() { Text(res.Value) })
	}, 200, 200)

	req1 := wait.For(t, "first fetch started", started)
	if req1.key != 1 {
		t.Fatalf("first key = %d, want 1", req1.key)
	}
	if !tt.HasText("loading") || tt.HasText("user-1") {
		t.Fatalf("texts while loading: %q", tt.Texts())
	}

	// Finish first fetch.
	req1.reply <- fakeFetchRes[string]{val: "user-1"}
	wait.Until(t, "first result posted", tt.h.pending)
	tt.Frame()
	if want := []string{"user-1"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts after first load: %q, want %q", tt.Texts(), want)
	}

	// Change source: cancels req1 (already done), starts req2, keeps user-1 while loading.
	id.Set(2)
	tt.Frame()
	req2 := wait.For(t, "second fetch started", started)
	if req2.key != 2 {
		t.Fatalf("second key = %d, want 2", req2.key)
	}
	if want := []string{"loading", "user-1"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts while reloading: %q, want %q", tt.Texts(), want)
	}

	// Change source again while req2 is still in flight: req2's context is canceled.
	id.Set(3)
	tt.Frame()
	wait.For(t, "req2 canceled", req2.ctx.Done())
	req3 := wait.For(t, "third fetch started", started)
	if req3.key != 3 {
		t.Fatalf("third key = %d, want 3", req3.key)
	}

	// Even if req2 finishes and posts now, its stale result is ignored.
	req2.reply <- fakeFetchRes[string]{val: "user-2-stale"}
	wait.Until(t, "stale result posted", tt.h.pending)
	tt.Frame()
	if want := []string{"loading", "user-1"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("stale result leaked: %q, want %q", tt.Texts(), want)
	}

	// req3 finishes and wins.
	req3.reply <- fakeFetchRes[string]{val: "user-3"}
	wait.Until(t, "third result posted", tt.h.pending)
	tt.Frame()
	if want := []string{"user-3"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts after third load: %q, want %q", tt.Texts(), want)
	}
}

// Errors show through Err while keeping the previous Value; Refetch
// clears the error and fetches again; Mutate sets the value locally.
func TestResourceErrorRefetchAndMutate(t *testing.T) {
	started := make(chan fakeFetchReq[int, string], 4)
	id := NewSignal(1)
	var res *Resource[string]
	tt := NewTester(func() {
		res = NewResource(id.Get, func(ctx context.Context, k int) (string, error) {
			req := fakeFetchReq[int, string]{key: k, ctx: ctx, reply: make(chan fakeFetchRes[string], 1)}
			started <- req
			r := <-req.reply
			return r.val, r.err
		})
		Show(res.Loading, func() { Text("loading") })
		Show(func() bool { return res.Err() != nil }, func() {
			Text(func() string {
				if err := res.Err(); err != nil {
					return "err: " + err.Error()
				}
				return ""
			})
		})
		Show(res.Ready, func() { Text(res.Value) })
	}, 200, 200)

	req1 := wait.For(t, "fetch 1", started)
	req1.reply <- fakeFetchRes[string]{val: "ok"}
	wait.Until(t, "post 1", tt.h.pending)
	tt.Frame()

	// Refetch fails: keeps "ok", sets Err.
	res.Refetch()
	tt.Frame()
	req2 := wait.For(t, "fetch 2", started)
	boom := errors.New("network down")
	req2.reply <- fakeFetchRes[string]{err: boom}
	wait.Until(t, "post 2", tt.h.pending)
	tt.Frame()
	if !errors.Is(res.Err(), boom) {
		t.Fatalf("Err() = %v, want %v", res.Err(), boom)
	}
	if want := []string{"err: network down", "ok"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts after error: %q, want %q", tt.Texts(), want)
	}

	// Mutate updates Value optimistically and clears Err without fetching.
	res.Mutate("local")
	tt.Frame()
	if want := []string{"local"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts after Mutate: %q, want %q", tt.Texts(), want)
	}
	select {
	case req := <-started:
		t.Fatalf("Mutate started a fetch: %+v", req)
	default:
	}

	// Refetch clears Err and starts a new fetch.
	res.Refetch()
	tt.Frame()
	req3 := wait.For(t, "fetch 3", started)
	if want := []string{"loading", "local"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts during refetch: %q, want %q", tt.Texts(), want)
	}
	req3.reply <- fakeFetchRes[string]{val: "fresh"}
	wait.Until(t, "post 3", tt.h.pending)
	tt.Frame()
	if want := []string{"fresh"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts after refetch: %q, want %q", tt.Texts(), want)
	}
}

// A panic inside fetch is caught as a *PanicError and surfaced through Err.
func TestResourceFetchPanic(t *testing.T) {
	done := make(chan struct{})
	var res *Resource[string]
	tt := NewTester(func() {
		res = NewResource(func() int { return 1 }, func(ctx context.Context, _ int) (string, error) {
			defer close(done)
			panic("fetch blew up")
		})
		Show(func() bool { return res.Err() != nil }, func() {
			Text(func() string {
				if err := res.Err(); err != nil {
					return err.Error()
				}
				return ""
			})
		})
	}, 200, 200)
	wait.For(t, "fetch panic finished", done)
	wait.Until(t, "panic posted", tt.h.pending)
	tt.Frame()
	var pe *PanicError
	if !errors.As(res.Err(), &pe) || pe.Value != "fetch blew up" || !strings.Contains(string(pe.Stack), "resource_test.go") {
		t.Fatalf("Err() = %#v, want *PanicError with stack", res.Err())
	}
	if want := []string{"fetch blew up"}; !slices.Equal(tt.Texts(), want) {
		t.Fatalf("texts = %q, want %q", tt.Texts(), want)
	}
}

// Disposing the component cancels the in-flight fetch and drops its post.
func TestResourceDisposeCancels(t *testing.T) {
	started := make(chan fakeFetchReq[struct{}, string], 2)
	show := NewSignal(true)
	tt := NewTester(func() {
		Show(show, func() {
			r := NewResource[struct{}, string](nil, func(ctx context.Context, _ struct{}) (string, error) {
				req := fakeFetchReq[struct{}, string]{ctx: ctx, reply: make(chan fakeFetchRes[string], 1)}
				started <- req
				res := <-req.reply
				return res.val, res.err
			})
			Text(r.Value)
		})
	}, 200, 200)
	req := wait.For(t, "fetch started", started)
	show.Set(false)
	tt.Frame()
	wait.For(t, "fetch canceled on dispose", req.ctx.Done())
	req.reply <- fakeFetchRes[string]{val: "late"}
	wait.Until(t, "late post arrived", tt.h.pending)
	tt.Frame()
	if len(tt.Texts()) != 0 {
		t.Fatalf("texts after dispose = %q, want empty", tt.Texts())
	}
}

// NewResourceFunc compares non-comparable inputs with equal and skips
// refetching when equal reports no change.
func TestResourceFuncEqual(t *testing.T) {
	started := make(chan fakeFetchReq[[]string, int], 4)
	tags := NewSignalFunc([]string{"a", "b"}, nil)
	var res *Resource[int]
	tt := NewTester(func() {
		res = NewResourceFunc(tags.Get, func(ctx context.Context, list []string) (int, error) {
			req := fakeFetchReq[[]string, int]{key: slices.Clone(list), ctx: ctx, reply: make(chan fakeFetchRes[int], 1)}
			started <- req
			r := <-req.reply
			return r.val, r.err
		}, slices.Equal)
		Text(func() string { return strconv.Itoa(res.Value()) })
	}, 200, 200)
	req1 := wait.For(t, "first fetch", started)
	req1.reply <- fakeFetchRes[int]{val: 2}
	wait.Until(t, "post 1", tt.h.pending)
	tt.Frame()

	// Setting an equal slice must not start a new fetch.
	tags.Set([]string{"a", "b"})
	tt.Frame()
	select {
	case req := <-started:
		t.Fatalf("equal slice started a fetch: %+v", req)
	default:
	}

	// Setting a different slice starts a new fetch.
	tags.Set([]string{"a", "b", "c"})
	tt.Frame()
	req2 := wait.For(t, "second fetch", started)
	req2.reply <- fakeFetchRes[int]{val: 3}
	wait.Until(t, "post 2", tt.h.pending)
	tt.Frame()
	if res.Value() != 3 {
		t.Fatalf("Value() = %d, want 3", res.Value())
	}
}

func TestResourceOutsideWindowPanics(t *testing.T) {
	got := panicText(func() {
		NewResource(func() int { return 0 }, func(ctx context.Context, _ int) (int, error) { return 0, nil })
	})
	if !strings.Contains(got, "ui.NewResource called outside a window") {
		t.Errorf("panic = %q, want ui.NewResource called outside a window", got)
	}
}
