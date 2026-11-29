# Deque use cases

A deque stores an ordered sequence and allows values to be inserted, inspected, and removed at both ends. Choosing different ends lets a deque serve as either a first-in, first-out queue, a last-in, first-out stack, or a mixture of both.

## Working with both ends

```go
package main

import (
	"fmt"

	"github.com/bahirul/colkit"
)

func main() {
	deque := colkit.NewDeque[string]()
	deque.PushBack("middle")
	deque.PushFront("first")
	deque.PushBack("last")

	front, _ := deque.PopFront()
	back, _ := deque.PopBack()
	fmt.Println(front, back)
	// Output: first last
}
```

`PeekFront` and `PeekBack` inspect the corresponding value without removing or reordering it. Duplicate and zero values are retained independently.

## Empty and zero-value behavior

All peek and pop methods return the zero value of `T` and `false` when the deque is empty. `Len` reports the number of retained values. The zero value `Deque[T]{}` is ready to use, so construction with `NewDeque` is optional.

Values are stored using ordinary Go assignment semantics. Referenced data is not deep-copied and can remain shared with callers.

## Complexity, growth, and limits

| Operation | Time |
| --- | ---: |
| `PushFront`, `PushBack` | O(1) amortized |
| `PeekFront`, `PeekBack` | O(1) |
| `PopFront`, `PopBack` | O(1) amortized |
| `Len` | O(1) |

Storage grows automatically and geometrically as values are added. Growth preserves front-to-back order and does not overwrite retained values. Removed values are cleared from internal slots, but allocated storage can be retained and reused after removal rather than shrinking immediately.

A `Deque` must not be copied after first use because copies can share storage while tracking different positions. Deques are not safe for concurrent access. Callers must synchronize all shared access when any operation can mutate a deque. The type does not block or wait for values.
