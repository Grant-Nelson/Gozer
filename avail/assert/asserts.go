package assert

import (
	"cmp"
	"errors"
	"math"
	"sync/atomic"

	"github.com/Grant-Nelson/Gozer/avail/faults"
)

// disableAsserts is used to enable (false, default) / disable (true) the [Assert] methods.
var disableAsserts = &atomic.Bool{}

// Enabled indicates if asserts are enabled or not. Defaults to enabled.
//
// This is useful to ensure that asserts do not panic while in production
// or debugging. This will be checked first to remove as much computation
// as possible when disabled so that the asserts are similar to no-ops.
func Enabled() bool { return !disableAsserts.Load() }

// Enable will enable / disable the [Assert] methods.
//
// This will return a function that when called will reset
// to the enabled state prior to this call, meaning the following
// can be used to temporarily enable or disable with the following:
//
//	defer assert.Enable(true)()
func Enable(enable bool) func() {
	previous := disableAsserts.Swap(!enable)
	return func() { disableAsserts.Store(previous) }
}

var ErrAssert = errors.New(`assert failed`)

// Eq asserts that `a` and `b` are equal, otherwise panics.
func Eq[T comparable](a, b T) {
	if Enabled() && !(a == b) {
		panic(faults.New(`failed equality check`, ErrAssert).
			WithTypeFor[T](`type`).
			With(`first`, a).
			With(`second`, b))
	}
}

// Neq asserts that `a` and `b` are not equal, otherwise panics.
func Neq[T comparable](a, b T) {
	// Note: The `!(a op b)` for the comparable and orderable is
	// to handle NaN correctly when T is a float32 or float64.
	if Enabled() && !(a != b) {
		panic(faults.New(`failed non-equality check`, ErrAssert).
			WithTypeFor[T](`type`).
			With(`first`, a).
			With(`second`, b))
	}
}

// Lt asserts that `a` is less than `b`, otherwise panics.
func Lt[T cmp.Ordered](a, b T) {
	if Enabled() && !(a < b) {
		panic(faults.New(`failed less-than check`, ErrAssert).
			WithTypeFor[T](`type`).
			With(`first`, a).
			With(`second`, b))
	}
}

// Gt asserts that `a` is greater than `b`, otherwise panics.
func Gt[T cmp.Ordered](a, b T) {
	if Enabled() && !(a > b) {
		panic(faults.New(`failed greater-than check`, ErrAssert).
			WithTypeFor[T](`type`).
			With(`first`, a).
			With(`second`, b))
	}
}

// Leq asserts that `a` is less than or equal to `b`, otherwise panics.
func Leq[T cmp.Ordered](a, b T) {
	if Enabled() && !(a <= b) {
		panic(faults.New(`failed less-than-or-equal check`, ErrAssert).
			WithTypeFor[T](`type`).
			With(`first`, a).
			With(`second`, b))
	}
}

// Geq asserts that `a` is greater than or equal to `b`, otherwise panics.
func Geq[T cmp.Ordered](a, b T) {
	if Enabled() && !(a >= b) {
		panic(faults.New(`failed greater-than-or-equal check`, ErrAssert).
			WithTypeFor[T](`type`).
			With(`first`, a).
			With(`second`, b))
	}
}

// Range asserts that `a` is between `low` and `high` inclusively, otherwise panics.
// If `low` is greater than `high`, then this assert will not work correctly.
func Range[T cmp.Ordered](a, low, high T) {
	if Enabled() && !(a >= low && a <= high) {
		panic(faults.New(`failed range check`, ErrAssert).
			WithTypeFor[T](`type`).
			With(`value`, a).
			With(`low`, low).
			With(`high`, high))
	}
}

// Epsilon asserts that `a` is less than `epsilon` away from zero, otherwise panics.
// `epsilon` should be greater than zero.
func Epsilon[T ~float32 | ~float64](a, epsilon T) {
	if Enabled() && !(math.Abs(float64(a)) < float64(epsilon)) {
		panic(faults.New(`failed epsilon check`, ErrAssert).
			WithTypeFor[T](`type`).
			With(`value`, a).
			With(`epsilon`, epsilon))
	}
}

// Inf asserts that `a` is an infinite value, otherwise panics.
func Inf[T ~float32 | ~float64](a T) {
	if Enabled() && !math.IsInf(float64(a), 0) {
		panic(faults.New(`failed infinite check`, ErrAssert).
			WithTypeFor[T](`type`).
			With(`value`, a))
	}
}

// NotInf asserts that `a` is not an infinite value, otherwise panics.
func NotInf[T ~float32 | ~float64](a T) {
	if Enabled() && math.IsInf(float64(a), 0) {
		panic(faults.New(`failed not infinite check`, ErrAssert).
			WithTypeFor[T](`type`).
			With(`value`, a))
	}
}

// NaN asserts that `a` is not a number (NaN), otherwise panics.
func NaN[T ~float32 | ~float64](a T) {
	if Enabled() && !math.IsNaN(float64(a)) {
		panic(faults.New(`failed NaN check`, ErrAssert).
			WithTypeFor[T](`type`).
			With(`value`, a))
	}
}

// NotNaN asserts that `a` is a number (not NaN), otherwise panics.
func NotNaN[T ~float32 | ~float64](a T) {
	if Enabled() && math.IsNaN(float64(a)) {
		panic(faults.New(`failed not NaN check`, ErrAssert).
			WithTypeFor[T](`type`).
			With(`value`, a))
	}
}

// Nil asserts that the pointer `a` is nil, otherwise panics.
func Nil[T any, P ~*T](p P) {
	if Enabled() && p != nil {
		panic(faults.New(`failed must be nil check`, ErrAssert).
			WithTypeFor[P](`type`).
			With(`value`, p))
	}
}

// Nil asserts that the interface `a` is nil, otherwise panics.
func NilI(p any) {
	if Enabled() && p != nil {
		panic(faults.New(`failed must be nil check`, ErrAssert).
			WithTypeOf(`type`, p).
			With(`value`, p))
	}
}

// NotNil asserts that the pointer `a` is not nil, otherwise panics.
func NotNil[T any, P ~*T](p P) {
	if Enabled() && p == nil {
		panic(faults.New(`failed not nil check`, ErrAssert).
			WithTypeFor[P](`type`))
	}
}

// NotNilI asserts that interface `a` is not nil, otherwise panics.
func NotNilI(p any) {
	if Enabled() && p == nil {
		panic(faults.New(`failed not nil check`, ErrAssert).
			WithTypeOf(`type`, p))
	}
}

// Zero asserts that `a` is the zero instance of `a`'s type, otherwise panics.
func Zero[T comparable](a T) {
	if Enabled() {
		var zero T
		if a != zero {
			panic(faults.New(`failed must be zero check`, ErrAssert).
				WithTypeFor[T](`type`).
				With(`value`, a))
		}
	}
}

// Nonzero asserts that `a` is not the zero instance of `a`'s type, otherwise panics.
func Nonzero[T comparable](a T) {
	if Enabled() {
		var zero T
		if a == zero {
			panic(faults.New(`failed not zero check`, ErrAssert).
				WithTypeFor[T](`type`).
				With(`value`, a))
		}
	}
}

// Fn asserts that `a` returns true when called, otherwise panics.
// This will run `a` once so will block until `a` finishes.
// If asserts are disabled, then `a` will not be run.
func Fn(a func() bool) {
	if Enabled() && !a() {
		panic(faults.New(`failed function check`, ErrAssert))
	}
}

// True asserts that `a` is true, otherwise panics.
func True(a bool) {
	if Enabled() && !a {
		panic(faults.New(`failed true check`, ErrAssert))
	}
}

// False asserts that `a` is false, otherwise panics.
func False(a bool) {
	if Enabled() && a {
		panic(faults.New(`failed false check`, ErrAssert))
	}
}

// IsType asserts that `a` is the given type, otherwise panics.
func IsType[T any](a any) {
	if Enabled() {
		if _, ok := a.(T); !ok {
			panic(faults.New(`failed type check`, ErrAssert).
				WithTypeOf(`type`, a).
				WithTypeFor[T](`wanted`))
		}
	}
}

// NotType asserts that `a` is the given type, otherwise panics.
func NotType[T any](a any) {
	if Enabled() {
		if _, ok := a.(T); ok {
			panic(faults.New(`failed not type check`, ErrAssert).
				WithTypeOf(`type`, a).
				WithTypeFor[T](`unwanted`))
		}
	}
}

// EmptyStr asserts that `s` is an empty string, otherwise panics.
func EmptyStr[T ~string](s T) {
	if Enabled() {
		if ln := len(s); ln != 0 {
			panic(faults.New(`failed empty string check`, ErrAssert).
				WithTypeFor[T](`type`).
				With(`length`, ln))
		}
	}
}

// NotEmptyStr asserts that `s` is not empty string, otherwise panics.
func NotEmptyStr[T ~string](s T) {
	if Enabled() {
		if ln := len(s); ln == 0 {
			panic(faults.New(`failed not empty string check`, ErrAssert).
				WithTypeFor[T](`type`).
				With(`length`, ln))
		}
	}
}

// StrRange asserts that `s` has a length between `low` and `high` inclusively, otherwise panics.
// If `low` is greater than `high`, then this assert will not work correctly.
func StrRange[T ~string](s T, low, high int) {
	if Enabled() {
		if ln := len(s); ln < low || ln > high {
			panic(faults.New(`failed string length range check`, ErrAssert).
				WithTypeFor[T](`type`).
				With(`length`, ln).
				With(`low`, low).
				With(`high`, high))
		}
	}
}

// StrFewer asserts that the length of `s` is fewer than
// the given maximum length, otherwise panics.
func StrFewer[T ~string](s T, above int) {
	if Enabled() {
		if ln := len(s); ln >= above {
			panic(faults.New(`failed string length is fewer than check`, ErrAssert).
				WithTypeFor[T](`type`).
				With(`length`, ln).
				With(`above`, above))
		}
	}
}

// StrMore asserts that the length of `s` is more than
// the given `below` length, otherwise panics.
func StrMore[T ~string](s T, below int) {
	if Enabled() {
		if ln := len(s); ln <= below {
			panic(faults.New(`failed string length is more than check`, ErrAssert).
				WithTypeFor[T](`type`).
				With(`length`, ln).
				With(`below`, below))
		}
	}
}

// StrLen asserts that `s` is the given expected length, otherwise panics.
func StrLen[T ~string](s T, expected int) {
	if Enabled() {
		if ln := len(s); ln != expected {
			panic(faults.New(`failed string length is equal check`, ErrAssert).
				WithTypeFor[T](`type`).
				With(`length`, ln).
				With(`expected`, expected))
		}
	}
}

// StrNotLen asserts that `s` is not the given unexpected length, otherwise panics.
func StrNotLen[T ~string](s T, unexpected int) {
	if Enabled() {
		if ln := len(s); ln == unexpected {
			panic(faults.New(`failed string length not equal check`, ErrAssert).
				WithTypeFor[T](`type`).
				With(`length`, ln).
				With(`unexpected`, unexpected))
		}
	}
}

// EmptySlice asserts that `s` is empty, otherwise panics.
func EmptySlice[T any, S ~[]T](s S) {
	if Enabled() {
		if ln := len(s); ln != 0 {
			panic(faults.New(`failed empty slice check`, ErrAssert).
				WithTypeFor[S](`type`).
				With(`length`, ln))
		}
	}
}

// NotEmptySlice asserts that `s` is not empty, otherwise panics.
func NotEmptySlice[T any, S ~[]T](s S) {
	if Enabled() {
		if ln := len(s); ln == 0 {
			panic(faults.New(`failed not empty slice check`, ErrAssert).
				WithTypeFor[S](`type`).
				With(`length`, ln))
		}
	}
}

// SliceRange asserts that `s` has a length between `low` and `high` inclusively, otherwise panics.
// If `low` is greater than `high`, then this assert will not work correctly.
func SliceRange[T any, S ~[]T](s S, low, high int) {
	if Enabled() {
		if ln := len(s); ln < low || ln > high {
			panic(faults.New(`failed slice length range check`, ErrAssert).
				WithTypeFor[S](`type`).
				With(`length`, ln).
				With(`low`, low).
				With(`high`, high))
		}
	}
}

// SliceFewer asserts that the length of `s` is fewer than
// the given `above` length, otherwise panics.
func SliceFewer[T any, S ~[]T](s S, above int) {
	if Enabled() {
		if ln := len(s); ln >= above {
			panic(faults.New(`failed slice length is fewer than check`, ErrAssert).
				WithTypeFor[S](`type`).
				With(`length`, ln).
				With(`above`, above))
		}
	}
}

// SliceMore asserts that the length of `s` is more than
// the given `below` length, otherwise panics.
func SliceMore[T any, S ~[]T](s S, below int) {
	if Enabled() {
		if ln := len(s); ln < below {
			panic(faults.New(`failed slice length is more than check`, ErrAssert).
				WithTypeFor[S](`type`).
				With(`length`, ln).
				With(`below`, below))
		}
	}
}

// SliceLen asserts that `s` is the given expected length, otherwise panics.
func SliceLen[T any, S ~[]T](s S, expected int) {
	if Enabled() {
		if ln := len(s); ln != expected {
			panic(faults.New(`failed slice length is equal check`, ErrAssert).
				WithTypeFor[S](`type`).
				With(`length`, ln).
				With(`expected`, expected))
		}
	}
}

// SliceNotLen asserts that `s` is not the given unexpected length, otherwise panics.
func SliceNotLen[T any, S ~[]T](s S, unexpected int) {
	if Enabled() {
		if ln := len(s); ln == unexpected {
			panic(faults.New(`failed slice length not equal check`, ErrAssert).
				WithTypeFor[S](`type`).
				With(`length`, ln).
				With(`unexpected`, unexpected))
		}
	}
}

// EmptyMap asserts that `m` is empty, otherwise panics.
func EmptyMap[K comparable, V any, M ~map[K]V](m M) {
	if Enabled() {
		if ln := len(m); ln != 0 {
			panic(faults.New(`failed empty map check`, ErrAssert).
				WithTypeFor[M](`type`).
				With(`length`, ln))
		}
	}
}

// NotEmptyMap asserts that `m` is not empty, otherwise panics.
func NotEmptyMap[K comparable, V any, M ~map[K]V](m M) {
	if Enabled() {
		if ln := len(m); ln == 0 {
			panic(faults.New(`failed not empty map check`, ErrAssert).
				WithTypeFor[M](`type`).
				With(`length`, ln))
		}
	}
}

// MapRange asserts that `m` has a length between `low` and `high` inclusively, otherwise panics.
// If `low` is greater than `high`, then this assert will not work correctly.
func MapRange[K comparable, V any, M ~map[K]V](m M, low, high int) {
	if Enabled() {
		if ln := len(m); ln < low || ln > high {
			panic(faults.New(`failed map length range check`, ErrAssert).
				WithTypeFor[M](`type`).
				With(`length`, ln).
				With(`low`, low).
				With(`high`, high))
		}
	}
}

// MapFewer asserts that the length of `m` is fewer than
// the given `above` length, otherwise panics.
func MapFewer[K comparable, V any, M ~map[K]V](m M, above int) {
	if Enabled() {
		if ln := len(m); ln >= above {
			panic(faults.New(`failed map length is fewer than check`, ErrAssert).
				WithTypeFor[M](`type`).
				With(`length`, ln).
				With(`above`, above))
		}
	}
}

// MapMore asserts that the length of `m` is more than
// the given `below` length, otherwise panics.
func MapMore[K comparable, V any, M ~map[K]V](m M, below int) {
	if Enabled() {
		if ln := len(m); ln <= below {
			panic(faults.New(`failed map length is more than check`, ErrAssert).
				WithTypeFor[M](`type`).
				With(`length`, ln).
				With(`below`, below))
		}
	}
}

// MapLen asserts that `m` is the given expected length, otherwise panics.
func MapLen[K comparable, V any, M ~map[K]V](m M, expected int) {
	if Enabled() {
		if ln := len(m); ln != expected {
			panic(faults.New(`failed map length is equal check`, ErrAssert).
				WithTypeFor[M](`type`).
				With(`length`, ln).
				With(`expected`, expected))
		}
	}
}

// MapNotLen asserts that `m` is not the given unexpected length, otherwise panics.
func MapNotLen[K comparable, V any, M ~map[K]V](m M, unexpected int) {
	if Enabled() {
		if ln := len(m); ln == unexpected {
			panic(faults.New(`failed map length not equal check`, ErrAssert).
				WithTypeFor[M](`type`).
				With(`length`, ln).
				With(`unexpected`, unexpected))
		}
	}
}
