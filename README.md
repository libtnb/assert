# assert

[![Doc](https://pkg.go.dev/badge/github.com/libtnb/assert)](https://pkg.go.dev/github.com/libtnb/assert)
[![Go](https://img.shields.io/github/go-mod/go-version/libtnb/assert)](https://go.dev/)
[![Release](https://img.shields.io/github/release/libtnb/assert.svg)](https://github.com/libtnb/assert/releases)
[![Test](https://github.com/libtnb/assert/actions/workflows/test.yml/badge.svg)](https://github.com/libtnb/assert/actions)
[![Report Card](https://goreportcard.com/badge/github.com/libtnb/assert)](https://goreportcard.com/report/github.com/libtnb/assert)
[![License](https://img.shields.io/github/license/libtnb/assert)](https://opensource.org/license/MIT)

Generics-first test assertions for Go: compile-time type safety, go-cmp
diffs, and the pitfalls of a decade of testify designed out. Depends only
on [go-cmp](https://github.com/google/go-cmp).

## Install

```bash
go get github.com/libtnb/assert
```

Requires Go 1.21+.

## Usage

```go
import (
	"github.com/libtnb/assert/must"  // fatal: failure stops the test (require)
	"github.com/libtnb/assert/check" // non-fatal: failure lets it continue (assert)
)

func TestOrder(t *testing.T) {
	order, err := place(ctx, req)
	must.NoError(t, err)
	must.Equal(t, order.Amount, 1299)          // (got, want)
	must.DeepEqual(t, order.Items, wantItems)  // go-cmp diff on failure

	check.Equal(t, w.Code, http.StatusOK)      // keep going to see the body too
	check.Contains(t, w.Body.String(), "alice")
}
```

`must`/`check` name the failure mode instead of overloading testify's
`assert`, so muscle memory cannot misread which one halts.

## Design

Every decision below traces to a long-lived issue in an existing library:

- **`Equal[T comparable]`** — `int` vs `int64` fails at compile time, not
  at runtime; testify's `EqualValues` patch is unnecessary. Interface
  arguments with uncomparable dynamic types (legal since Go 1.20) fail
  with a hint instead of panicking, and long mismatches append a go-cmp
  diff.
- **An `Equal` method wins over `==`.** `time.Now()` compares equal to
  its database round-trip; the monotonic-clock trap (matryer/is#53) is
  designed out. `Zero` honors `IsZero` the same way (shoenig/test#181).
- **`DeepEqual` takes `cmp.Option`s** and prints a structural diff.
  go-cmp's unexported-field panic is caught and reported as a failure
  with the fix in the message (go-quicktest/qt#19).
- **`TB` is a 3-method interface**, not the sealed `testing.TB`, so any
  harness can drive the assertions (go-quicktest/qt#25).
- **Arguments read (got, want) everywhere** — one order, no per-function
  surprises (shoenig/test#67).
- **No global state**: no `init`, no flag registration (matryer/is#17).
- **`Msgf` keeps go vet honest.** A raw `...any` message tail blinds
  vet's printf checks; `must.Msgf("id %d", id)` restores them, while
  plain trailing values are space-joined verbatim.

The full surface: `Equal` `NotEqual` `DeepEqual` `NoError` `Error`
`ErrorIs` `ErrorAs` `ErrorContains` `EqualError` `True` `False` `Nil` `NotNil` `Zero`
`NotZero` `Len` `Empty` `NotEmpty` `Contains` `NotContains`
`SliceContains` `Greater` `GreaterOrEqual` `Less` `LessOrEqual`
`Eventually` — identical in both packages.

## License

MIT
