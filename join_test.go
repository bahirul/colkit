package colkit_test

import (
	"reflect"
	"testing"

	"github.com/bahirul/colkit"
)

type order struct {
	ID         int
	CustomerID int
}

type customer struct {
	ID   int
	Name string
}

type orderView struct {
	OrderID  int
	Customer string
}

func TestJoinByJoinsDifferentTypesAndOmitsUnmatchedItems(t *testing.T) {
	orders := []order{{ID: 1, CustomerID: 10}, {ID: 2, CustomerID: 20}, {ID: 3, CustomerID: 30}}
	customers := []customer{{ID: 20, Name: "Mina"}, {ID: 10, Name: "Ari"}, {ID: 40, Name: "Rafi"}}
	originalOrders := append([]order(nil), orders...)
	originalCustomers := append([]customer(nil), customers...)

	got := colkit.JoinBy(
		orders,
		customers,
		func(item order) int { return item.CustomerID },
		func(item customer) int { return item.ID },
		func(left order, right customer) orderView {
			return orderView{OrderID: left.ID, Customer: right.Name}
		},
	)
	want := []orderView{{OrderID: 1, Customer: "Ari"}, {OrderID: 2, Customer: "Mina"}}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JoinBy() = %#v, want %#v", got, want)
	}
	if !reflect.DeepEqual(orders, originalOrders) || !reflect.DeepEqual(customers, originalCustomers) {
		t.Fatal("JoinBy() modified an input")
	}
}

func TestJoinByExpandsManyToManyMatchesInStableOrder(t *testing.T) {
	type item struct {
		Key   string
		Value string
	}

	left := []item{{Key: "x", Value: "L1"}, {Key: "y", Value: "L2"}, {Key: "x", Value: "L3"}}
	right := []item{{Key: "x", Value: "R1"}, {Key: "x", Value: "R2"}, {Key: "y", Value: "R3"}}

	got := colkit.JoinBy(
		left,
		right,
		func(item item) string { return item.Key },
		func(item item) string { return item.Key },
		func(left, right item) string { return left.Value + ":" + right.Value },
	)
	want := []string{"L1:R1", "L1:R2", "L2:R3", "L3:R1", "L3:R2"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("JoinBy() = %v, want %v", got, want)
	}
}

func TestJoinBySupportsComparableStructKeys(t *testing.T) {
	type key struct {
		Region string
		ID     int
	}
	type item struct {
		Key   key
		Value string
	}

	left := []item{{Key: key{Region: "ap", ID: 1}, Value: "left"}}
	right := []item{{Key: key{Region: "ap", ID: 1}, Value: "right"}}
	got := colkit.JoinBy(
		left,
		right,
		func(item item) key { return item.Key },
		func(item item) key { return item.Key },
		func(left, right item) string { return left.Value + right.Value },
	)

	if !reflect.DeepEqual(got, []string{"leftright"}) {
		t.Fatalf("JoinBy() = %v, want [leftright]", got)
	}
}

func TestJoinByCallsCallbacksInSpecifiedOrder(t *testing.T) {
	left := []string{"L1", "L2", "L3"}
	right := []string{"R1", "R2", "R3"}
	leftKeys := map[string]int{"L1": 1, "L2": 2, "L3": 1}
	rightKeys := map[string]int{"R1": 1, "R2": 1, "R3": 2}
	var calls []string

	got := colkit.JoinBy(
		left,
		right,
		func(item string) int {
			calls = append(calls, "left:"+item)
			return leftKeys[item]
		},
		func(item string) int {
			calls = append(calls, "right:"+item)
			return rightKeys[item]
		},
		func(left, right string) string {
			calls = append(calls, "merge:"+left+":"+right)
			return left + right
		},
	)

	wantResult := []string{"L1R1", "L1R2", "L2R3", "L3R1", "L3R2"}
	wantCalls := []string{
		"right:R1", "right:R2", "right:R3",
		"left:L1", "merge:L1:R1", "merge:L1:R2",
		"left:L2", "merge:L2:R3",
		"left:L3", "merge:L3:R1", "merge:L3:R2",
	}
	if !reflect.DeepEqual(got, wantResult) {
		t.Fatalf("JoinBy() = %v, want %v", got, wantResult)
	}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("callback calls = %v, want %v", calls, wantCalls)
	}
}

func TestJoinByHandlesEmptyInputs(t *testing.T) {
	t.Run("empty left skips all callbacks", func(t *testing.T) {
		callbackCalls := 0
		joined := colkit.JoinBy(
			[]int(nil),
			[]int{1},
			func(item int) int {
				callbackCalls++
				return item
			},
			func(item int) int {
				callbackCalls++
				return item
			},
			func(left, right int) int {
				callbackCalls++
				return left + right
			},
		)
		joined = append(joined, 1)

		if callbackCalls != 0 {
			t.Fatalf("callback calls = %d, want 0", callbackCalls)
		}
		if joined == nil {
			t.Fatal("JoinBy() returned a nil slice")
		}
	})

	t.Run("empty right calls only left selector", func(t *testing.T) {
		leftCalls, rightCalls, mergeCalls := 0, 0, 0
		joined := colkit.JoinBy(
			[]int{1, 2},
			[]int{},
			func(item int) int {
				leftCalls++
				return item
			},
			func(item int) int {
				rightCalls++
				return item
			},
			func(left, right int) int {
				mergeCalls++
				return left + right
			},
		)

		if joined == nil || len(joined) != 0 {
			t.Fatalf("JoinBy() = %#v, want non-nil empty slice", joined)
		}
		if leftCalls != 2 || rightCalls != 0 || mergeCalls != 0 {
			t.Fatalf("callback counts = (%d, %d, %d), want (2, 0, 0)", leftCalls, rightCalls, mergeCalls)
		}
	})
}
