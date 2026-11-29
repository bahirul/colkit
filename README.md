# colkit

[![Tests](https://github.com/bahirul/colkit/actions/workflows/test.yml/badge.svg)](https://github.com/bahirul/colkit/actions/workflows/test.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/bahirul/colkit.svg)](https://pkg.go.dev/github.com/bahirul/colkit)

Generic collection algorithms and data structures for Go.

## Why use colkit?

- **Type-safe generics:** work with your own Go types without reflection or type assertions.
- **Predictable behavior:** documented ordering, duplicate handling, concurrency guarantees, and complexity.
- **Focused toolkit:** use common helpers, memoization, caching, and priority queues through small APIs.
- **Lightweight:** rely only on the Go standard library.

## Installation

```sh
go get github.com/bahirul/colkit
```

## Quick example

Index a slice by ID for fast repeated lookups:

```go
users := []User{
	{ID: 1, Name: "Alice"},
	{ID: 2, Name: "Bob"},
}

usersByID := colkit.IndexBy(users, func(user User) int {
	return user.ID
})

user := usersByID[2] // User{ID: 2, Name: "Bob"}
```

## Lookup helpers

| Function | Short description | Example | Use when |
| --- | --- | --- | --- |
| `IndexBy` | Index items by a selected key | `usersByID := colkit.IndexBy(users, func(u User) int { return u.ID })` | Repeated access to one item by ID or another unique key |
| `GroupBy` | Group items by a selected key | `usersByTeam := colkit.GroupBy(users, func(u User) string { return u.Team })` | Multiple items can belong to the same category |
| `CreateLookup` | Build a set for membership checks | `allowed := colkit.CreateLookup([]string{"read", "write"})` | Repeated membership checks for comparable values |
| `FrequencyMap` | Count occurrences of values | `counts := colkit.FrequencyMap([]string{"go", "go", "rust"})` | Counting repeated comparable values |

Each helper builds its map in expected O(n) time. Subsequent map lookups are expected O(1). See [Detailed lookup use cases](docs/lookup.md) for complete examples and selection guidance.

## Transformation helpers

| Function | Short description | Example | Use when |
| --- | --- | --- | --- |
| `Map` | Transform each item | `names := colkit.Map(users, func(u User) string { return u.Name })` | Every input item produces one output value |
| `Filter` | Keep matching items | `adults := colkit.Filter(users, func(u User) bool { return u.Age >= 18 })` | Only items satisfying a condition are needed |
| `Partition` | Split items into matching and non-matching slices | `adults, minors := colkit.Partition(users, func(u User) bool { return u.Age >= 18 })` | Both sides of a condition are needed |
| `MapBy` | Build selected keys and values | `names := colkit.MapBy(users, func(u User) int { return u.ID }, func(u User) string { return u.Name })` | A lookup needs values projected from each item |

Transformation helpers preserve input order in slice results and run in O(n) time with constant-time callbacks. `MapBy` uses the last value when keys repeat.

## Set helpers

| Function | Short description | Example | Use when |
| --- | --- | --- | --- |
| `Unique` | Remove duplicate values | `unique := colkit.Unique([]int{2, 1, 2})` | Distinct values are needed in first-seen order |
| `Intersection` | Find values shared by two slices | `shared := colkit.Intersection(left, right)` | Finding the distinct overlap between two collections |
| `Difference` | Find left-side values missing from the right | `missing := colkit.Difference(left, right)` | Finding distinct values in one collection but not another |

Set helpers preserve first-seen order and use distinct-value semantics. See [Detailed set use cases](docs/set.md) for examples and edge cases.

## Search helpers

| Function | Short description | Example | Use when |
| --- | --- | --- | --- |
| `BinarySearch` | Search an ascending sorted slice | `index, found := colkit.BinarySearch(items, target)` | Fast lookup or insertion-point discovery in sorted ordered values |

Binary search runs in O(log n) time and returns the first matching index or the target's insertion index. See [Detailed search use cases](docs/search.md) for preconditions and examples.

## Bit sets

| Type | Short description | Example | Use when |
| --- | --- | --- | --- |
| `BitSet` | Store integer-indexed flags in individual bits | `flags.Set(42); enabled := flags.Has(42)` | Dense numeric flags need compact storage and fast access |

Bit sets grow dynamically and support zero-value use. See [Detailed BitSet use cases](docs/bit-set.md) for index rules, capacity, complexity, and concurrency behavior.

## Join helpers

| Function | Short description | Example | Use when |
| --- | --- | --- | --- |
| `JoinBy` | Inner-join two slices by selected keys | `joined := colkit.JoinBy(left, right, leftKey, rightKey, merge)` | Combining matching records without nested full-slice scans |

Join results preserve left-input order and right-input order within each matching key. See [Detailed join use cases](docs/join.md) for cardinality and complexity guidance.

## Prefix-sum helpers

| Function | Short description | Example | Use when |
| --- | --- | --- | --- |
| `PrefixSum` | Build a leading-zero cumulative total table | `prefix := colkit.PrefixSum(values)` | Repeated range totals are needed for numeric slices |
| `RangeSum` | Read a half-open range total | `total, err := colkit.RangeSum(prefix, start, end)` | Constant-time totals are needed after prefix construction |

Prefix construction takes O(n), while valid range queries take O(1). See [Detailed prefix-sum use cases](docs/prefix-sum.md) for range rules and numeric caveats.

## Memoization helpers

| Function | Short description | Example | Use when |
| --- | --- | --- | --- |
| `Memoize` | Cache successful function results by key | `cached := colkit.Memoize(expensive)` | Deterministic computations repeat for comparable keys |

Memoization is concurrency-safe and shares an in-flight computation between equal keys. See [Detailed memoization use cases](docs/memoize.md) for panic, memory, and concurrency behavior.

## Cache helpers

| Type | Short description | Example | Use when |
| --- | --- | --- | --- |
| `LRUCache` | Store a bounded set of recently used values | `cache := colkit.NewLRUCache[string, Item](100)` | Expected O(1) bounded caching and eviction are needed |

Successful reads and updates affect eviction recency. See [Detailed LRU cache use cases](docs/lru-cache.md) for capacity, zero-value, and concurrency behavior.

## Queue helpers

| Type | Short description | Example | Use when |
| --- | --- | --- | --- |
| `Deque` | Insert and remove values at both ends | `deque := colkit.NewDeque[Task]()` | A growable queue or stack needs constant-time access at both ends |
| `PriorityQueue` | Retrieve values by stable min or max priority | `queue := colkit.NewPriorityQueue(compare, colkit.MinPriority)` | Repeated priority-ordered insertion and removal are needed |
| `RingBuffer` | Retain a fixed-size FIFO window | `buffer := colkit.NewRingBuffer[Event](100)` | New values should overwrite the oldest values at a fixed capacity |

Deques grow as needed, equal-priority queue values retain insertion order, and ring buffers overwrite their oldest value when full. See [Detailed deque use cases](docs/deque.md), [priority queue use cases](docs/priority-queue.md), and [ring buffer use cases](docs/ring-buffer.md).

## Selection helpers

| Type | Short description | Example | Use when |
| --- | --- | --- | --- |
| `TopK` | Incrementally retain the K least or greatest values | `top := colkit.NewTopK(10, compare, colkit.MaxPriority)` | Large or live datasets need bounded ranked selection |

Top-K ingestion retains O(K) values and takes O(log K) time per addition. See [Detailed Top-K use cases](docs/top-k.md) for ordering, stable ties, and snapshot behavior.

## License

colkit is available under the [MIT License](LICENSE).
