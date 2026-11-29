# Join helper use cases

Join helpers combine related records from separate slices. `JoinBy` creates a right-side key index before matching left records, avoiding a complete right-side scan for every left item.

## `JoinBy`

Create an inner join from two slices with independently selected comparable keys.

```go
type Order struct {
	ID         int
	CustomerID int
}

type Customer struct {
	ID   int
	Name string
}

type OrderView struct {
	OrderID     int
	CustomerName string
}

views := colkit.JoinBy(
	orders,
	customers,
	func(order Order) int { return order.CustomerID },
	func(customer Customer) int { return customer.ID },
	func(order Order, customer Customer) OrderView {
		return OrderView{OrderID: order.ID, CustomerName: customer.Name}
	},
)
```

**Use it when:**

- related records are stored in separate in-memory slices
- matching keys are comparable Go values
- unmatched records should be omitted
- deterministic output order is required

## Cardinality and ordering

All records sharing a key participate in the join. Every matching pair produces one output value.

| Relationship | Output behavior |
| --- | --- |
| One-to-one | One merged value |
| One-to-many | One value for each matching right record |
| Many-to-one | One value for each matching left record |
| Many-to-many | Every matching left-right combination |

Output follows left-input order. For each left record, matches follow right-input order. Duplicate keys and duplicate records remain separate inputs rather than being deduplicated.

## Missing and empty inputs

`JoinBy` is an inner join, so unmatched records from either side are omitted. Nil, empty, or entirely unmatched inputs return a non-nil empty slice.

An empty left input skips all callbacks. With a non-empty left input and empty right input, the left key selector still runs for every left record, but the right selector and merge callback do not run.

## Complexity

For `n` left records, `m` right records, and `k` emitted pairs:

- Expected time is O(n + m + k)
- Additional space is O(m + k)
- Callback costs and memory retained by output values are additional

Many-to-many joins can create large outputs. A key shared by `p` left records and `q` right records emits `p × q` values.

For database-sized or streaming datasets, joining in the storage or query layer is generally preferable to loading complete datasets into memory.
