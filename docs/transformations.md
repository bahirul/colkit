# Transformation helpers

Transformation helpers process each input item once without modifying the input slice.

## Map

`Map` produces one output value for every input item and preserves input order:

```go
names := colkit.Map(users, func(user User) string {
	return user.Name
})
```

## Filter

`Filter` retains all matching items, including duplicates, in input order:

```go
adults := colkit.Filter(users, func(user User) bool {
	return user.Age >= 18
})
```

## Partition

`Partition` returns matching and non-matching items in one pass. Both result slices preserve relative input order:

```go
adults, minors := colkit.Partition(users, func(user User) bool {
	return user.Age >= 18
})
```

## MapBy

`MapBy` selects both the map key and value. Later values replace earlier values when selected keys repeat:

```go
namesByID := colkit.MapBy(
	users,
	func(user User) int { return user.ID },
	func(user User) string { return user.Name },
)
```

## Behavior and complexity

- Nil and empty inputs produce non-nil, writable empty results.
- A callback runs exactly once per input item and is not called for empty input.
- `MapBy` invokes the key selector before the value selector for each item.
- Callback panics propagate to the caller.
- Each helper takes O(n) time when callbacks take constant time.
- Slice helpers use O(n) result storage in the worst case. `MapBy` uses O(k) map storage for `k` distinct keys.
- Elements are shallow copies, so referenced data inside elements remains shared.
