# BitSet use cases

A `BitSet` stores non-negative integer-indexed boolean flags in individual bits. It is useful for dense flags, membership by numeric ID, and performance-sensitive code where compact storage and cache locality matter.

## Set, query, and clear flags

```go
package main

import (
	"fmt"

	"github.com/bahirul/colkit"
)

func main() {
	var set colkit.BitSet
	set.Set(2)
	set.Set(65)

	fmt.Println(set.Has(2), set.Has(3), set.Count())
	set.Clear(2)
	fmt.Println(set.Count())
	// Output:
	// true false 2
	// 1
}
```

`Set` grows storage automatically and is idempotent. `Clear` is also idempotent. Querying or clearing a non-negative index beyond current storage is harmless and does not grow the set. `Set`, `Clear`, and `Has` panic for a negative index.

## Capacity, reset, and zero value

The zero value is an empty set ready for use. `NewBitSet` also creates an empty set. `NewBitSetWithCapacity(bits)` reserves enough initial storage for indexes below `bits`, but does not set those indexes or impose a maximum. A negative capacity panics.

`Reset` clears every flag while retaining storage for reuse. Clearing a high bit and resetting do not promise to release backing storage. A `BitSet` must not be copied after first use because copies can share backing storage.

## Complexity and memory

| Operation | Time |
| --- | ---: |
| In-range `Set` | O(1) |
| Growing `Set` | O(n) for that growth, O(1) amortized across sequential indexes |
| `Has` | O(1) |
| `Clear` | O(1) |
| `Count` | O(w) |
| `Reset` | O(w) |

Here, `w` is the number of allocated machine words. Storage is bit-packed and proportional to the highest allocated bit range rather than to the number of set bits. Setting one very large index therefore allocates the intervening dense range; a map is usually more appropriate for widely separated indexes.

Bit sets are not safe for concurrent access. Callers must synchronize shared access when any operation can mutate a set.
