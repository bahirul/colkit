# Ring buffer use cases

A ring buffer retains a fixed number of values in first-in, first-out order. Once full, each new value replaces the oldest retained value. This is useful for bounded histories and recent-event windows where new data should always be accepted.

## FIFO storage and overwrite

```go
package main

import (
	"fmt"

	"github.com/bahirul/colkit"
)

func main() {
	buffer := colkit.NewRingBuffer[int](3)
	buffer.Push(1)
	buffer.Push(2)
	buffer.Push(3)
	buffer.Push(4)

	value, ok := buffer.Pop()
	fmt.Println(value, ok)
	// Output: 2 true
}
```

The fourth push overwrites `1`, the oldest value. The remaining pop order is `2`, `3`, then `4`. Duplicate and zero values are retained independently.

`Peek` returns the oldest value without removing or reordering it:

```go
package main

import (
	"fmt"

	"github.com/bahirul/colkit"
)

func main() {
	buffer := colkit.NewRingBuffer[string](2)
	buffer.Push("first")

	value, ok := buffer.Peek()
	fmt.Println(value, ok, buffer.Len())
	// Output: first true 1
}
```

## Empty, capacity, and zero-value behavior

`Peek` and `Pop` return the zero value of `T` and `false` when empty. `Len` reports the number of retained values, and `Cap` reports the fixed capacity.

Zero capacity is a valid disabled configuration. Pushes succeed but retain nothing. The zero value `RingBuffer[T]{}` behaves as a capacity-zero buffer and supports every operation without initialization. Construction panics for a negative capacity.

Values are stored using ordinary Go assignment semantics. Referenced data is not deep-copied and can remain shared with callers.

## Complexity and limits

| Operation | Time |
| --- | ---: |
| `Push` | O(1) |
| `Peek` | O(1) |
| `Pop` | O(1) |
| `Len` | O(1) |
| `Cap` | O(1) |

Constructed storage is O(capacity), and repeated operations do not grow it. Capacity cannot be changed after construction. A `RingBuffer` must not be copied after first use because copies can share storage while tracking different positions.

Ring buffers are not safe for concurrent access. Callers must synchronize all shared access when any operation can mutate a buffer. The type does not block or wait for values or available space.
