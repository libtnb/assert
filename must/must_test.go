package must_test

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	gocmp "github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/libtnb/assert/check"
	"github.com/libtnb/assert/must"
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
	must.Equal(t, 1+1, 2)
	must.Equal(t, "a", "a")

	r := &recordTB{}
	must.Equal(r, 1, 2)
	if got := lastFatal(t, r); !strings.Contains(got, "not equal") || !strings.Contains(got, "want: 2") {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestEqual_TimeUsesEqualMethod(t *testing.T) {
	now := time.Now()                    // carries a monotonic reading
	fromDB := now.Round(0).UTC().Local() // stripped, as after a DB round-trip
	must.Equal(t, now, fromDB)           // == would report false here
}

func TestEqual_UncomparableDynamicTypeFailsInsteadOfPanic(t *testing.T) {
	var a, b error = uncomparableErr{}, uncomparableErr{}

	r := &recordTB{}
	must.Equal(r, a, b)
	if got := lastFatal(t, r); !strings.Contains(got, "cannot compare") || !strings.Contains(got, "DeepEqual") {
		t.Fatalf("guard missing: %q", got)
	}
}

type uncomparableErr struct{ tags []string } //nolint:unused // presence makes the type uncomparable

func (uncomparableErr) Error() string { return "bad" }

func TestEqual_FailureRendersStringers(t *testing.T) {
	r := &recordTB{}
	must.Equal(r, 500*time.Millisecond, time.Second)
	if got := lastFatal(t, r); !strings.Contains(got, "got: 500ms") || !strings.Contains(got, "want: 1s") {
		t.Fatalf("String output missing: %q", got)
	}
}

type lossy struct{ Name, Email string }

func (l lossy) String() string { return l.Name }

func TestEqual_LossyStringerFallsBackToGoSyntax(t *testing.T) {
	r := &recordTB{}
	must.Equal(r, lossy{"a", "x"}, lossy{"a", "y"})
	if got := lastFatal(t, r); !strings.Contains(got, `Email:"x"`) || !strings.Contains(got, `Email:"y"`) {
		t.Fatalf("fields missing: %q", got)
	}
}

func TestEqual_SamePointeesNoteIdentity(t *testing.T) {
	type point struct{ X int }
	r := &recordTB{}
	must.Equal(r, &point{1}, &point{1})
	if got := lastFatal(t, r); !strings.Contains(got, "compare by identity") {
		t.Fatalf("identity note missing: %q", got)
	}
}

func TestEqual_LongValuesGetDiff(t *testing.T) {
	type config struct{ Host, Name, Zone, Region, Owner string }
	r := &recordTB{}
	must.Equal(r,
		config{"localhost", "svc-a", "us-east-1", "east", "team-a"},
		config{"localhost", "svc-a", "us-west-2", "east", "team-a"},
	)
	if got := lastFatal(t, r); !strings.Contains(got, "diff (-got +want)") {
		t.Fatalf("diff missing: %q", got)
	}
}

func TestMessages(t *testing.T) {
	r := &recordTB{}
	must.Equal(r, 1, 2, must.Msgf("user %s had %d orders", "a", 3))
	if got := lastFatal(t, r); !strings.HasPrefix(got, "user a had 3 orders\n") {
		t.Fatalf("Msgf prefix missing: %q", got)
	}

	r = &recordTB{}
	must.Equal(r, 1, 2, "plain", "context")
	if got := lastFatal(t, r); !strings.HasPrefix(got, "plain context\n") {
		t.Fatalf("plain message prefix missing: %q", got)
	}
}

func TestNotEqual(t *testing.T) {
	must.NotEqual(t, 1, 2)

	r := &recordTB{}
	must.NotEqual(r, "x", "x")
	if got := lastFatal(t, r); !strings.Contains(got, "values are equal") {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestDeepEqual(t *testing.T) {
	type person struct{ Name string }
	must.DeepEqual(t, []person{{"a"}}, []person{{"a"}})

	r := &recordTB{}
	must.DeepEqual(r, []person{{"a"}}, []person{{"b"}})
	if got := lastFatal(t, r); !strings.Contains(got, "-got +want") {
		t.Fatalf("diff missing: %q", got)
	}
}

func TestDeepEqual_UnexportedFieldsFailInsteadOfPanic(t *testing.T) {
	type hidden struct{ secret int }
	r := &recordTB{}
	must.DeepEqual(r, hidden{1}, hidden{2})
	if got := lastFatal(t, r); !strings.Contains(got, "cmp.Option") {
		t.Fatalf("hint missing: %q", got)
	}

	must.DeepEqual(t, hidden{1}, hidden{1}, cmpopts.IgnoreUnexported(hidden{}))
}

func TestErrors(t *testing.T) {
	base := errors.New("boom")
	wrapped := fmt.Errorf("ctx: %w", base)

	must.NoError(t, nil)
	must.Error(t, base)
	must.ErrorIs(t, wrapped, base)
	must.ErrorContains(t, wrapped, "boom")
	must.ErrorEqual(t, base, "boom")
	must.ErrorNotIs(t, base, errors.New("other"))

	r := &recordTB{}
	must.NoError(r, base)
	if got := lastFatal(t, r); !strings.Contains(got, "boom") {
		t.Fatalf("error text missing: %q", got)
	}

	r = &recordTB{}
	must.ErrorIs(r, base, errors.New("other"))
	lastFatal(t, r)
}

func TestErrorAs(t *testing.T) {
	err := fmt.Errorf("wrap: %w", &customErr{code: 7})
	var ce *customErr
	must.ErrorAs(t, err, &ce)
	must.Equal(t, ce.code, 7)

	r := &recordTB{}
	must.ErrorAs(r, errBoom, &ce)
	if got := lastFatal(t, r); !strings.Contains(got, "matches *must_test.customErr\n") {
		t.Fatalf("target type missing: %q", got)
	}
}

type customErr struct{ code int }

func (e *customErr) Error() string { return fmt.Sprintf("custom %d", e.code) }

func TestNilAndZero(t *testing.T) {
	var p *int
	must.Nil(t, nil)
	must.Nil(t, p) // typed nil inside any still counts
	must.NotNil(t, new(int))

	must.Zero(t, 0)
	must.Zero(t, "")
	must.Zero(t, time.Time{}) // via IsZero
	must.NotZero(t, 42)

	r := &recordTB{}
	must.NotZero(r, time.Time{})
	lastFatal(t, r)
}

func TestContainersAndStrings(t *testing.T) {
	must.Len(t, []int{1, 2}, 2)
	must.Len(t, "ab", 2)
	must.Empty(t, []string(nil))
	must.Empty(t, "")
	must.NotEmpty(t, map[string]int{"a": 1})
	must.Contains(t, "hello world", "world")
	must.NotContains(t, "hello", "bye")
	must.SliceContains(t, []int{1, 2, 3}, 2)
	must.SliceNotContains(t, []int{1, 2, 3}, 9)
	must.MapContainsKey(t, map[string]int{"a": 1}, "a")
	must.MapNotContainsKey(t, map[string]int{"a": 1}, "b")

	r0 := &recordTB{}
	must.Empty(r0, 0) // scalars are Zero's job
	if got := lastFatal(t, r0); !strings.Contains(got, "use Zero") {
		t.Fatalf("container hint missing: %q", got)
	}

	r := &recordTB{}
	must.Len(r, []int{1}, 3)
	if got := lastFatal(t, r); !strings.Contains(got, "want: 3") {
		t.Fatalf("unexpected output: %q", got)
	}

	r = &recordTB{}
	must.Len(r, 42, 1) // ints have no length
	lastFatal(t, r)
}

func TestOrdered(t *testing.T) {
	must.Greater(t, 2, 1)
	must.GreaterOrEqual(t, 2, 2)
	must.Less(t, "a", "b")
	must.LessOrEqual(t, 1.0, 1.0)

	r := &recordTB{}
	must.Greater(r, 1, 2)
	if got := lastFatal(t, r); !strings.Contains(got, ">") {
		t.Fatalf("operator missing: %q", got)
	}
}

func TestEventually(t *testing.T) {
	var n int
	must.Eventually(t, func() bool { n++; return n >= 3 }, must.Tick(time.Millisecond))

	r := &recordTB{}
	must.Eventually(r, func() bool { return false }, must.Timeout(10*time.Millisecond), must.Tick(time.Millisecond))
	if got := lastFatal(t, r); !strings.Contains(got, "condition not met") {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestPanics(t *testing.T) {
	must.Panics(t, func() { panic("boom") })
	must.NotPanics(t, func() {})

	r := &recordTB{}
	must.NotPanics(r, func() { panic("boom") })
	if got := lastFatal(t, r); !strings.Contains(got, "boom") {
		t.Fatalf("panic value missing: %q", got)
	}
}

// TestTwinsExportTheSameSurface pins check to must's export list via
// name-independent signatures, and the fail table to the assertion count.
func TestTwinsExportTheSameSurface(t *testing.T) {
	exports := func(dir string) (sigs []string, assertions int) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}
		fset := token.NewFileSet()
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, 0)
			if err != nil {
				t.Fatalf("parse %s: %v", e.Name(), err)
			}
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Recv != nil || !fn.Name.IsExported() {
					continue
				}
				sigs = append(sigs, signatureOf(fn))
				if fn.Type.Results == nil { // assertions return nothing; helpers do
					assertions++
				}
			}
		}
		slices.Sort(sigs)
		return sigs, assertions
	}

	mustSigs, mustAssertions := exports(".")
	checkSigs, _ := exports("../check")
	if len(mustSigs) == 0 {
		t.Fatal("no exports found")
	}
	if diff := gocmp.Diff(mustSigs, checkSigs); diff != "" {
		t.Fatalf("export surfaces differ (-must +check):\n%s", diff)
	}
	if mustAssertions != len(failTable) {
		t.Fatalf("%d assertions exported but the fail table drives %d", mustAssertions, len(failTable))
	}
}

// signatureOf renders a name-independent signature: positional type
// parameters, types only, grouped fields expanded.
func signatureOf(fn *ast.FuncDecl) string {
	if tp := fn.Type.TypeParams; tp != nil {
		rename := map[string]string{}
		for _, f := range tp.List {
			for _, n := range f.Names {
				rename[n.Name] = fmt.Sprintf("TP%d", len(rename))
			}
		}
		ast.Inspect(fn.Type, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				if r, ok := rename[id.Name]; ok {
					id.Name = r
				}
			}
			return true
		})
	}

	typesOf := func(fl *ast.FieldList) []string {
		if fl == nil {
			return nil
		}
		var out []string
		for _, f := range fl.List {
			expr := types.ExprString(f.Type)
			n := max(len(f.Names), 1) // unnamed still counts once
			for i := 0; i < n; i++ {
				out = append(out, expr)
			}
		}
		return out
	}

	return fmt.Sprintf("%s[%s](%s)(%s)",
		fn.Name.Name,
		strings.Join(typesOf(fn.Type.TypeParams), ", "),
		strings.Join(typesOf(fn.Type.Params), ", "),
		strings.Join(typesOf(fn.Type.Results), ", "))
}

// failTable drives every assertion with failing inputs, one paired
// must/check row each.
var failTable = []struct {
	m func(must.TB)
	c func(check.TB)
}{
	{func(t must.TB) { must.Equal(t, 1, 2, must.Msgf("id %d", 1)) }, func(t check.TB) { check.Equal(t, 1, 2, check.Msgf("id %d", 1)) }},
	{func(t must.TB) { must.NotEqual(t, 1, 1) }, func(t check.TB) { check.NotEqual(t, 1, 1) }},
	{func(t must.TB) { must.DeepEqual(t, []int{1}, []int{2}) }, func(t check.TB) { check.DeepEqual(t, []int{1}, []int{2}) }},
	{func(t must.TB) { must.NoError(t, errBoom) }, func(t check.TB) { check.NoError(t, errBoom) }},
	{func(t must.TB) { must.Error(t, nil) }, func(t check.TB) { check.Error(t, nil) }},
	{func(t must.TB) { must.ErrorIs(t, errBoom, errors.New("other")) }, func(t check.TB) { check.ErrorIs(t, errBoom, errors.New("other")) }},
	{func(t must.TB) { must.ErrorNotIs(t, errBoom, errBoom) }, func(t check.TB) { check.ErrorNotIs(t, errBoom, errBoom) }},
	{func(t must.TB) { must.ErrorAs(t, errBoom, new(*customErr)) }, func(t check.TB) { check.ErrorAs(t, errBoom, new(*customErr)) }},
	{func(t must.TB) { must.ErrorContains(t, errBoom, "zap") }, func(t check.TB) { check.ErrorContains(t, errBoom, "zap") }},
	{func(t must.TB) { must.ErrorEqual(t, errBoom, "zap") }, func(t check.TB) { check.ErrorEqual(t, errBoom, "zap") }},
	{func(t must.TB) { must.True(t, false) }, func(t check.TB) { check.True(t, false) }},
	{func(t must.TB) { must.False(t, true) }, func(t check.TB) { check.False(t, true) }},
	{func(t must.TB) { must.Nil(t, 1) }, func(t check.TB) { check.Nil(t, 1) }},
	{func(t must.TB) { must.NotNil(t, nil) }, func(t check.TB) { check.NotNil(t, nil) }},
	{func(t must.TB) { must.Zero(t, 1) }, func(t check.TB) { check.Zero(t, 1) }},
	{func(t must.TB) { must.NotZero(t, 0) }, func(t check.TB) { check.NotZero(t, 0) }},
	{func(t must.TB) { must.Len(t, []int{1}, 2) }, func(t check.TB) { check.Len(t, []int{1}, 2) }},
	{func(t must.TB) { must.Empty(t, []int{1}) }, func(t check.TB) { check.Empty(t, []int{1}) }},
	{func(t must.TB) { must.NotEmpty(t, []int{}) }, func(t check.TB) { check.NotEmpty(t, []int{}) }},
	{func(t must.TB) { must.Contains(t, "abc", "z") }, func(t check.TB) { check.Contains(t, "abc", "z") }},
	{func(t must.TB) { must.NotContains(t, "abc", "b") }, func(t check.TB) { check.NotContains(t, "abc", "b") }},
	{func(t must.TB) { must.SliceContains(t, []int{1}, 2) }, func(t check.TB) { check.SliceContains(t, []int{1}, 2) }},
	{func(t must.TB) { must.SliceNotContains(t, []int{1}, 1) }, func(t check.TB) { check.SliceNotContains(t, []int{1}, 1) }},
	{func(t must.TB) { must.MapContainsKey(t, map[string]int{}, "a") }, func(t check.TB) { check.MapContainsKey(t, map[string]int{}, "a") }},
	{func(t must.TB) { must.MapNotContainsKey(t, map[string]int{"a": 1}, "a") }, func(t check.TB) { check.MapNotContainsKey(t, map[string]int{"a": 1}, "a") }},
	{func(t must.TB) { must.Greater(t, 1, 2) }, func(t check.TB) { check.Greater(t, 1, 2) }},
	{func(t must.TB) { must.GreaterOrEqual(t, 1, 2) }, func(t check.TB) { check.GreaterOrEqual(t, 1, 2) }},
	{func(t must.TB) { must.Less(t, 2, 1) }, func(t check.TB) { check.Less(t, 2, 1) }},
	{func(t must.TB) { must.LessOrEqual(t, 2, 1) }, func(t check.TB) { check.LessOrEqual(t, 2, 1) }},
	{func(t must.TB) { must.Panics(t, func() {}) }, func(t check.TB) { check.Panics(t, func() {}) }},
	{func(t must.TB) { must.NotPanics(t, func() { panic("x") }) }, func(t check.TB) { check.NotPanics(t, func() { panic("x") }) }},
	{
		func(t must.TB) {
			must.Eventually(t, func() bool { return false }, must.Timeout(time.Millisecond), must.Tick(time.Millisecond))
		},
		func(t check.TB) {
			check.Eventually(t, func() bool { return false }, check.Timeout(time.Millisecond), check.Tick(time.Millisecond))
		},
	},
}

var errBoom = errors.New("boom")

func TestMustFailsThroughFatalf(t *testing.T) {
	r := &recordTB{}
	for _, row := range failTable {
		row.m(r)
	}
	if len(r.fatals) != len(failTable) || len(r.errs) != 0 {
		t.Fatalf("want %d fatals and no errs, got fatals=%d errs=%d", len(failTable), len(r.fatals), len(r.errs))
	}
}

func TestCheckFailsThroughErrorf(t *testing.T) {
	r := &recordTB{}
	for _, row := range failTable {
		row.c(r)
	}
	if len(r.errs) != len(failTable) || len(r.fatals) != 0 {
		t.Fatalf("want %d errs and no fatals, got errs=%d fatals=%d", len(failTable), len(r.errs), len(r.fatals))
	}
}
