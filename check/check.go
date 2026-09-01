// Package check provides the non-fatal twin of must: a failed check
// marks the test as failed and lets it continue, like testify's assert.
package check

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

// Equal marks the test failed unless got equals want: through the type's Equal
// method when it has one, through == otherwise.
func Equal[T comparable](t TB, got, want T, msgAndArgs ...any) {
	t.Helper()
	verify.Equal(t, false, got, want, msgAndArgs)
}

// NotEqual marks the test failed when got equals want.
func NotEqual[T comparable](t TB, got, want T, msgAndArgs ...any) {
	t.Helper()
	verify.NotEqual(t, false, got, want, msgAndArgs)
}

// DeepEqual marks the test failed unless got and want are equal under go-cmp,
// printing the structural diff. Options handle unexported fields and
// custom semantics (cmpopts.IgnoreUnexported, cmpopts.EquateErrors, ...).
func DeepEqual[T any](t TB, got, want T, opts ...gocmp.Option) {
	t.Helper()
	verify.DeepEqual(t, false, got, want, opts)
}

// NoError marks the test failed when err is non-nil.
func NoError(t TB, err error, msgAndArgs ...any) {
	t.Helper()
	verify.NoError(t, false, err, msgAndArgs)
}

// Error marks the test failed when err is nil.
func Error(t TB, err error, msgAndArgs ...any) {
	t.Helper()
	verify.Error(t, false, err, msgAndArgs)
}

// ErrorIs marks the test failed unless errors.Is(err, target).
func ErrorIs(t TB, err, target error, msgAndArgs ...any) {
	t.Helper()
	verify.ErrorIs(t, false, err, target, msgAndArgs)
}

// ErrorNotIs marks the test failed when errors.Is(err, target).
func ErrorNotIs(t TB, err, target error, msgAndArgs ...any) {
	t.Helper()
	verify.ErrorNotIs(t, false, err, target, msgAndArgs)
}

// ErrorAs marks the test failed unless errors.As(err, target).
func ErrorAs(t TB, err error, target any, msgAndArgs ...any) {
	t.Helper()
	verify.ErrorAs(t, false, err, target, msgAndArgs)
}

// ErrorContains marks the test failed unless err is non-nil and its text
// contains substr.
func ErrorContains(t TB, err error, substr string, msgAndArgs ...any) {
	t.Helper()
	verify.ErrorContains(t, false, err, substr, msgAndArgs)
}

// ErrorEqual marks the test failed unless err is non-nil and its text equals want.
func ErrorEqual(t TB, err error, want string, msgAndArgs ...any) {
	t.Helper()
	verify.ErrorEqual(t, false, err, want, msgAndArgs)
}

// True marks the test failed when v is false.
func True(t TB, v bool, msgAndArgs ...any) {
	t.Helper()
	verify.True(t, false, v, msgAndArgs)
}

// False marks the test failed when v is true.
func False(t TB, v bool, msgAndArgs ...any) {
	t.Helper()
	verify.False(t, false, v, msgAndArgs)
}

// Nil marks the test failed unless v is nil; a typed nil pointer, slice, map,
// channel or function counts as nil.
func Nil(t TB, v any, msgAndArgs ...any) {
	t.Helper()
	verify.Nil(t, false, v, msgAndArgs)
}

// NotNil marks the test failed when v is nil.
func NotNil(t TB, v any, msgAndArgs ...any) {
	t.Helper()
	verify.NotNil(t, false, v, msgAndArgs)
}

// Zero marks the test failed unless v is its type's zero value; an IsZero
// method wins when the type has one.
func Zero(t TB, v any, msgAndArgs ...any) {
	t.Helper()
	verify.Zero(t, false, v, msgAndArgs)
}

// NotZero marks the test failed when v is its type's zero value.
func NotZero(t TB, v any, msgAndArgs ...any) {
	t.Helper()
	verify.NotZero(t, false, v, msgAndArgs)
}

// Len marks the test failed unless v (a string, slice, array, map or channel)
// has length want.
func Len(t TB, v any, want int, msgAndArgs ...any) {
	t.Helper()
	verify.Len(t, false, v, want, msgAndArgs)
}

// Empty marks the test failed unless v is a zero-length string, slice, array,
// map or channel; scalars belong to Zero.
func Empty(t TB, v any, msgAndArgs ...any) {
	t.Helper()
	verify.Empty(t, false, v, msgAndArgs)
}

// NotEmpty marks the test failed unless v is a non-empty string, slice, array,
// map or channel; scalars belong to NotZero.
func NotEmpty(t TB, v any, msgAndArgs ...any) {
	t.Helper()
	verify.NotEmpty(t, false, v, msgAndArgs)
}

// Contains marks the test failed unless s contains substr.
func Contains(t TB, s, substr string, msgAndArgs ...any) {
	t.Helper()
	verify.Contains(t, false, s, substr, msgAndArgs)
}

// NotContains marks the test failed when s contains substr.
func NotContains(t TB, s, substr string, msgAndArgs ...any) {
	t.Helper()
	verify.NotContains(t, false, s, substr, msgAndArgs)
}

// SliceContains marks the test failed unless s contains want.
func SliceContains[E comparable](t TB, s []E, want E, msgAndArgs ...any) {
	t.Helper()
	verify.SliceContains(t, false, s, want, msgAndArgs)
}

// SliceNotContains marks the test failed when s contains want.
func SliceNotContains[E comparable](t TB, s []E, want E, msgAndArgs ...any) {
	t.Helper()
	verify.SliceNotContains(t, false, s, want, msgAndArgs)
}

// MapContainsKey marks the test failed unless m has the key.
func MapContainsKey[M ~map[K]V, K comparable, V any](t TB, m M, key K, msgAndArgs ...any) {
	t.Helper()
	verify.MapContainsKey(t, false, m, key, msgAndArgs)
}

// MapNotContainsKey marks the test failed when m has the key.
func MapNotContainsKey[M ~map[K]V, K comparable, V any](t TB, m M, key K, msgAndArgs ...any) {
	t.Helper()
	verify.MapNotContainsKey(t, false, m, key, msgAndArgs)
}

// Greater marks the test failed unless got > bound.
func Greater[T cmp.Ordered](t TB, got, bound T, msgAndArgs ...any) {
	t.Helper()
	verify.Ordered(t, false, got > bound, ">", got, bound, msgAndArgs)
}

// GreaterOrEqual marks the test failed unless got >= bound.
func GreaterOrEqual[T cmp.Ordered](t TB, got, bound T, msgAndArgs ...any) {
	t.Helper()
	verify.Ordered(t, false, got >= bound, ">=", got, bound, msgAndArgs)
}

// Less marks the test failed unless got < bound.
func Less[T cmp.Ordered](t TB, got, bound T, msgAndArgs ...any) {
	t.Helper()
	verify.Ordered(t, false, got < bound, "<", got, bound, msgAndArgs)
}

// LessOrEqual marks the test failed unless got <= bound.
func LessOrEqual[T cmp.Ordered](t TB, got, bound T, msgAndArgs ...any) {
	t.Helper()
	verify.Ordered(t, false, got <= bound, "<=", got, bound, msgAndArgs)
}

// Panics marks the test failed unless fn panics.
func Panics(t TB, fn func(), msgAndArgs ...any) {
	t.Helper()
	verify.Panics(t, false, fn, msgAndArgs)
}

// NotPanics marks the test failed when fn panics.
func NotPanics(t TB, fn func(), msgAndArgs ...any) {
	t.Helper()
	verify.NotPanics(t, false, fn, msgAndArgs)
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
	verify.Eventually(t, false, cond, opts)
}
