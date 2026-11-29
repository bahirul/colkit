# Top-K use cases

`TopK` incrementally retains only the K least- or greatest-priority values added to it. This supports large or live metrics, logs, traces, and profiling datasets without retaining or sorting the complete input.

## Retain the greatest values

The comparator follows `cmp.Compare` sign conventions. `MaxPriority` retains greater values and returns them greatest first.

```go
package main

import (
	"cmp"
	"fmt"
	"time"

	"github.com/bahirul/colkit"
)

func main() {
	durations := []time.Duration{12 * time.Millisecond, 80 * time.Millisecond, 25 * time.Millisecond, 140 * time.Millisecond}
	slowest := colkit.NewTopK(2, cmp.Compare[time.Duration], colkit.MaxPriority)
	for _, duration := range durations {
		slowest.Add(duration)
	}

	fmt.Println(slowest.Values()) // [140ms 80ms]
}
```

`MinPriority` retains the K least values and returns them least first. A comparator can rank structs by a selected field.

## Profile the hottest functions

```go
package main

import (
	"cmp"
	"fmt"
	"time"

	"github.com/bahirul/colkit"
)

type Sample struct {
	Function string
	CPUTime  time.Duration
}

func main() {
	samples := []Sample{{"parse", 8 * time.Millisecond}, {"render", 21 * time.Millisecond}, {"store", 13 * time.Millisecond}}
	hottest := colkit.NewTopK(2, func(a, b Sample) int {
		return cmp.Compare(a.CPUTime, b.CPUTime)
	}, colkit.MaxPriority)
	for _, sample := range samples {
		hottest.Add(sample)
	}

	for _, sample := range hottest.Values() {
		fmt.Println(sample.Function, sample.CPUTime)
	}
}
```

This prints `render 21ms` followed by `store 13ms`. Both examples are also compiled and run as Go examples in `top_k_test.go`.

## Stable ties and snapshots

Comparator-equal retained values appear in insertion order. When full, an earlier boundary tie wins and the new equal value is discarded. Duplicates are retained independently.

`Values` returns a ranked snapshot with independent slice storage and does not consume values. Elements are shallow copies, so referenced data can remain shared.

## Capacity and configuration

`Len` reports the retained count and `Cap` reports K. Zero capacity discards every addition. The zero value has the same disabled behavior and returns a non-nil empty snapshot. Negative capacity, a nil comparator, or an invalid order causes construction to panic.

Comparators must provide a consistent total preorder. Mutating retained data used by the comparator is unsupported. Comparator panics propagate.

## Complexity and concurrency

| Operation | Time | Additional space |
| --- | ---: | ---: |
| `Add` | O(log K) worst case | O(1) |
| `Values` | O(K log K) | O(K) |
| `Len`, `Cap` | O(1) | O(1) |

The selector retains O(K) values. It is not safe for concurrent access and must not be copied after first use.
