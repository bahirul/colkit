# Search helper use cases

Search helpers locate values without scanning an entire collection. Binary search provides O(log n) lookup by requiring input values to be ordered and already sorted.

## `BinarySearch`

Find the first target value in an ascending sorted slice.

```go
items := []int{1, 3, 3, 7}
index, found := colkit.BinarySearch(items, 3)

// index is 1
// found is true
```

**Use it when:**

- values are already sorted in ascending order
- repeated searches make linear scans unnecessarily expensive
- the first duplicate or a missing value's insertion position is needed

## Missing values

A missing target returns `found == false` and the index where insertion would preserve ascending order.

```go
items := []int{1, 3, 7}
index, found := colkit.BinarySearch(items, 5)

// index is 2
// found is false
```

Boundary misses return predictable positions:

| Target position | Returned index |
| --- | ---: |
| Before every item | `0` |
| Between items | Index of the first larger item |
| After every item | `len(items)` |
| Nil or empty input | `0` |

## Requirements and behavior

- Input must be sorted in ascending order. Results for unsorted input are unspecified.
- Integers, floating-point values, strings, and named ordered types are supported.
- Duplicate targets return the first matching index.
- The input slice is not modified.
- Search uses O(log n) comparisons and O(1) auxiliary space.

Floating-point ordering follows `cmp.Compare`: NaN sorts before non-NaN values, and NaN values compare equal to one another for search purposes. Sorting and searching floating-point slices should use compatible ordering.

For a single search over a short unsorted slice, a direct loop is often simpler because sorting first costs O(n log n). Binary search is most useful when sorted data already exists or supports repeated queries.
