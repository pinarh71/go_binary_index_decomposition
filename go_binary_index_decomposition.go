// Package go_binary_index_decomposition decomposes non-negative integers into
// sums of distinct powers of two and provides helpers for enumerating and
// partitioning the subsets those powers describe.
//
// The decomposition of n is exactly the set of bit positions set in n. That
// makes a single uint64 the canonical representation of a subset of
// {0, 1, ..., 63}, and lets subset arithmetic be plain integer arithmetic.
package go_binary_index_decomposition

import (
	"errors"
	"math/bits"
)

// MaxBits is the number of bit positions addressable by a uint64. The library
// treats every integer as a subset of {0, ..., MaxBits-1}.
const MaxBits = 64

// ErrIndexOutOfRange is returned when a caller asks about a bit position that
// a uint64 cannot represent.
var ErrIndexOutOfRange = errors.New("go_binary_index_decomposition: index out of range")

// ErrNotSubset is returned when a mask is not a subset of a universe mask.
var ErrNotSubset = errors.New("go_binary_index_decomposition: mask is not a subset of the universe")

// Decompose returns the distinct powers of two whose sum is n, in ascending
// order. Decompose(0) returns an empty slice rather than a slice containing
// zero: zero is not a power of two, and callers that enumerate subsets expect
// the empty set to have no elements.
func Decompose(n uint64) []uint64 {
	if n == 0 {
		return []uint64{}
	}
	out := make([]uint64, 0, bits.OnesCount64(n))
	for n != 0 {
		low := n & -n
		out = append(out, low)
		n ^= low
	}
	return out
}

// Indices returns the positions of the set bits in n, in ascending order.
// Index i in the result corresponds to the power 1<<i in Decompose(n).
func Indices(n uint64) []int {
	out := make([]int, 0, bits.OnesCount64(n))
	for n != 0 {
		i := bits.TrailingZeros64(n)
		out = append(out, i)
		n &^= 1 << uint(i)
	}
	return out
}

// Count returns the number of distinct powers of two in the decomposition of n.
func Count(n uint64) int {
	return bits.OnesCount64(n)
}

// Has reports whether the power 1<<i is part of the decomposition of n.
// It returns false when i is out of range.
func Has(n uint64, i int) bool {
	if i < 0 || i >= MaxBits {
		return false
	}
	return n&(1<<uint(i)) != 0
}

// Add returns n with the power 1<<i included. It reports an error when i is
// out of range so that a mistaken index is never silently dropped.
func Add(n uint64, i int) (uint64, error) {
	if i < 0 || i >= MaxBits {
		return n, ErrIndexOutOfRange
	}
	return n | 1<<uint(i), nil
}

// Remove returns n with the power 1<<i excluded. Removing a power that is not
// present is a no-op, not an error: set subtraction is total over the powers.
func Remove(n uint64, i int) (uint64, error) {
	if i < 0 || i >= MaxBits {
		return n, ErrIndexOutOfRange
	}
	return n &^ (1 << uint(i)), nil
}

// Sum returns the integer whose decomposition is exactly the powers listed in
// indices. Duplicate indices are folded together, matching the fact that a set
// cannot contain the same power twice. Out-of-range indices yield an error and
// a zero result.
func Sum(indices []int) (uint64, error) {
	var n uint64
	for _, i := range indices {
		if i < 0 || i >= MaxBits {
			return 0, ErrIndexOutOfRange
		}
		n |= 1 << uint(i)
	}
	return n, nil
}

// Universe returns the mask containing every power from 0 through width-1.
// A width of 0 yields 0; a width above MaxBits is clamped to MaxBits, since a
// uint64 cannot represent more positions.
func Universe(width int) uint64 {
	if width <= 0 {
		return 0
	}
	if width >= MaxBits {
		return ^uint64(0)
	}
	return 1<<uint(width) - 1
}

// IsSubset reports whether every power in sub also appears in universe.
func IsSubset(sub, universe uint64) bool {
	return sub&^universe == 0
}

// Intersect returns the powers common to a and b.
func Intersect(a, b uint64) uint64 {
	return a & b
}

// Union returns the powers present in either a or b.
func Union(a, b uint64) uint64 {
	return a | b
}

// Difference returns the powers in a that are not in b.
func Difference(a, b uint64) uint64 {
	return a &^ b
}

// Partition splits a mask into the parts of a partition of its powers. Each
// element of parts is a mask; the parts are returned in the order supplied.
// It returns ErrNotSubset if any part contributes a power outside mask, and
// ErrNotSubset if the parts do not cover mask exactly once. Overlapping or
// missing parts are rejected rather than silently resolved, because a caller
// asking for a partition wants a genuine one.
func Partition(mask uint64, parts []uint64) ([]uint64, error) {
	var seen uint64
	out := make([]uint64, len(parts))
	for i, p := range parts {
		if !IsSubset(p, mask) {
			return nil, ErrNotSubset
		}
		if seen&p != 0 {
			return nil, ErrNotSubset
		}
		seen |= p
		out[i] = p
	}
	if seen != mask {
		return nil, ErrNotSubset
	}
	return out, nil
}

// Subsets returns every subset of the powers in mask, as masks, in increasing
// numeric order. The empty subset is first and mask itself is last. The result
// has 1<<Count(mask) entries, so callers should keep mask small.
func Subsets(mask uint64) []uint64 {
	indices := Indices(mask)
	total := 1 << uint(len(indices))
	out := make([]uint64, 0, total)
	for bitset := 0; bitset < total; bitset++ {
		var sub uint64
		for j, idx := range indices {
			if bitset&(1<<uint(j)) != 0 {
				sub |= 1 << uint(idx)
			}
		}
		out = append(out, sub)
	}
	return out
}
