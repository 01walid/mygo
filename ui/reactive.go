package ui

import "github.com/egoist/mygo/internal/reactive"

// Signal holds a value that the elements and memos reading it follow.
// Get reads it, and subscribes what is being bound or computed; Set
// changes it, waking what reads it, once per batch of changes.
type Signal[T any] = reactive.Signal[T]

// Memo is a value derived from signals and other memos, computed when
// read after what it read changed, and only then. What reads it follows
// it only when its value changes.
type Memo[T any] = reactive.Memo[T]

// Reader is a signal or a memo.
type Reader[T any] = reactive.Reader[T]

// Selector tells many readers whether a source equals their key, waking
// only those whose answer changed: when the selection of a list moves,
// two rows change, not all of them.
type Selector[K comparable] = reactive.Selector[K]

// NewSignal returns a signal holding v. Setting an equal value (==) wakes
// nothing.
func NewSignal[T comparable](v T) *Signal[T] { return reactive.NewSignal(v) }

// NewSignalFunc returns a signal holding v, of a type == does not compare,
// as a slice: Set wakes nothing when equal reports the values equal, and
// with a nil equal every Set wakes what reads it.
func NewSignalFunc[T any](v T, equal func(a, b T) bool) *Signal[T] {
	return reactive.NewSignalFunc(v, equal)
}

// NewMemo returns a memo of fn, which lasts as long as the element or
// component making it.
func NewMemo[T comparable](fn func() T) *Memo[T] { return reactive.NewMemo(fn) }

// NewMemoFunc is NewMemo for values == does not compare.
func NewMemoFunc[T any](fn func() T, equal func(a, b T) bool) *Memo[T] {
	return reactive.NewMemoFunc(fn, equal)
}

// NewSelector returns a selector of src.
func NewSelector[K comparable](src Reader[K]) *Selector[K] { return reactive.NewSelector(src) }

// Effect runs fn now and again whenever what it read changes, for as long
// as the component making it lasts. It is for what the interface does
// outside itself, as saving a document; what an element shows is bound
// with its properties instead. Made in a window, fn runs with the
// window's context current (Current).
func Effect(fn func()) {
	if n := len(current); n > 0 {
		c := current[n-1]
		reactive.NewEffect(func() {
			defer c.enter()()
			fn()
		})
		return
	}
	reactive.NewEffect(fn)
}

// Batch runs fn and then what its changes woke, once each.
func Batch(fn func()) { reactive.Batch(fn) }

// Untrack runs fn without following what it reads.
func Untrack[T any](fn func() T) T { return reactive.Untrack(fn) }

// OnCleanup runs fn when the component, branch or row being made goes.
func OnCleanup(fn func()) { reactive.OnCleanup(fn) }

// anyReader is a signal or memo of any type, as Textf's arguments.
type anyReader interface{ Any() any }

// StringValue is what a string property takes: a string, a function
// returning one, or a signal or memo of one. A string makes no binding.
type StringValue interface {
	~string | func() string | *Signal[string] | *Memo[string]
}

// BoolValue is what a bool property takes, as StringValue is.
type BoolValue interface {
	~bool | func() bool | *Signal[bool] | *Memo[bool]
}

// FloatValue is what a number property takes, as StringValue is.
type FloatValue interface {
	~float32 | ~float64 | ~int | func() float64 | *Signal[float64] | *Memo[float64]
}

// StyleValue is what Style takes: a Style, a function returning one, or a
// signal or memo of one.
type StyleValue interface {
	Style | func() Style | *Signal[Style] | *Memo[Style]
}

// bindValue calls set with v's value now and whenever it changes. A plain
// value makes no binding.
func bindValue[T comparable](v any, set func(T)) {
	switch x := v.(type) {
	case func() T:
		reactive.Bind(x, set)
	case *reactive.Signal[T]:
		reactive.Bind(x.Get, set)
	case *reactive.Memo[T]:
		reactive.Bind(x.Get, set)
	case T:
		set(x)
	}
}

// bindString binds a StringValue.
func bindString[V StringValue](v V, set func(string)) {
	switch x := any(v).(type) {
	case string:
		set(x)
	case func() string, *Signal[string], *Memo[string]:
		bindValue(x, set)
	default:
		// A named string type.
		set(anyString(x))
	}
}

// bindBool binds a BoolValue.
func bindBool[V BoolValue](v V, set func(bool)) {
	switch x := any(v).(type) {
	case bool:
		set(x)
	case func() bool, *Signal[bool], *Memo[bool]:
		bindValue(x, set)
	default:
		set(anyBool(x))
	}
}

// bindFloat binds a FloatValue.
func bindFloat[V FloatValue](v V, set func(float64)) {
	switch x := any(v).(type) {
	case float32:
		set(float64(x))
	case float64:
		set(x)
	case int:
		set(float64(x))
	case func() float64, *Signal[float64], *Memo[float64]:
		bindValue(x, set)
	default:
		set(anyFloat(x))
	}
}
