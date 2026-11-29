package colkit

// IndexBy builds a map from selected keys to items, with later items replacing
// earlier items with the same key
func IndexBy[T any, K comparable](items []T, key func(T) K) map[K]T {
	indexed := make(map[K]T, len(items))
	for _, item := range items {
		indexed[key(item)] = item
	}

	return indexed
}

// GroupBy groups items by selected keys while preserving their input order
func GroupBy[T any, K comparable](items []T, key func(T) K) map[K][]T {
	groups := make(map[K][]T)
	for _, item := range items {
		itemKey := key(item)
		groups[itemKey] = append(groups[itemKey], item)
	}

	return groups
}

// MapBy builds a map from selected keys to selected values, with later values
// replacing earlier values with the same key
func MapBy[T any, K comparable, V any](items []T, key func(T) K, value func(T) V) map[K]V {
	mapped := make(map[K]V, len(items))
	for _, item := range items {
		itemKey := key(item)
		mapped[itemKey] = value(item)
	}

	return mapped
}

// CreateLookup builds a set containing each distinct input value
func CreateLookup[T comparable](items []T) map[T]struct{} {
	lookup := make(map[T]struct{}, len(items))
	for _, item := range items {
		lookup[item] = struct{}{}
	}

	return lookup
}

// FrequencyMap counts the occurrences of each input value
func FrequencyMap[T comparable](items []T) map[T]int {
	frequencies := make(map[T]int)
	for _, item := range items {
		frequencies[item]++
	}

	return frequencies
}
