package colkit_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/bahirul/colkit"
)

func TestPrefixSumBuildsLeadingZeroTable(t *testing.T) {
	items := []int{4, -2, 7, -3}
	original := append([]int(nil), items...)

	prefix := colkit.PrefixSum(items)
	want := []int{0, 4, 2, 9, 6}
	if !reflect.DeepEqual(prefix, want) {
		t.Fatalf("PrefixSum() = %v, want %v", prefix, want)
	}

	if !reflect.DeepEqual(items, original) {
		t.Fatalf("PrefixSum() modified input: got %v, want %v", items, original)
	}

	prefix[1] = 99
	if items[0] != 4 {
		t.Fatalf("modifying PrefixSum() result changed input: got %v", items)
	}
}

func TestPrefixSumSupportsNumericTypes(t *testing.T) {
	type score int16

	named := colkit.PrefixSum([]score{2, 3, -1})
	if want := []score{0, 2, 5, 4}; !reflect.DeepEqual(named, want) {
		t.Fatalf("named PrefixSum() = %v, want %v", named, want)
	}

	floats := colkit.PrefixSum([]float64{1.5, -0.25, 2})
	if want := []float64{0, 1.5, 1.25, 3.25}; !reflect.DeepEqual(floats, want) {
		t.Fatalf("float PrefixSum() = %v, want %v", floats, want)
	}

	unsigned := colkit.PrefixSum([]uint{1, 2, 3})
	if want := []uint{0, 1, 3, 6}; !reflect.DeepEqual(unsigned, want) {
		t.Fatalf("unsigned PrefixSum() = %v, want %v", unsigned, want)
	}
}

func TestPrefixSumHandlesNilAndEmptyInput(t *testing.T) {
	tests := []struct {
		name  string
		items []int
	}{
		{name: "nil", items: nil},
		{name: "empty", items: []int{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			prefix := colkit.PrefixSum(test.items)
			if prefix == nil || len(prefix) != 1 || prefix[0] != 0 {
				t.Fatalf("PrefixSum() = %#v, want non-nil [0]", prefix)
			}

			prefix[0] = 1
		})
	}
}

func TestRangeSumReturnsHalfOpenRangeSums(t *testing.T) {
	prefix := colkit.PrefixSum([]int{2, -1, 4, 3})
	tests := []struct {
		name       string
		start, end int
		want       int
	}{
		{name: "whole", start: 0, end: 4, want: 8},
		{name: "interior", start: 1, end: 3, want: 3},
		{name: "single element", start: 2, end: 3, want: 4},
		{name: "empty at start", start: 0, end: 0, want: 0},
		{name: "empty at end", start: 4, end: 4, want: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := colkit.RangeSum(prefix, test.start, test.end)
			if err != nil || got != test.want {
				t.Fatalf("RangeSum(%d, %d) = (%d, %v), want (%d, nil)", test.start, test.end, got, err, test.want)
			}
		})
	}
}

func TestRangeSumSupportsEmptyPrefixTable(t *testing.T) {
	prefix := colkit.PrefixSum([]int(nil))

	got, err := colkit.RangeSum(prefix, 0, 0)
	if err != nil || got != 0 {
		t.Fatalf("RangeSum(0, 0) = (%d, %v), want (0, nil)", got, err)
	}
}

func TestRangeSumRejectsInvalidRanges(t *testing.T) {
	tests := []struct {
		name       string
		prefix     []int
		start, end int
	}{
		{name: "nil table", prefix: nil, start: 0, end: 0},
		{name: "empty table", prefix: []int{}, start: 0, end: 0},
		{name: "negative start", prefix: []int{0, 1}, start: -1, end: 1},
		{name: "negative end", prefix: []int{0, 1}, start: 0, end: -1},
		{name: "reversed", prefix: []int{0, 1, 3}, start: 2, end: 1},
		{name: "end past items", prefix: []int{0, 1, 3}, start: 0, end: 3},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := colkit.RangeSum(test.prefix, test.start, test.end)
			if got != 0 {
				t.Fatalf("RangeSum() value = %d, want 0", got)
			}

			if !errors.Is(err, colkit.ErrInvalidRange) {
				t.Fatalf("RangeSum() error = %v, want ErrInvalidRange", err)
			}
		})
	}
}

func TestRangeSumDoesNotModifyPrefix(t *testing.T) {
	prefix := []int{0, 2, 5}
	original := append([]int(nil), prefix...)

	_, err := colkit.RangeSum(prefix, 0, 2)
	if err != nil {
		t.Fatalf("RangeSum() error = %v, want nil", err)
	}

	if !reflect.DeepEqual(prefix, original) {
		t.Fatalf("RangeSum() modified prefix: got %v, want %v", prefix, original)
	}
}
