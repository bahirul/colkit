# Set helper use cases

Set helpers return distinct comparable values in deterministic, first-seen order. They build maps internally, trading expected O(n) or O(n + m) work and additional memory for faster membership checks than nested slice scans.

For small one-off comparisons, a direct loop may be simpler. Use these helpers when distinct-value semantics and predictable ordering match the problem.

## `Unique`

Remove duplicate values while preserving the order of their first appearance.

```go
numbers := []int{3, 1, 3, 2, 1}
unique := colkit.Unique(numbers)

// unique is []int{3, 1, 2}
```

**Use it when:**

- duplicate values should collapse into one value
- first-seen order must be preserved
- values are comparable Go types

## `Intersection`

Find distinct values that occur in both slices. Result order follows the left input.

```go
requested := []string{"read", "write", "read", "delete"}
allowed := []string{"read", "write"}

granted := colkit.Intersection(requested, allowed)

// granted is []string{"read", "write"}
```

**Use it when:**

- finding shared tags, permissions, IDs, or selections
- each matching value should appear once
- left-input order should determine result order

An empty input or two disjoint inputs produce a non-nil empty slice.

## `Difference`

Find distinct values present in the left slice and absent from the right slice. The operation is directional.

```go
required := []string{"name", "email", "phone", "email"}
provided := []string{"name", "phone"}

missing := colkit.Difference(required, provided)

// missing is []string{"email"}
```

**Use it when:**

- finding missing requirements or permissions
- comparing desired and current IDs
- removing excluded values while deduplicating the result

`Difference(left, right)` is not symmetric difference. Swapping the inputs can produce a different result. When `right` is empty, the result is equivalent to `Unique(left)`.

## Behavior summary

| Helper | Expected time | Result order | Duplicate behavior |
| --- | ---: | --- | --- |
| `Unique` | O(n) | First appearance in input | Each value appears once |
| `Intersection` | O(n + m) | First appearance in left | Each shared value appears once |
| `Difference` | O(n + m) | First appearance in left | Each left-only value appears once |

All helpers return a newly allocated, non-nil slice for nil or empty input and do not modify input slices. Values must be comparable. Elements are shallow copies, so data referenced by pointers remains shared. Floating-point values use standard Go equality and map-key behavior, including the usual `NaN` caveat.
