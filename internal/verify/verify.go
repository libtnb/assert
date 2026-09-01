// Package verify implements the assertions shared by assert and its
// non-fatal twin check; fatal selects between Fatalf and Errorf.
package verify

import (
	"cmp"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	gocmp "github.com/google/go-cmp/cmp"
)

// TB is the subset of testing.TB the assertions need. *testing.T and
// *testing.B satisfy it, and so can harnesses outside go test.
type TB interface {
	Helper()
	Fatalf(format string, args ...any)
	Errorf(format string, args ...any)
}

// fail reports through Fatalf or Errorf, prefixed with the user message.
func fail(t TB, fatal bool, msg []any, format string, args ...any) {
	t.Helper()
	s := fmt.Sprintf(format, args...)
	if m := message(msg); m != "" {
		s = m + "\n" + s
	}
	if fatal {
		t.Fatalf("%s", s)
		return
	}
	t.Errorf("%s", s)
}

// Msg is a preformatted failure message; build one with Msgf so go vet
// checks the format string.
type Msg struct{ s string }

// Msgf formats a failure message. Declaring the format parameter here is
// what lets vet verify calls, unlike a raw ...any tail.
func Msgf(format string, args ...any) Msg {
	return Msg{s: fmt.Sprintf(format, args...)}
}

func (m Msg) String() string { return m.s }

// message space-joins msgAndArgs; Msg values render preformatted.
func message(msg []any) string {
	if len(msg) == 0 {
		return ""
	}
	return strings.TrimSuffix(fmt.Sprintln(msg...), "\n")
}

// display renders one value for failure output.
func display(v any) string {
	switch s := v.(type) {
	case string:
		return fmt.Sprintf("%q", s)
	case []byte:
		return fmt.Sprintf("%q", s)
	}
	return fmt.Sprintf("%#v", v)
}

func gotWant(got, want any) string {
	return fmt.Sprintf(" got: %s\nwant: %s", display(got), display(want))
}

// equal is ==, unless T declares domain equality through an Equal method
// (time.Time, netip.Addr, ...), which wins.
func equal[T comparable](got, want T) bool {
	if eq, ok := any(got).(interface{ Equal(T) bool }); ok {
		return eq.Equal(want)
	}
	return got == want
}

// safely guards predicates that can panic at runtime: since Go 1.20 an
// interface type satisfies comparable, so == may compare uncomparable
// dynamic types.
func safely(pred func() bool) (ok bool, panicked string) {
	defer func() {
		if r := recover(); r != nil {
			panicked = fmt.Sprint(r)
		}
	}()
	return pred(), ""
}

const uncomparableHint = "use DeepEqual, or ErrorIs for errors, when dynamic types are uncomparable"

func Equal[T comparable](t TB, fatal bool, got, want T, msg []any) {
	t.Helper()
	eq, panicked := safely(func() bool { return equal(got, want) })
	if panicked != "" {
		fail(t, fatal, msg, "cannot compare %T: %s\n%s", got, panicked, uncomparableHint)
		return
	}
	if eq {
		return
	}
	fail(t, fatal, msg, "not equal\n%s%s", gotWant(got, want), failureDiff(got, want))
}

// failureDiff appends a go-cmp diff when the flat got/want lines are too
// long to eyeball; the verdict itself never depends on it.
func failureDiff(got, want any) string {
	g, w := display(got), display(want)
	if len(g)+len(w) < 80 && !strings.Contains(g, "\n") && !strings.Contains(w, "\n") {
		return ""
	}
	diff, panicked := diffSafe(got, want, nil)
	if panicked != "" || diff == "" {
		return ""
	}
	return "\ndiff (-got +want):\n" + diff
}

func NotEqual[T comparable](t TB, fatal bool, got, want T, msg []any) {
	t.Helper()
	eq, panicked := safely(func() bool { return equal(got, want) })
	if panicked != "" {
		fail(t, fatal, msg, "cannot compare %T: %s\n%s", got, panicked, uncomparableHint)
		return
	}
	if !eq {
		return
	}
	fail(t, fatal, msg, "values are equal\nboth: %s", display(got))
}

func DeepEqual[T any](t TB, fatal bool, got, want T, opts []gocmp.Option) {
	t.Helper()
	diff, panicked := diffSafe(got, want, opts)
	if panicked != "" {
		fail(t, fatal, nil, "cannot compare %T: %s\npass a cmp.Option (cmpopts.IgnoreUnexported, cmp.AllowUnexported, ...) or give the type an Equal method", got, panicked)
		return
	}
	if diff == "" {
		return
	}
	fail(t, fatal, nil, "not deep equal (-got +want):\n%s", diff)
}

// diffSafe contains go-cmp's panic on unexported fields.
func diffSafe[T any](got, want T, opts []gocmp.Option) (diff, panicked string) {
	defer func() {
		if r := recover(); r != nil {
			panicked = fmt.Sprint(r)
		}
	}()
	return gocmp.Diff(got, want, opts...), ""
}

func NoError(t TB, fatal bool, err error, msg []any) {
	t.Helper()
	if err == nil {
		return
	}
	fail(t, fatal, msg, "unexpected error: %v", err)
}

func Error(t TB, fatal bool, err error, msg []any) {
	t.Helper()
	if err != nil {
		return
	}
	fail(t, fatal, msg, "expected an error, got nil")
}

func ErrorIs(t TB, fatal bool, err, target error, msg []any) {
	t.Helper()
	if errors.Is(err, target) {
		return
	}
	fail(t, fatal, msg, "error chain misses target\n   err: %v\ntarget: %v", err, target)
}

func ErrorNotIs(t TB, fatal bool, err, target error, msg []any) {
	t.Helper()
	if !errors.Is(err, target) {
		return
	}
	fail(t, fatal, msg, "error chain unexpectedly reaches target\n   err: %v\ntarget: %v", err, target)
}

func ErrorAs(t TB, fatal bool, err error, target any, msg []any) {
	t.Helper()
	if errors.As(err, target) {
		return
	}
	fail(t, fatal, msg, "no error in the chain matches %T\nerr: %v", target, err)
}

func ErrorContains(t TB, fatal bool, err error, substr string, msg []any) {
	t.Helper()
	if err == nil {
		fail(t, fatal, msg, "expected an error containing %q, got nil", substr)
		return
	}
	if strings.Contains(err.Error(), substr) {
		return
	}
	fail(t, fatal, msg, "error text misses substring\n err: %q\nwant: %q", err, substr)
}

func ErrorEqual(t TB, fatal bool, err error, want string, msg []any) {
	t.Helper()
	if err == nil {
		fail(t, fatal, msg, "expected the error %q, got nil", want)
		return
	}
	if err.Error() == want {
		return
	}
	fail(t, fatal, msg, "wrong error text\n got: %q\nwant: %q", err, want)
}

func True(t TB, fatal bool, v bool, msg []any) {
	t.Helper()
	if v {
		return
	}
	fail(t, fatal, msg, "expected true, got false")
}

func False(t TB, fatal bool, v bool, msg []any) {
	t.Helper()
	if !v {
		return
	}
	fail(t, fatal, msg, "expected false, got true")
}

// isNil reports nil-ness through interfaces: a typed nil pointer inside
// an any is nil here, unlike with ==.
func isNil(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return rv.IsNil()
	}
	return false
}

func Nil(t TB, fatal bool, v any, msg []any) {
	t.Helper()
	if isNil(v) {
		return
	}
	fail(t, fatal, msg, "expected nil, got %s", display(v))
}

func NotNil(t TB, fatal bool, v any, msg []any) {
	t.Helper()
	if !isNil(v) {
		return
	}
	fail(t, fatal, msg, "expected a value, got nil")
}

// isZero honors an IsZero method (time.Time, ...) before falling back to
// the reflect zero value.
func isZero(v any) bool {
	if v == nil {
		return true
	}
	if z, ok := v.(interface{ IsZero() bool }); ok {
		return z.IsZero()
	}
	return reflect.ValueOf(v).IsZero()
}

func Zero(t TB, fatal bool, v any, msg []any) {
	t.Helper()
	if isZero(v) {
		return
	}
	fail(t, fatal, msg, "expected the zero value, got %s", display(v))
}

func NotZero(t TB, fatal bool, v any, msg []any) {
	t.Helper()
	if !isZero(v) {
		return
	}
	fail(t, fatal, msg, "expected a non-zero value of %T", v)
}

func lengthOf(v any) (int, bool) {
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Array, reflect.Chan, reflect.Map, reflect.Slice, reflect.String:
		return rv.Len(), true
	}
	return 0, false
}

func Len(t TB, fatal bool, v any, want int, msg []any) {
	t.Helper()
	n, ok := lengthOf(v)
	if !ok {
		fail(t, fatal, msg, "%T has no length", v)
		return
	}
	if n == want {
		return
	}
	fail(t, fatal, msg, "wrong length\n got: %d\nwant: %d\nvalue: %s", n, want, display(v))
}

const notContainer = "%T is not a container; use Zero for scalar zero values"

func Empty(t TB, fatal bool, v any, msg []any) {
	t.Helper()
	n, ok := lengthOf(v)
	if !ok {
		fail(t, fatal, msg, notContainer, v)
		return
	}
	if n == 0 {
		return
	}
	fail(t, fatal, msg, "not empty (len %d): %s", n, display(v))
}

func NotEmpty(t TB, fatal bool, v any, msg []any) {
	t.Helper()
	n, ok := lengthOf(v)
	if !ok {
		fail(t, fatal, msg, notContainer, v)
		return
	}
	if n > 0 {
		return
	}
	fail(t, fatal, msg, "expected a non-empty %T", v)
}

func Contains(t TB, fatal bool, s, substr string, msg []any) {
	t.Helper()
	if strings.Contains(s, substr) {
		return
	}
	fail(t, fatal, msg, "substring missing\n    s: %q\nwant: %q", s, substr)
}

func NotContains(t TB, fatal bool, s, substr string, msg []any) {
	t.Helper()
	if !strings.Contains(s, substr) {
		return
	}
	fail(t, fatal, msg, "substring present\n         s: %q\nunexpected: %q", s, substr)
}

func SliceContains[E comparable](t TB, fatal bool, s []E, want E, msg []any) {
	t.Helper()
	found, panicked := safely(func() bool { return slices.Contains(s, want) })
	if panicked != "" {
		fail(t, fatal, msg, "cannot compare %T: %s\n%s", want, panicked, uncomparableHint)
		return
	}
	if found {
		return
	}
	fail(t, fatal, msg, "element missing\nslice: %s\n want: %s", display(s), display(want))
}

func MapContainsKey[M ~map[K]V, K comparable, V any](t TB, fatal bool, m M, key K, msg []any) {
	t.Helper()
	found, panicked := safely(func() bool { _, ok := m[key]; return ok })
	if panicked != "" {
		fail(t, fatal, msg, "cannot compare %T: %s\n%s", key, panicked, uncomparableHint)
		return
	}
	if found {
		return
	}
	fail(t, fatal, msg, "key missing\n map: %s\nwant: %s", display(m), display(key))
}

func MapNotContainsKey[M ~map[K]V, K comparable, V any](t TB, fatal bool, m M, key K, msg []any) {
	t.Helper()
	found, panicked := safely(func() bool { _, ok := m[key]; return ok })
	if panicked != "" {
		fail(t, fatal, msg, "cannot compare %T: %s\n%s", key, panicked, uncomparableHint)
		return
	}
	if !found {
		return
	}
	fail(t, fatal, msg, "key present\n       map: %s\nunexpected: %s", display(m), display(key))
}

func SliceNotContains[E comparable](t TB, fatal bool, s []E, want E, msg []any) {
	t.Helper()
	found, panicked := safely(func() bool { return slices.Contains(s, want) })
	if panicked != "" {
		fail(t, fatal, msg, "cannot compare %T: %s\n%s", want, panicked, uncomparableHint)
		return
	}
	if !found {
		return
	}
	fail(t, fatal, msg, "element present\n     slice: %s\nunexpected: %s", display(s), display(want))
}

// Ordered reports got <op> bound, where ok is the evaluated comparison.
func Ordered[T cmp.Ordered](t TB, fatal bool, ok bool, op string, got, bound T, msg []any) {
	t.Helper()
	if ok {
		return
	}
	fail(t, fatal, msg, "expected %s %s %s", display(got), op, display(bound))
}

// recovered runs fn and returns its panic value, nil when it completes.
func recovered(fn func()) (r any) {
	defer func() { r = recover() }()
	fn()
	return nil
}

func Panics(t TB, fatal bool, fn func(), msg []any) {
	t.Helper()
	if recovered(fn) != nil {
		return
	}
	fail(t, fatal, msg, "the function did not panic")
}

func NotPanics(t TB, fatal bool, fn func(), msg []any) {
	t.Helper()
	if r := recovered(fn); r != nil {
		fail(t, fatal, msg, "unexpected panic: %v", r)
	}
}

// EventuallyOption tunes Eventually's polling.
type EventuallyOption func(*polling)

type polling struct{ timeout, tick time.Duration }

// Timeout bounds the whole wait; the default is one second.
func Timeout(d time.Duration) EventuallyOption {
	return func(p *polling) { p.timeout = d }
}

// Tick sets the polling interval; the default is ten milliseconds.
func Tick(d time.Duration) EventuallyOption {
	return func(p *polling) { p.tick = d }
}

// Eventually polls cond until it returns true or the timeout elapses.
// cond runs on the calling goroutine; a blocking cond blocks.
func Eventually(t TB, fatal bool, cond func() bool, opts []EventuallyOption) {
	t.Helper()
	p := polling{timeout: time.Second, tick: 10 * time.Millisecond}
	for _, o := range opts {
		o(&p)
	}
	deadline := time.Now().Add(p.timeout)
	for {
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			fail(t, fatal, nil, "condition not met within %v", p.timeout)
			return
		}
		time.Sleep(p.tick)
	}
}
