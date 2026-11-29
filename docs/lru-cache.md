# LRU cache

`LRUCache` retains up to a fixed number of key-value pairs. A successful read, insertion, or update marks an entry as most recently used. Inserting beyond capacity removes the least recently used entry.

```go
cache := colkit.NewLRUCache[string, int](2)
cache.Put("first", 1)
cache.Put("second", 2)

value, found := cache.Get("first") // 1, true; "first" is now most recent
cache.Put("third", 3)              // evicts "second"
_, found = cache.Get("second")     // 0, false
```

An existing key can be updated without changing the cache length. The update also makes the entry most recently used.

```go
cache.Put("first", 10)
value, found := cache.Get("first") // 10, true
```

The `found` result distinguishes a stored zero value from a missing key. Keys use standard Go equality, and values are assigned without deep copying.

Keys that do not compare equal to themselves, such as `NaN` and comparable struct keys containing `NaN`, always miss on `Get`. `Put` ignores these keys without changing the cache contents or recency.

## Capacity and zero value

A capacity of zero creates a disabled cache: writes retain nothing, reads miss, and `Len` remains zero. The zero value has the same behavior and is ready to use.

```go
disabled := colkit.NewLRUCache[string, int](0)
disabled.Put("key", 1)
_, found := disabled.Get("key") // 0, false

var zero colkit.LRUCache[string, int]
zero.Put("key", 1)
length := zero.Len() // 0
```

Construction with a negative capacity panics. Capacity is fixed and cannot be resized.

## Concurrency and performance

`Get`, `Put`, and `Len` are safe for concurrent calls on the same non-nil cache. A successful `Get` changes recency, so it is a write to cache bookkeeping. An `LRUCache` must not be copied after first use.

Operations take expected O(1) time under standard Go map-hashing assumptions, excluding synchronization wait time. Internal retained state is O(capacity). The cache does not provide expiration, persistence, deletion, or deep-copy guarantees.
