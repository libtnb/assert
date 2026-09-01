// Package must provides fatal, generics-first test assertions: a failed
// assertion stops the test immediately, like testify's require. The
// non-fatal twin lives in the sibling check package.
//
// Values are compared left to right as (got, want). Types that define
// domain equality through an Equal method — time.Time, netip.Addr — are
// compared through it, so monotonic-clock times compare the way the
// standard library intends.
package must

import (
	"time"

	"cmp"

	gocmp "github.com/google/go-cmp/cmp"

	"github.com/libtnb/assert/internal/verify"
)

// TB is the subset of testing.TB the assertions need. *testing.T and
// *testing.B satisfy it, and so can harnesses outside go test.
type TB = verify.TB

// Msg is a preformatted failure message for the msgAndArgs tail; plain
// arguments are space-joined verbatim.
type Msg = verify.Msg

// Msgf formats a failure message with vet-checked printf semantics.
func Msgf(format string, args ...any) Msg {
	return verify.Msgf(format, args...)
}

// Equal fails the test unless got equals want: through the type's Equal
// method when it has one, through == otherwise.
func Equal[T comparable](t TB, got, want T, msgAndArgs ...any) {
	t.Helper()
	verify.Equal(t, true, got, want, msgAndArgs)
}

// NotEqual fails the test when got equals want.
func NotEqual[T comparable](t TB, got, want T, msgAndArgs ...any) {
	t.Helper()
	verify.NotEqual(t, true, got, want, msgAndArgs)
}

// DeepEqual fails the test unless got and want are equal under go-cmp,
// printing the structural diff. Options handle unexported fields and
// custom semantics (cmpopts.IgnoreUnexported, cmpopts.EquateErrors, ...).
func DeepEqual[T any](t TB, got, want T, opts ...gocmp.Option) {
	t.Helper()
	verify.DeepEqual(t, true, got, want, opts)
}

// NoError fails the test when err is non-nil.
func NoError(t TB, err error, msgAndArgs ...any) {
	t.Helper()
	verify.NoError(t, true, err, msgAndArgs)
}

// Error fails the test when err is nil.
func Error(t TB, err error, msgAndArgs ...any) {
	t.Helper()
	verify.Error(t, true, err, msgAndArgs)
}

// ErrorIs fails the test unless errors.Is(err, target).
func ErrorIs(t TB, err, target error, msgAndArgs ...any) {
	t.Helper()
	verify.ErrorIs(t, true, err, target, msgAndArgs)
}

// ErrorNotIs fails the test when errors.Is(err, target).
func ErrorNotIs(t TB, err, target error, msgAndArgs ...any) {
	t.Helper()
	verify.ErrorNotIs(t, true, err, target, msgAndArgs)
}

// ErrorAs fails the test unless errors.As(err, target).
func ErrorAs(t TB, err error, target any, msgAndArgs ...any) {
	t.Helper()
	verify.ErrorAs(t, true, err, target, msgAndArgs)
}

// ErrorContains fails the test unless err is non-nil and its text
// contains substr.
func ErrorContains(t TB, err error, substr string, msgAndArgs ...any) {
	t.Helper()
	verify.ErrorContains(t, true, err, substr, msgAndArgs)
}

// ErrorEqual fails the test unless err is non-nil and its text equals want.
func ErrorEqual(t TB, err error, want string, msgAndArgs ...any) {
	t.Helper()
	verify.ErrorEqual(t, true, err, want, msgAndArgs)
}

// True fails the test when v is false.
func True(t TB, v bool, msgAndArgs ...any) {
	t.Helper()
	verify.True(t, true, v, msgAndArgs)
}

// False fails the test when v is true.
func False(t TB, v bool, msgAndArgs ...any) {
	t.Helper()
	verify.False(t, true, v, msgAndArgs)
}

// Nil fails the test unless v is nil; a typed nil pointer, slice, map,
// channel or function counts as nil.
func Nil(t TB, v any, msgAndArgs ...any) {
	t.Helper()
	verify.Nil(t, true, v, msgAndArgs)
}

// NotNil fails the test when v is nil.
func NotNil(t TB, v any, msgAndArgs ...any) {
	t.Helper()
	verify.NotNil(t, true, v, msgAndArgs)
}

// Zero fails the test unless v is its type's zero value; an IsZero
// method wins when the type has one.
func Zero(t TB, v any, msgAndArgs ...any) {
	t.Helper()
	verify.Zero(t, true, v, msgAndArgs)
}

// NotZero fails the test when v is its type's zero value.
func NotZero(t TB, v any, msgAndArgs ...any) {
	t.Helper()
	verify.NotZero(t, true, v, msgAndArgs)
}

// Len fails the test unless v (a string, slice, array, map or channel)
// has length want.
func Len(t TB, v any, want int, msgAndArgs ...any) {
	t.Helper()
	verify.Len(t, true, v, want, msgAndArgs)
}

// Empty fails the test unless v is a zero-length string, slice, array,
// map or channel; scalars belong to Zero.
func Empty(t TB, v any, msgAndArgs ...any) {
	t.Helper()
	verify.Empty(t, true, v, msgAndArgs)
}

// NotEmpty fails the test unless v is a non-empty string, slice, array,
// map or channel; scalars belong to NotZero.
func NotEmpty(t TB, v any, msgAndArgs ...any) {
	t.Helper()
	verify.NotEmpty(t, true, v, msgAndArgs)
}

// Contains fails the test unless s contains substr.
func Contains(t TB, s, substr string, msgAndArgs ...any) {
	t.Helper()
	verify.Contains(t, true, s, substr, msgAndArgs)
}

// NotContains fails the test when s contains substr.
func NotContains(t TB, s, substr string, msgAndArgs ...any) {
	t.Helper()
	verify.NotContains(t, true, s, substr, msgAndArgs)
}

// SliceContains fails the test unless s contains want.
func SliceContains[E comparable](t TB, s []E, want E, msgAndArgs ...any) {
	t.Helper()
	verify.SliceContains(t, true, s, want, msgAndArgs)
}

// SliceNotContains fails the test when s contains want.
func SliceNotContains[E comparable](t TB, s []E, want E, msgAndArgs ...any) {
	t.Helper()
	verify.SliceNotContains(t, true, s, want, msgAndArgs)
}

// MapContainsKey fails the test unless m has the key.
func MapContainsKey[M ~map[K]V, K comparable, V any](t TB, m M, key K, msgAndArgs ...any) {
	t.Helper()
	verify.MapContainsKey(t, true, m, key, msgAndArgs)
}

// MapNotContainsKey fails the test when m has the key.
func MapNotContainsKey[M ~map[K]V, K comparable, V any](t TB, m M, key K, msgAndArgs ...any) {
	t.Helper()
	verify.MapNotContainsKey(t, true, m, key, msgAndArgs)
}

// Greater fails the test unless got > bound.
func Greater[T cmp.Ordered](t TB, got, bound T, msgAndArgs ...any) {
	t.Helper()
	verify.Ordered(t, true, got > bound, ">", got, bound, msgAndArgs)
}

// GreaterOrEqual fails the test unless got >= bound.
func GreaterOrEqual[T cmp.Ordered](t TB, got, bound T, msgAndArgs ...any) {
	t.Helper()
	verify.Ordered(t, true, got >= bound, ">=", got, bound, msgAndArgs)
}

// Less fails the test unless got < bound.
func Less[T cmp.Ordered](t TB, got, bound T, msgAndArgs ...any) {
	t.Helper()
	verify.Ordered(t, true, got < bound, "<", got, bound, msgAndArgs)
}

// LessOrEqual fails the test unless got <= bound.
func LessOrEqual[T cmp.Ordered](t TB, got, bound T, msgAndArgs ...any) {
	t.Helper()
	verify.Ordered(t, true, got <= bound, "<=", got, bound, msgAndArgs)
}

// Panics fails the test unless fn panics.
func Panics(t TB, fn func(), msgAndArgs ...any) {
	t.Helper()
	verify.Panics(t, true, fn, msgAndArgs)
}

// NotPanics fails the test when fn panics.
func NotPanics(t TB, fn func(), msgAndArgs ...any) {
	t.Helper()
	verify.NotPanics(t, true, fn, msgAndArgs)
}

// EventuallyOption tunes Eventually's polling.
type EventuallyOption = verify.EventuallyOption

// Timeout bounds Eventually's whole wait; the default is one second.
func Timeout(d time.Duration) EventuallyOption {
	return verify.Timeout(d)
}

// Tick sets Eventually's polling interval; the default is ten
// milliseconds.
func Tick(d time.Duration) EventuallyOption {
	return verify.Tick(d)
}

// Eventually polls cond on the calling goroutine until it returns true,
// failing once the timeout elapses. The two knobs are typed options, so
// they cannot be transposed.
func Eventually(t TB, cond func() bool, opts ...EventuallyOption) {
	t.Helper()
	verify.Eventually(t, true, cond, opts)
}
