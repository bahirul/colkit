package colkit

// Map transforms each item while preserving input order
func Map[T any, R any](items []T, transform func(T) R) []R {
	mapped := make([]R, 0, len(items))
	for _, item := range items {
		mapped = append(mapped, transform(item))
	}

	return mapped
}

// Filter returns items matching the predicate in input order
func Filter[T any](items []T, predicate func(T) bool) []T {
	filtered := make([]T, 0)
	for _, item := range items {
		if predicate(item) {
			filtered = append(filtered, item)
		}
	}

	return filtered
}

// Partition splits items by the predicate while preserving input order
func Partition[T any](items []T, predicate func(T) bool) (matched, unmatched []T) {
	matched = make([]T, 0)
	unmatched = make([]T, 0)
	for _, item := range items {
		if predicate(item) {
			matched = append(matched, item)
		} else {
			unmatched = append(unmatched, item)
		}
	}

	return matched, unmatched
}
