package colkit

import "cmp"

// BinarySearch returns the first target index or its ascending insertion index
func BinarySearch[T cmp.Ordered](items []T, target T) (index int, found bool) {
	low, high := 0, len(items)
	for low < high {
		middle := low + (high-low)/2
		if cmp.Compare(items[middle], target) < 0 {
			low = middle + 1
		} else {
			high = middle
		}
	}

	return low, low < len(items) && cmp.Compare(items[low], target) == 0
}
