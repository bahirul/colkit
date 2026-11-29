# Lookup helper use cases

The lookup helpers trade a one-time expected O(n) map construction for expected O(1) key lookups. Use them when the resulting map will simplify code or serve repeated queries. For a single search through a small slice, a direct loop may be clearer and avoid allocating a map.

## Shared example type

```go
type User struct {
	ID   int
	Name string
	Team string
}

users := []User{
	{ID: 1, Name: "Ari", Team: "platform"},
	{ID: 2, Name: "Mina", Team: "api"},
	{ID: 3, Name: "Rafi", Team: "platform"},
}
```

## `IndexBy`

Build a map that stores one item for each selected key.

```go
usersByID := colkit.IndexBy(users, func(user User) int {
	return user.ID
})

user, found := usersByID[2]
```

**Use it when:**

- IDs or other keys are expected to identify one item
- the same collection will be searched by key more than once
- repeated linear scans should be replaced with direct map access

If multiple items produce the same key, the last item in input order wins. Use `GroupBy` instead when duplicate keys must be retained.

## `GroupBy`

Build a map from each selected key to all matching items. Item order within each group matches input order.

```go
usersByTeam := colkit.GroupBy(users, func(user User) string {
	return user.Team
})

platformUsers := usersByTeam["platform"]
```

**Use it when:**

- one category can contain multiple items
- items need to be processed or displayed by category
- the same categories will be queried repeatedly

Reading a missing key returns a nil slice. Reading a group is O(1), while processing its items is O(k) for a group containing `k` items.

## `CreateLookup`

Build a set from comparable values. Test membership using Go's comma-ok map access.

```go
allowedRoles := colkit.CreateLookup([]string{"admin", "editor"})

_, allowed := allowedRoles["editor"]
if allowed {
	// grant access
}
```

**Use it when:**

- an allowlist, denylist, or selected set requires repeated checks
- only membership matters, not an associated value
- duplicate input values should collapse into one entry

The map values use `struct{}` because membership is represented by the presence of a key.

## `FrequencyMap`

Count how often each comparable value occurs.

```go
languages := []string{"go", "rust", "go", "go"}
counts := colkit.FrequencyMap(languages)

goCount := counts["go"]         // 3
pythonCount := counts["python"] // 0
```

**Use it when:**

- generating histograms or summary counts
- detecting duplicates
- finding popular or repeated values

A key not present in the map reads as zero, following normal Go map behavior.

## Behavior summary

| Helper | Build time | Expected lookup | Duplicate behavior |
| --- | ---: | ---: | --- |
| `IndexBy` | O(n) | O(1) | Last item for a key wins |
| `GroupBy` | O(n) | O(1) to locate a group | Every item is retained in input order |
| `CreateLookup` | O(n) | O(1) membership check | Equal values become one key |
| `FrequencyMap` | O(n) | O(1) count lookup | Equal values increase the count |

All helpers return a non-nil, writable map for nil or empty input. They do not modify the input slice. Keys and values are copied shallowly, so referenced data inside an item remains shared.
