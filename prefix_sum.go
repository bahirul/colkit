package colkit

import "errors"

// Number is a numeric type supported by PrefixSum and RangeSum
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// ErrInvalidRange indicates invalid prefix-sum table bounds
var ErrInvalidRange = errors.New("colkit: invalid prefix-sum range")

// PrefixSum builds a leading-zero prefix-sum table from items
func PrefixSum[T Number](items []T) []T {
	prefix := make([]T, len(items)+1)
	for index, item := range items {
		prefix[index+1] = prefix[index] + item
	}

	return prefix
}

// RangeSum returns the sum represented by the half-open range [start, end)
func RangeSum[T Number](prefix []T, start, end int) (T, error) {
	if len(prefix) == 0 || start < 0 || end < 0 || start > end || end >= len(prefix) {
		var zero T

		return zero, ErrInvalidRange
	}

	return prefix[end] - prefix[start], nil
}
