package assert_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/libtnb/assert"
	"github.com/libtnb/assert/check"
)

// recordTB captures failures instead of stopping, so failure paths are
// observable. Unlike testing.T, Fatalf returns.
type recordTB struct {
	fatals []string
	errs   []string
}

func (r *recordTB) Helper() {}

func (r *recordTB) Fatalf(format string, args ...any) {
	r.fatals = append(r.fatals, fmt.Sprintf(format, args...))
}

func (r *recordTB) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}

// lastFatal asserts exactly one fatal failure was recorded and returns it.
func lastFatal(t *testing.T, r *recordTB) string {
	t.Helper()
	if len(r.fatals) != 1 || len(r.errs) != 0 {
		t.Fatalf("want exactly one fatal failure, got fatals=%q errs=%q", r.fatals, r.errs)
	}
	return r.fatals[0]
}

func TestEqual(t *testing.T) {
	assert.Equal(t, 1+1, 2)
	assert.Equal(t, "a", "a")

	r := &recordTB{}
	assert.Equal(r, 1, 2)
	if got := lastFatal(t, r); !strings.Contains(got, "not equal") || !strings.Contains(got, "want: 2") {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestEqual_TimeUsesEqualMethod(t *testing.T) {
	now := time.Now()                    // carries a monotonic reading
	fromDB := now.Round(0).UTC().Local() // stripped, as after a DB round-trip
	assert.Equal(t, now, fromDB)         // == would report false here
}

func TestEqual_Message(t *testing.T) {
	r := &recordTB{}
	assert.Equal(r, 1, 2, "checking %s", "sum")
	if got := lastFatal(t, r); !strings.HasPrefix(got, "checking sum\n") {
		t.Fatalf("message prefix missing: %q", got)
	}
}

func TestNotEqual(t *testing.T) {
	assert.NotEqual(t, 1, 2)

	r := &recordTB{}
	assert.NotEqual(r, "x", "x")
	if got := lastFatal(t, r); !strings.Contains(got, "values are equal") {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestDeepEqual(t *testing.T) {
	type person struct{ Name string }
	assert.DeepEqual(t, []person{{"a"}}, []person{{"a"}})

	r := &recordTB{}
	assert.DeepEqual(r, []person{{"a"}}, []person{{"b"}})
	if got := lastFatal(t, r); !strings.Contains(got, "-got +want") {
		t.Fatalf("diff missing: %q", got)
	}
}

func TestDeepEqual_UnexportedFieldsFailInsteadOfPanic(t *testing.T) {
	type hidden struct{ secret int }
	r := &recordTB{}
	assert.DeepEqual(r, hidden{1}, hidden{2})
	if got := lastFatal(t, r); !strings.Contains(got, "cmp.Option") {
		t.Fatalf("hint missing: %q", got)
	}

	assert.DeepEqual(t, hidden{1}, hidden{1}, cmpopts.IgnoreUnexported(hidden{}))
}

func TestErrors(t *testing.T) {
	base := errors.New("boom")
	wrapped := fmt.Errorf("ctx: %w", base)

	assert.NoError(t, nil)
	assert.Error(t, base)
	assert.ErrorIs(t, wrapped, base)
	assert.ErrorContains(t, wrapped, "boom")

	r := &recordTB{}
	assert.NoError(r, base)
	if got := lastFatal(t, r); !strings.Contains(got, "boom") {
		t.Fatalf("error text missing: %q", got)
	}

	r = &recordTB{}
	assert.ErrorIs(r, base, errors.New("other"))
	lastFatal(t, r)
}

func TestErrorAs(t *testing.T) {
	err := fmt.Errorf("wrap: %w", &customErr{code: 7})
	var ce *customErr
	assert.ErrorAs(t, err, &ce)
	assert.Equal(t, ce.code, 7)
}

type customErr struct{ code int }

func (e *customErr) Error() string { return fmt.Sprintf("custom %d", e.code) }

func TestNilAndZero(t *testing.T) {
	var p *int
	assert.Nil(t, nil)
	assert.Nil(t, p) // typed nil inside any still counts
	assert.NotNil(t, new(int))

	assert.Zero(t, 0)
	assert.Zero(t, "")
	assert.Zero(t, time.Time{}) // via IsZero
	assert.NotZero(t, 42)

	r := &recordTB{}
	assert.NotZero(r, time.Time{})
	lastFatal(t, r)
}

func TestContainersAndStrings(t *testing.T) {
	assert.Len(t, []int{1, 2}, 2)
	assert.Len(t, "ab", 2)
	assert.Empty(t, []string(nil))
	assert.Empty(t, "")
	assert.NotEmpty(t, map[string]int{"a": 1})
	assert.Contains(t, "hello world", "world")
	assert.NotContains(t, "hello", "bye")
	assert.SliceContains(t, []int{1, 2, 3}, 2)

	r := &recordTB{}
	assert.Len(r, []int{1}, 3)
	if got := lastFatal(t, r); !strings.Contains(got, "want: 3") {
		t.Fatalf("unexpected output: %q", got)
	}

	r = &recordTB{}
	assert.Len(r, 42, 1) // ints have no length
	lastFatal(t, r)
}

func TestOrdered(t *testing.T) {
	assert.Greater(t, 2, 1)
	assert.GreaterOrEqual(t, 2, 2)
	assert.Less(t, "a", "b")
	assert.LessOrEqual(t, 1.0, 1.0)

	r := &recordTB{}
	assert.Greater(r, 1, 2)
	if got := lastFatal(t, r); !strings.Contains(got, ">") {
		t.Fatalf("operator missing: %q", got)
	}
}

func TestEventually(t *testing.T) {
	n := 0
	assert.Eventually(t, func() bool { n++; return n >= 3 }, time.Second, time.Millisecond)

	r := &recordTB{}
	assert.Eventually(r, func() bool { return false }, 10*time.Millisecond, time.Millisecond)
	if got := lastFatal(t, r); !strings.Contains(got, "condition not met") {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestCheckContinues(t *testing.T) {
	r := &recordTB{}
	check.Equal(r, 1, 2)
	check.Contains(r, "abc", "z")
	if len(r.fatals) != 0 || len(r.errs) != 2 {
		t.Fatalf("check must use Errorf and continue, got fatals=%q errs=%q", r.fatals, r.errs)
	}
}
