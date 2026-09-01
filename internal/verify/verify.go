// Package verify implements the assertions shared by must and its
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

// Msg is a failure message built by Msgf; rendering waits for the
// failure path, so successful assertions never pay for formatting.
type Msg struct {
	format string
	args   []any
}

// Msgf declares a failure message. Declaring the format parameter here
// is what lets vet verify calls, unlike a raw ...any tail.
func Msgf(format string, args ...any) Msg {
	return Msg{format: format, args: args}
}

func (m Msg) String() string { return fmt.Sprintf(m.format, m.args...) }

// message space-joins msgAndArgs; Msg values render on demand.
func message(msg []any) string {
	if len(msg) == 0 {
		return ""
	}
	return strings.TrimSuffix(fmt.Sprintln(msg...), "\n")
}

// display renders one value for failure output.
func display(v any) string {
	switch v.(type) {
	case string, []byte:
		return fmt.Sprintf("%q", v)
	}
	return fmt.Sprintf("%#v", v)
}

// aligned renders label/value pairs with the colons lined up.
func aligned(pairs ...string) string {
	width := 0
	for i := 0; i < len(pairs); i += 2 {
		width = max(width, len(pairs[i]))
	}
	var b strings.Builder
	for i := 0; i < len(pairs); i += 2 {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "%*s: %s", width, pairs[i], pairs[i+1])
	}
	return b.String()
}

// equal is ==, unless T declares domain equality through an Equal method
// (time.Time, netip.Addr, ...), which wins. The probe boxes a nil *T
// first — that never allocates, and *T's method set contains T's — so
// only types that can carry the method pay for boxing got itself.
func equal[T comparable](got, want T) bool {
	_, hasMethod := any((*T)(nil)).(interface{ Equal(T) bool })
	if hasMethod || reflect.TypeOf((*T)(nil)).Elem().Kind() == reflect.Interface {
		if eq, ok := any(got).(interface{ Equal(T) bool }); ok {
			return eq.Equal(want)
		}
	}
	return got == want
}

// safely guards work that can panic at runtime: since Go 1.20 an
// interface type satisfies comparable, so == may compare uncomparable
// dynamic types, and go-cmp panics on unexported fields.
func safely[R any](fn func() R) (v R, panicked string) {
	defer func() {
		if r := recover(); r != nil {
			panicked = fmt.Sprint(r)
		}
	}()
	return fn(), ""
}

const uncomparableHint = "use DeepEqual, or ErrorIs for errors, when dynamic types are uncomparable"

// failUncomparable reports a panic from comparing uncomparable dynamic
// types; call it only when panicked is non-empty, so the success path
// never boxes subject.
func failUncomparable(t TB, fatal bool, msg []any, subject any, panicked string) {
	t.Helper()
	fail(t, fatal, msg, "cannot compare %T: %s\n%s", subject, panicked, uncomparableHint)
}

func Equal[T comparable](t TB, fatal bool, got, want T, msg []any) {
	t.Helper()
	eq, panicked := safely(func() bool { return equal(got, want) })
	if panicked != "" {
		failUncomparable(t, fatal, msg, got, panicked)
		return
	}
	if eq {
		return
	}
	fail(t, fatal, msg, "not equal\n%s%s",
		aligned("got", display(got), "want", display(want)), failureDiff(got, want))
}

// failureDiff appends a go-cmp diff when the flat got/want lines are too
// long to eyeball; the verdict itself never depends on it.
func failureDiff(got, want any) string {
	g, w := display(got), display(want)
	fitsInline := len(g)+len(w) < 80 && !strings.Contains(g, "\n") && !strings.Contains(w, "\n")
	if fitsInline {
		return ""
	}
	diff, panicked := safely(func() string { return gocmp.Diff(got, want) })
	if panicked != "" || diff == "" {
		return ""
	}
	return "\ndiff (-got +want):\n" + diff
}

func NotEqual[T comparable](t TB, fatal bool, got, want T, msg []any) {
	t.Helper()
	eq, panicked := safely(func() bool { return equal(got, want) })
	if panicked != "" {
		failUncomparable(t, fatal, msg, got, panicked)
		return
	}
	if !eq {
		return
	}
	fail(t, fatal, msg, "values are equal\nboth: %s", display(got))
}

func DeepEqual[T any](t TB, fatal bool, got, want T, opts []gocmp.Option) {
	t.Helper()
	diff, panicked := safely(func() string { return gocmp.Diff(got, want, opts...) })
	if panicked != "" {
		fail(t, fatal, nil, "cannot compare %T: %s\npass a cmp.Option (cmpopts.IgnoreUnexported, cmp.AllowUnexported, ...) or give the type an Equal method", got, panicked)
		return
	}
	if diff == "" {
		return
	}
	fail(t, fatal, nil, "not deep equal (-got +want):\n%s", diff)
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
	fail(t, fatal, msg, "error chain misses target\n%s",
		aligned("err", fmt.Sprint(err), "target", fmt.Sprint(target)))
}

func ErrorNotIs(t TB, fatal bool, err, target error, msg []any) {
	t.Helper()
	if !errors.Is(err, target) {
		return
	}
	fail(t, fatal, msg, "error chain unexpectedly reaches target\n%s",
		aligned("err", fmt.Sprint(err), "target", fmt.Sprint(target)))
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
	fail(t, fatal, msg, "error text misses substring\n%s",
		aligned("err", fmt.Sprintf("%q", err), "want", fmt.Sprintf("%q", substr)))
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
	fail(t, fatal, msg, "wrong error text\n%s",
		aligned("got", fmt.Sprintf("%q", err), "want", fmt.Sprintf("%q", want)))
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
	fail(t, fatal, msg, "wrong length\n%s",
		aligned("got", fmt.Sprint(n), "want", fmt.Sprint(want), "value", display(v)))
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
	fail(t, fatal, msg, "substring missing\n%s",
		aligned("s", fmt.Sprintf("%q", s), "want", fmt.Sprintf("%q", substr)))
}

func NotContains(t TB, fatal bool, s, substr string, msg []any) {
	t.Helper()
	if !strings.Contains(s, substr) {
		return
	}
	fail(t, fatal, msg, "substring present\n%s",
		aligned("s", fmt.Sprintf("%q", s), "unexpected", fmt.Sprintf("%q", substr)))
}

func SliceContains[E comparable](t TB, fatal bool, s []E, want E, msg []any) {
	t.Helper()
	found, panicked := safely(func() bool { return slices.Contains(s, want) })
	if panicked != "" {
		failUncomparable(t, fatal, msg, want, panicked)
		return
	}
	if found {
		return
	}
	fail(t, fatal, msg, "element missing\n%s",
		aligned("slice", display(s), "want", display(want)))
}

func SliceNotContains[E comparable](t TB, fatal bool, s []E, want E, msg []any) {
	t.Helper()
	found, panicked := safely(func() bool { return slices.Contains(s, want) })
	if panicked != "" {
		failUncomparable(t, fatal, msg, want, panicked)
		return
	}
	if !found {
		return
	}
	fail(t, fatal, msg, "element present\n%s",
		aligned("slice", display(s), "unexpected", display(want)))
}

func MapContainsKey[M ~map[K]V, K comparable, V any](t TB, fatal bool, m M, key K, msg []any) {
	t.Helper()
	found, panicked := safely(func() bool { _, ok := m[key]; return ok })
	if panicked != "" {
		failUncomparable(t, fatal, msg, key, panicked)
		return
	}
	if found {
		return
	}
	fail(t, fatal, msg, "key missing\n%s",
		aligned("map", display(m), "want", display(key)))
}

func MapNotContainsKey[M ~map[K]V, K comparable, V any](t TB, fatal bool, m M, key K, msg []any) {
	t.Helper()
	found, panicked := safely(func() bool { _, ok := m[key]; return ok })
	if panicked != "" {
		failUncomparable(t, fatal, msg, key, panicked)
		return
	}
	if !found {
		return
	}
	fail(t, fatal, msg, "key present\n%s",
		aligned("map", display(m), "unexpected", display(key)))
}

func Greater[T cmp.Ordered](t TB, fatal bool, got, bound T, msg []any) {
	t.Helper()
	if got > bound {
		return
	}
	fail(t, fatal, msg, "expected %s > %s", display(got), display(bound))
}

func GreaterOrEqual[T cmp.Ordered](t TB, fatal bool, got, bound T, msg []any) {
	t.Helper()
	if got >= bound {
		return
	}
	fail(t, fatal, msg, "expected %s >= %s", display(got), display(bound))
}

func Less[T cmp.Ordered](t TB, fatal bool, got, bound T, msg []any) {
	t.Helper()
	if got < bound {
		return
	}
	fail(t, fatal, msg, "expected %s < %s", display(got), display(bound))
}

func LessOrEqual[T cmp.Ordered](t TB, fatal bool, got, bound T, msg []any) {
	t.Helper()
	if got <= bound {
		return
	}
	fail(t, fatal, msg, "expected %s <= %s", display(got), display(bound))
}

// recovered runs fn and returns its raw panic value, nil when it
// completes. It stays separate from safely on purpose: Panics needs the
// untouched value so even panic("") counts as a panic.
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
