package go_binary_index_decomposition

import (
	"errors"
	"reflect"
	"testing"
)

func TestDecompose(t *testing.T) {
	cases := []struct {
		name string
		n    uint64
		want []uint64
	}{
		{"zero", 0, []uint64{}},
		{"one", 1, []uint64{1}},
		{"two", 2, []uint64{2}},
		{"three", 3, []uint64{1, 2}},
		{"thirteen", 13, []uint64{1, 4, 8}},
		{"max", ^uint64(0), []uint64{
			1 << 0, 1 << 1, 1 << 2, 1 << 3, 1 << 4, 1 << 5, 1 << 6, 1 << 7,
			1 << 8, 1 << 9, 1 << 10, 1 << 11, 1 << 12, 1 << 13, 1 << 14, 1 << 15,
			1 << 16, 1 << 17, 1 << 18, 1 << 19, 1 << 20, 1 << 21, 1 << 22, 1 << 23,
			1 << 24, 1 << 25, 1 << 26, 1 << 27, 1 << 28, 1 << 29, 1 << 30, 1 << 31,
			1 << 32, 1 << 33, 1 << 34, 1 << 35, 1 << 36, 1 << 37, 1 << 38, 1 << 39,
			1 << 40, 1 << 41, 1 << 42, 1 << 43, 1 << 44, 1 << 45, 1 << 46, 1 << 47,
			1 << 48, 1 << 49, 1 << 50, 1 << 51, 1 << 52, 1 << 53, 1 << 54, 1 << 55,
			1 << 56, 1 << 57, 1 << 58, 1 << 59, 1 << 60, 1 << 61, 1 << 62, 1 << 63,
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Decompose(tc.n)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Decompose(%d) = %v, want %v", tc.n, got, tc.want)
			}
			var sum uint64
			for _, p := range got {
				sum += p
			}
			if sum != tc.n {
				t.Fatalf("sum of Decompose(%d) = %d", tc.n, sum)
			}
		})
	}
}

func TestDecomposePowersAreDistinct(t *testing.T) {
	got := Decompose(0b1011_0110)
	seen := map[uint64]bool{}
	for _, p := range got {
		if seen[p] {
			t.Fatalf("duplicate power %d in %v", p, got)
		}
		seen[p] = true
	}
}

func TestIndices(t *testing.T) {
	cases := []struct {
		n    uint64
		want []int
	}{
		{0, []int{}},
		{1, []int{0}},
		{13, []int{0, 2, 3}},
		{1 << 63, []int{63}},
		{^uint64(0), []int{
			0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
			16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31,
			32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47,
			48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63,
		}},
	}
	for _, tc := range cases {
		got := Indices(tc.n)
		if !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("Indices(%d) = %v, want %v", tc.n, got, tc.want)
		}
	}
}

func TestCount(t *testing.T) {
	cases := []struct {
		n    uint64
		want int
	}{
		{0, 0},
		{1, 1},
		{7, 3},
		{1 << 63, 1},
		{^uint64(0), 64},
	}
	for _, tc := range cases {
		if got := Count(tc.n); got != tc.want {
			t.Fatalf("Count(%d) = %d, want %d", tc.n, got, tc.want)
		}
	}
}

func TestHas(t *testing.T) {
	if !Has(0b1010, 1) {
		t.Fatal("Has(0b1010, 1) = false, want true")
	}
	if Has(0b1010, 0) {
		t.Fatal("Has(0b1010, 0) = true, want false")
	}
	if Has(0b1010, -1) {
		t.Fatal("Has with negative index = true, want false")
	}
	if Has(0b1010, 64) {
		t.Fatal("Has with index 64 = true, want false")
	}
}

func TestAdd(t *testing.T) {
	got, err := Add(0, 3)
	if err != nil {
		t.Fatalf("Add(0, 3) error: %v", err)
	}
	if got != 8 {
		t.Fatalf("Add(0, 3) = %d, want 8", got)
	}
	got, err = Add(8, 3)
	if err != nil {
		t.Fatalf("Add(8, 3) error: %v", err)
	}
	if got != 8 {
		t.Fatalf("Add(8, 3) = %d, want 8 (idempotent)", got)
	}
	if _, err := Add(0, 64); !errors.Is(err, ErrIndexOutOfRange) {
		t.Fatalf("Add(0, 64) error = %v, want ErrIndexOutOfRange", err)
	}
	if _, err := Add(0, -1); !errors.Is(err, ErrIndexOutOfRange) {
		t.Fatalf("Add(0, -1) error = %v, want ErrIndexOutOfRange", err)
	}
}

func TestRemove(t *testing.T) {
	got, err := Remove(0b1111, 2)
	if err != nil {
		t.Fatalf("Remove error: %v", err)
	}
	if got != 0b1011 {
		t.Fatalf("Remove(0b1111, 2) = %b, want 0b1011", got)
	}
	got, err = Remove(0b1000, 0)
	if err != nil {
		t.Fatalf("Remove error: %v", err)
	}
	if got != 0b1000 {
		t.Fatalf("Remove of absent power changed mask: %b", got)
	}
	if _, err := Remove(0, 64); !errors.Is(err, ErrIndexOutOfRange) {
		t.Fatalf("Remove(0, 64) error = %v, want ErrIndexOutOfRange", err)
	}
}

func TestSum(t *testing.T) {
	got, err := Sum([]int{0, 2, 3})
	if err != nil {
		t.Fatalf("Sum error: %v", err)
	}
	if got != 13 {
		t.Fatalf("Sum([0 2 3]) = %d, want 13", got)
	}
	got, err = Sum(nil)
	if err != nil {
		t.Fatalf("Sum(nil) error: %v", err)
	}
	if got != 0 {
		t.Fatalf("Sum(nil) = %d, want 0", got)
	}
	got, err = Sum([]int{1, 1, 1})
	if err != nil {
		t.Fatalf("Sum duplicates error: %v", err)
	}
	if got != 2 {
		t.Fatalf("Sum([1 1 1]) = %d, want 2", got)
	}
	if _, err := Sum([]int{64}); !errors.Is(err, ErrIndexOutOfRange) {
		t.Fatalf("Sum([64]) error = %v, want ErrIndexOutOfRange", err)
	}
}

func TestUniverse(t *testing.T) {
	cases := []struct {
		width int
		want  uint64
	}{
		{-3, 0},
		{0, 0},
		{1, 0b1},
		{4, 0b1111},
		{64, ^uint64(0)},
		{100, ^uint64(0)},
	}
	for _, tc := range cases {
		if got := Universe(tc.width); got != tc.want {
			t.Fatalf("Universe(%d) = %b, want %b", tc.width, got, tc.want)
		}
	}
}

func TestIsSubset(t *testing.T) {
	if !IsSubset(0b0101, 0b1101) {
		t.Fatal("IsSubset(0b0101, 0b1101) = false, want true")
	}
	if IsSubset(0b1110, 0b1101) {
		t.Fatal("IsSubset(0b1110, 0b1101) = true, want false")
	}
	if !IsSubset(0, 0) {
		t.Fatal("IsSubset(0, 0) = false, want true")
	}
}

func TestSetOperations(t *testing.T) {
	if got := Intersect(0b1100, 0b1010); got != 0b1000 {
		t.Fatalf("Intersect = %b, want 0b1000", got)
	}
	if got := Union(0b1100, 0b1010); got != 0b1110 {
		t.Fatalf("Union = %b, want 0b1110", got)
	}
	if got := Difference(0b1100, 0b1010); got != 0b0100 {
		t.Fatalf("Difference = %b, want 0b0100", got)
	}
}

func TestPartition(t *testing.T) {
	got, err := Partition(0b1111, []uint64{0b0011, 0b1100})
	if err != nil {
		t.Fatalf("Partition error: %v", err)
	}
	want := []uint64{0b0011, 0b1100}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Partition = %v, want %v", got, want)
	}

	if _, err := Partition(0b1111, []uint64{0b0011, 0b0100}); !errors.Is(err, ErrNotSubset) {
		t.Fatalf("missing coverage error = %v, want ErrNotSubset", err)
	}
	if _, err := Partition(0b1111, []uint64{0b0011, 0b0011, 0b1100}); !errors.Is(err, ErrNotSubset) {
		t.Fatalf("overlap error = %v, want ErrNotSubset", err)
	}
	if _, err := Partition(0b0111, []uint64{0b1000}); !errors.Is(err, ErrNotSubset) {
		t.Fatalf("outside mask error = %v, want ErrNotSubset", err)
	}

	got, err = Partition(0, nil)
	if err != nil {
		t.Fatalf("Partition(0, nil) error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("Partition(0, nil) = %v, want empty", got)
	}
}

func TestSubsets(t *testing.T) {
	got := Subsets(0b101)
	want := []uint64{0b000, 0b001, 0b100, 0b101}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Subsets(0b101) = %v, want %v", got, want)
	}

	got = Subsets(0)
	if !reflect.DeepEqual(got, []uint64{0}) {
		t.Fatalf("Subsets(0) = %v, want [0]", got)
	}

	// Every subset must be a subset of the original mask.
	for _, s := range Subsets(0b1111) {
		if !IsSubset(s, 0b1111) {
			t.Fatalf("Subsets produced non-subset %b", s)
		}
	}

	if got := Subsets(0b1111); len(got) != 16 {
		t.Fatalf("Subsets(0b1111) length = %d, want 16", len(got))
	}
}

func TestRoundTrip(t *testing.T) {
	values := []uint64{0, 1, 2, 3, 5, 8, 13, 21, 34, 55, 89, 144, 1 << 40, ^uint64(0)}
	for _, v := range values {
		sum, err := Sum(Indices(v))
		if err != nil {
			t.Fatalf("Sum(Indices(%d)) error: %v", v, err)
		}
		if sum != v {
			t.Fatalf("Sum(Indices(%d)) = %d", v, sum)
		}
	}
}
