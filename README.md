# go_binary_index_decomposition

Decomposes non-negative integers into sums of distinct powers of two and uses
that decomposition to enumerate and partition subsets.

```go
package main

import (
	"fmt"

	bid "go_binary_index_decomposition"
)

func main() {
	n := uint64(13)
	fmt.Println(bid.Decompose(n)) // [1 4 8]
	fmt.Println(bid.Indices(n))   // [0 2 3]
	fmt.Println(bid.Count(n))     // 3

	mask, _ := bid.Sum([]int{0, 2, 3})
	fmt.Println(mask == n) // true

	parts, err := bid.Partition(0b1111, []uint64{0b0011, 0b1100})
	fmt.Println(parts, err) // [3 12] <nil>

	fmt.Println(bid.Subsets(0b101)) // [0 1 4 5]
}
```

## Why this exists

A `uint64` already *is* a subset of `{0, 1, ..., 63}`: bit `i` says whether the
power `1<<i` is in the set. The library makes that reading explicit and gives
the operations that follow from it — decomposition, membership, sum,
intersection, union, difference, subset enumeration, and partition validation —
without allocating a set type or pulling in a dependency.

The trade-off is range: everything is bounded by 64 bits. Callers who need
wider universes should use `math/big`, but most subset work fits comfortably in
a machine word and the arithmetic is then free.

## The awkward edge

`Decompose(0)` returns an empty slice, not `[]uint64{0}`. Zero is not a power
of two, and the empty set has no elements. Code that assumes a non-empty
result for every input will need to handle the zero case. Likewise, `Universe`
clamps widths above 64 to `^uint64(0)` rather than erroring, because there is
no wider mask to return.

## API

- `Decompose(n uint64) []uint64` — distinct powers of two summing to `n`, ascending.
- `Indices(n uint64) []int` — set bit positions of `n`, ascending.
- `Count(n uint64) int` — number of set bits.
- `Has(n uint64, i int) bool` — whether bit `i` is set; false when out of range.
- `Add(n uint64, i int) (uint64, error)` — set bit `i`; errors when out of range.
- `Remove(n uint64, i int) (uint64, error)` — clear bit `i`; removing an absent bit is a no-op.
- `Sum(indices []int) (uint64, error)` — mask from a list of positions; duplicates fold.
- `Universe(width int) uint64` — mask of bits `0..width-1`, clamped to 64 bits.
- `IsSubset(sub, universe uint64) bool` — subset test.
- `Intersect(a, b uint64) uint64` — common bits.
- `Union(a, b uint64) uint64` — bits in either.
- `Difference(a, b uint64) uint64` — bits in `a` not in `b`.
- `Partition(mask uint64, parts []uint64) ([]uint64, error)` — validates that `parts` covers `mask` exactly once.
- `Subsets(mask uint64) []uint64` — every subset of `mask`, in increasing numeric order.
- `ErrIndexOutOfRange`, `ErrNotSubset` — sentinel errors.
- `MaxBits` — 64.
