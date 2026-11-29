# Memoization

`Memoize` wraps a deterministic, single-argument function and caches its first successful result for each key.

```go
loadName := colkit.Memoize(func(id int) string {
	return namesByID[id]
})

name := loadName(42)
```

The key type must be comparable and follows ordinary Go map-key equality. Values have no constraint, so zero values and nil values are cached. Results are copied shallowly: mutable data referenced by a cached slice, map, pointer, or interface remains shared between callers.

`Memoize` panics immediately when passed a nil function. If the wrapped function panics, the panic payload is propagated and the result is not cached. Calls for the same key that overlap an in-flight computation wait and receive the same successful result or panic outcome. A later call retries after a panic. Same-key recursive calls are unsupported because they wait for their own computation.

Computations for different keys may run concurrently. The returned function is safe for concurrent use, but callers remain responsible for synchronizing access to mutable data contained in returned values.

Successful results are retained for the lifetime of the returned function. There is no eviction, expiration, invalidation, size limit, or cache inspection, so high-cardinality or long-lived use can retain substantial memory. Excluding the wrapped function, cache lookup and bookkeeping take expected O(1) time under standard map-complexity assumptions. Storage is O(k) for `k` successful keys, plus temporary state for in-flight calls.

Comparable keys containing floating-point NaN values follow Go map behavior: NaN is not equal to itself and may not find an existing entry. Interface keys panic under ordinary map rules when their dynamic value is not comparable. Memoization suppresses later calls and their side effects, so the wrapped function should produce a stable result for each key.
