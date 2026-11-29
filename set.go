package colkit

// Unique returns distinct items in first-seen order
func Unique[T comparable](items []T) []T {
	unique := make([]T, 0, len(items))
	seen := make(map[T]struct{}, len(items))
	for _, item := range items {
		if _, exists := seen[item]; exists {
			continue
		}

		seen[item] = struct{}{}
		unique = append(unique, item)
	}

	return unique
}

// Intersection returns distinct items shared by both inputs in left-input order
func Intersection[T comparable](left, right []T) []T {
	rightLookup := CreateLookup(right)
	intersection := make([]T, 0)
	added := make(map[T]struct{})
	for _, item := range left {
		if _, exists := rightLookup[item]; !exists {
			continue
		}
		if _, exists := added[item]; exists {
			continue
		}

		added[item] = struct{}{}
		intersection = append(intersection, item)
	}

	return intersection
}

// Difference returns distinct left-only items in left-input order
func Difference[T comparable](left, right []T) []T {
	rightLookup := CreateLookup(right)
	difference := make([]T, 0)
	added := make(map[T]struct{})
	for _, item := range left {
		if _, excluded := rightLookup[item]; excluded {
			continue
		}
		if _, exists := added[item]; exists {
			continue
		}

		added[item] = struct{}{}
		difference = append(difference, item)
	}

	return difference
}
