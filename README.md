# assert

[![Doc](https://pkg.go.dev/badge/github.com/libtnb/assert)](https://pkg.go.dev/github.com/libtnb/assert)
[![Go](https://img.shields.io/github/go-mod/go-version/libtnb/assert)](https://go.dev/)
[![Release](https://img.shields.io/github/release/libtnb/assert.svg)](https://github.com/libtnb/assert/releases)
[![Test](https://github.com/libtnb/assert/actions/workflows/test.yml/badge.svg)](https://github.com/libtnb/assert/actions)
[![Report Card](https://goreportcard.com/badge/github.com/libtnb/assert)](https://goreportcard.com/report/github.com/libtnb/assert)
[![License](https://img.shields.io/github/license/libtnb/assert)](https://opensource.org/license/MIT)

Generics-first test assertions for Go: `must` stops the test on failure,
`check` marks it failed and continues. The only dependency is
[go-cmp](https://github.com/google/go-cmp).

## Install

```bash
go get github.com/libtnb/assert
```

Requires Go 1.21+.

## Usage

```go
import (
	"github.com/libtnb/assert/check" // non-fatal, like testify's assert
	"github.com/libtnb/assert/must"  // fatal, like testify's require
)

func TestOrder(t *testing.T) {
	order, err := place(ctx, req)
	must.NoError(t, err)
	must.Equal(t, order.Amount, 1299)         // (got, want)
	must.DeepEqual(t, order.Items, wantItems) // go-cmp diff on failure

	check.Equal(t, w.Code, http.StatusOK) // keep going to see the body too
	check.Contains(t, w.Body.String(), "alice")
}
```

## Features

- **Type-safe equality.** `Equal[T comparable]` rejects `int` vs `int64`
  at compile time; testify's `EqualValues` patch is unnecessary.
- **Domain equality wins.** Types with an `Equal` method — `time.Time`,
  `netip.Addr` — compare through it, so `time.Now()` equals its own
  database round-trip despite the monotonic clock.
- **No panics on interface arguments.** Comparing errors whose dynamic
  type is uncomparable fails with a hint instead of crashing the test.
- **Readable failures.** Aligned `got:`/`want:` lines that render enums
  and durations through `String`, plus a go-cmp diff whenever the values
  are too long to eyeball.
- **`DeepEqual` accepts `cmp.Option`s** for unexported fields and custom
  semantics, and reports go-cmp's structural diff.
- **vet-checked messages.** `must.Msgf("user %d", id)` keeps vet's
  printf analysis; plain trailing values are joined verbatim.
- **Typed `Eventually` knobs.** `must.Timeout(…)` and `must.Tick(…)`
  cannot be transposed the way two bare durations can.
- **Usable outside go test.** Assertions accept a 3-method `TB`
  interface, not the sealed `testing.TB`.

## API

Both packages export the same 32 assertions; a signature-level parity
test keeps them identical.

| Family | Assertions |
| --- | --- |
| Equality | `Equal` `NotEqual` `DeepEqual` |
| Errors | `NoError` `Error` `ErrorIs` `ErrorNotIs` `ErrorAs` `ErrorContains` `ErrorEqual` |
| Booleans & zero | `True` `False` `Nil` `NotNil` `Zero` `NotZero` |
| Containers | `Len` `Empty` `NotEmpty` `Contains` `NotContains` `SliceContains` `SliceNotContains` `MapContainsKey` `MapNotContainsKey` |
| Ordering | `Greater` `GreaterOrEqual` `Less` `LessOrEqual` |
| Behavior | `Panics` `NotPanics` `Eventually` |

Plus the helpers `Msgf`, `Timeout` and `Tick`.

Conventions: arguments read `(got, want)` everywhere; the subject prefix
comes first and the bare name is the default case (`Contains` is the
string one); `Not` sits directly on the predicate it negates, with
`NoError` and `True`/`False` as the deliberate exceptions; `Empty` is
containers-only — scalars belong to `Zero`.

## Migrating from testify

The argument order flips, and `Equal` is `==`: pointers compare by
identity, `DeepEqual` compares what they point to. What testify covers
with dedicated assertions, `DeepEqual` covers with go-cmp options
(`cmpopts` is `github.com/google/go-cmp/cmp/cmpopts`).

| testify | assert |
| --- | --- |
| `require.Equal(t, want, got)` | `must.Equal(t, got, want)` |
| `require.Same(t, want, got)` | `must.Equal(t, got, want)` |
| `require.EqualValues(t, 1, got)` | `must.Equal(t, int(got), 1)` |
| `require.EqualError(t, err, "x")` | `must.ErrorEqual(t, err, "x")` |
| `require.ElementsMatch(t, want, got)` | `must.DeepEqual(t, got, want, cmpopts.SortSlices(cmp.Less[int]))` |
| `require.InDelta(t, want, got, 0.01)` | `must.DeepEqual(t, got, want, cmpopts.EquateApprox(0, 0.01))` |
| `require.WithinDuration(t, want, got, time.Second)` | `must.DeepEqual(t, got, want, cmpopts.EquateApproxTime(time.Second))` |

## License

MIT
