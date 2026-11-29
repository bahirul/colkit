# Prefix-sum helper use cases

Prefix sums prepare a numeric slice for repeated constant-time range-sum queries. Construction takes O(n) time and stores one leading zero in addition to the accumulated values.

## `PrefixSum`

Build a prefix table from numeric values.

```go
items := []int{2, -1, 4, 3}
prefix := colkit.PrefixSum(items)

// prefix is []int{0, 2, 1, 5, 8}
```

The result has `len(items)+1` elements. Element zero is zero, and each following element is the sum of all preceding input elements. The returned table has independent storage and modifying it does not modify the input.

Nil and empty inputs both produce a non-nil table containing one zero.

## `RangeSum`

Read the sum of a half-open range `[start,end)` from a prefix table.

```go
prefix := colkit.PrefixSum([]int{2, -1, 4, 3})
sum, err := colkit.RangeSum(prefix, 1, 3)

// sum is 3, representing -1 + 4
// err is nil
```

The start index is included and the end index is excluded. Common boundaries behave as follows:

| Range | Result |
| --- | --- |
| `[0,n)` | Sum of the entire original slice |
| `[i,i+1)` | Original element at `i` |
| `[i,i)` | Zero |
| `[n,n)` | Zero |

`RangeSum` takes O(1) time and O(1) space. The prefix table must remain unchanged between construction and lookup.

## Invalid ranges

Valid bounds satisfy `0 <= start <= end <= len(prefix)-1`. A nil or empty prefix table, a negative bound, a start greater than the end, or an end past the original item count returns the numeric zero value and an error matching `colkit.ErrInvalidRange` with `errors.Is`.

`RangeSum` accepts any non-empty numeric slice as a prefix table. It validates bounds but does not verify the accumulated values.

## Numeric behavior

- Signed integers, unsigned integers, `uintptr`, floating-point values, and named types with those underlying types are supported.
- Arithmetic uses the instantiated type without widening, saturation, or overflow detection.
- Integer overflow follows ordinary Go arithmetic semantics for the type.
- Floating-point accumulation proceeds from left to right and retains IEEE-754 rounding, infinity, signed-zero, and NaN behavior.
- A floating-point range result subtracts two accumulated values, so rounding or cancellation can differ from directly summing that range.
- Unsigned accumulation and subtraction retain ordinary unsigned wraparound behavior.
