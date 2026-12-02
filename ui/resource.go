package ui

import (
	"context"

	"github.com/egoist/mygo/internal/reactive"
)

// Resource holds a value fetched off the main thread, as from a server,
// database or file: its latest value, whether a fetch is in flight, and
// the error of the last one. All three are tracked reads, so elements
// and memos update as the fetch runs and finishes.
//
// Made inside a component, Show, For or Dynamic, a Resource cancels its
// in-flight fetch when what it watches changes and when its component
// goes.
type Resource[T any] struct {
	val     *Signal[T]
	loading *Signal[bool]
	ready   *Signal[bool]
	err     *Signal[error]
	gen     *Signal[int]
}

// NewResource fetches a value off the main thread now and whenever
// source's value changes (==). source runs tracked on the main thread
// to read the fetch's inputs; fetch runs untracked on its own goroutine
// with a context canceled when source changes, Refetch is called, or
// the component goes. Its result is posted back to the window's main
// thread. If fetch panics, Err returns a *PanicError with the stack.
//
// Pass nil for source when the fetch has no inputs and runs once on
// mount and on Refetch.
func NewResource[K comparable, T any](source func() K, fetch func(ctx context.Context, key K) (T, error)) *Resource[T] {
	return newResource(source, fetch, func(a, b K) bool { return a == b })
}

// NewResourceFunc is NewResource for input types == does not compare:
// a new fetch starts when equal reports the inputs changed, or on every
// change to what source reads when equal is nil.
func NewResourceFunc[K any, T any](source func() K, fetch func(ctx context.Context, key K) (T, error), equal func(a, b K) bool) *Resource[T] {
	return newResource(source, fetch, equal)
}

type resourceInput[K any] struct {
	key K
	gen int
}

func newResource[K any, T any](source func() K, fetch func(ctx context.Context, key K) (T, error), equal func(a, b K) bool) *Resource[T] {
	if top == &outside {
		panic("ui.NewResource called outside a window: make resources in a view, Show, For or Dynamic")
	}
	c := top
	var zero T
	r := &Resource[T]{
		val:     NewSignalFunc(zero, nil),
		loading: NewSignal(false),
		ready:   NewSignal(false),
		err:     NewSignalFunc[error](nil, func(a, b error) bool { return a == nil && b == nil }),
		gen:     NewSignal(0),
	}

	// Main-thread state: only read and written in apply, cleanup and Post.
	var seq uint64
	var cancel context.CancelFunc
	var disposed bool

	reactive.OnCleanup(func() {
		disposed = true
		seq++
		if cancel != nil {
			cancel()
			cancel = nil
		}
	})

	inputEqual := func(a, b resourceInput[K]) bool {
		if a.gen != b.gen {
			return false
		}
		if equal == nil {
			return false
		}
		return equal(a.key, b.key)
	}

	reactive.NewWatch(func() resourceInput[K] {
		defer c.enter()()
		var k K
		if source != nil {
			k = source()
		}
		return resourceInput[K]{key: k, gen: r.gen.Get()}
	}, func(in, _ resourceInput[K]) {
		if disposed {
			return
		}
		if cancel != nil {
			cancel()
		}
		seq++
		mySeq := seq
		ctx, cancelFn := context.WithCancel(context.Background())
		cancel = cancelFn
		r.loading.Set(true)
		r.err.Set(nil)

		go func(key K, mySeq uint64, ctx context.Context, cancelFn context.CancelFunc) {
			var v T
			var err error
			func() {
				defer func() {
					if rec := recover(); rec != nil {
						err = panicError(rec)
					}
				}()
				v, err = fetch(ctx, key)
			}()
			cancelFn()
			c.Post(func() {
				if disposed || seq != mySeq {
					return
				}
				cancel = nil
				Batch(func() {
					if err != nil {
						r.err.Set(err)
					} else {
						r.val.Set(v)
						r.ready.Set(true)
						r.err.Set(nil)
					}
					r.loading.Set(false)
				})
			})
		}(in.key, mySeq, ctx, cancelFn)
	}, inputEqual)

	return r
}

// Value returns the latest loaded or mutated value, tracked. It keeps
// the previous value while a new fetch is in flight, and returns the
// zero value until a fetch succeeds or Mutate is called.
func (r *Resource[T]) Value() T { return r.val.Get() }

// Loading reports whether a fetch is in flight, tracked.
func (r *Resource[T]) Loading() bool { return r.loading.Get() }

// Ready reports whether Value holds a loaded or mutated value, tracked,
// so a zero value that loaded can be told apart from one not yet loaded.
func (r *Resource[T]) Ready() bool { return r.ready.Get() }

// Err returns the error from the last finished fetch, tracked, or nil
// while a fetch is in flight or after one succeeds.
func (r *Resource[T]) Err() error { return r.err.Get() }

// Refetch starts a new fetch with the current source value, canceling
// any fetch in flight.
func (r *Resource[T]) Refetch() {
	r.gen.Set(r.gen.Peek() + 1)
}

// Mutate sets the resource's value locally without fetching, as for an
// optimistic update, and clears any error.
func (r *Resource[T]) Mutate(v T) {
	Batch(func() {
		r.val.Set(v)
		r.ready.Set(true)
		r.err.Set(nil)
	})
}
