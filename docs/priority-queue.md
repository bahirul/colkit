# Priority queue use cases

A priority queue repeatedly selects the least or greatest value without sorting the entire collection after each insertion. `PriorityQueue` uses a caller-supplied comparator, so priority can come from a field rather than from the complete value.

## Minimum priority

The comparator follows `cmp.Compare` sign conventions: a negative result places `a` before `b`, zero gives both values equal priority, and a positive result places `a` after `b`. Only the sign matters.

```go
queue := colkit.NewPriorityQueue(cmp.Compare[int], colkit.MinPriority)
queue.Push(4)
queue.Push(1)
queue.Push(3)

value, ok := queue.Pop()
// value is 1
// ok is true
```

`MinPriority` selects values from least to greatest. `MaxPriority` uses the same comparator and selects values from greatest to least.

```go
queue := colkit.NewPriorityQueue(cmp.Compare[int], colkit.MaxPriority)
queue.Push(4)
queue.Push(1)

value, _ := queue.Pop()
// value is 4
```

## Stable equal priorities

Values that compare equal are returned in insertion order, including when other priorities are inserted between them.

```go
type job struct {
	name     string
	priority int
}

queue := colkit.NewPriorityQueue(func(a, b job) int {
	return cmp.Compare(a.priority, b.priority)
}, colkit.MinPriority)
queue.Push(job{name: "first", priority: 2})
queue.Push(job{name: "urgent", priority: 1})
queue.Push(job{name: "second", priority: 2})

// Pop returns urgent, then first, then second
```

Duplicate values are stored separately. Stored values are shallow copies. Mutating referenced data used by the comparator after insertion can invalidate the ordering and is unsupported.

## Empty and zero-value behavior

`Peek` and `Pop` return the zero value and `false` on an empty queue. `Peek` does not remove or reorder a value. `Len` returns the current number of stored values.

The zero value `PriorityQueue[T]{}` supports `Len`, `Peek`, and `Pop` as an empty queue. It cannot support `Push` because `T any` has no intrinsic order; `Push` therefore panics with a missing-comparator error. `NewPriorityQueue` is required before adding values.

Construction panics for a nil comparator or an invalid `PriorityOrder`. Comparator panics propagate. A comparator must provide a consistent total preorder, and its results must not change for stored values.

## Complexity and limits

| Operation | Time |
| --- | ---: |
| `Push` | O(log n) |
| `Peek` | O(1) |
| `Pop` | O(log n) |
| `Len` | O(1) |

Storage is O(n). Comparator execution costs and memory reachable through stored values are additional. The insertion sequence used for stability is finite; `Push` panics before that sequence can wrap and silently violate stable ordering.

Priority queues are not safe for concurrent access. Callers must synchronize reads and writes when a queue is shared across goroutines.
