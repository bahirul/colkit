package colkit_test

import (
	"reflect"
	"testing"

	"github.com/bahirul/colkit"
)

func TestMap(t *testing.T) {
	items := []int{3, 1, 3}
	original := append([]int(nil), items...)
	var calls []int

	got := colkit.Map(items, func(item int) string {
		calls = append(calls, item)
		return string(rune('a' + item))
	})

	if !reflect.DeepEqual(got, []string{"d", "b", "d"}) {
		t.Fatalf("Map() = %v, want [d b d]", got)
	}
	if !reflect.DeepEqual(calls, items) {
		t.Fatalf("transform calls = %v, want %v", calls, items)
	}
	if !reflect.DeepEqual(items, original) {
		t.Fatalf("Map() modified input: got %v, want %v", items, original)
	}
}

func TestFilter(t *testing.T) {
	items := []int{3, 2, 2, 1, 4}
	original := append([]int(nil), items...)
	var calls []int

	got := colkit.Filter(items, func(item int) bool {
		calls = append(calls, item)
		return item%2 == 0
	})

	if !reflect.DeepEqual(got, []int{2, 2, 4}) {
		t.Fatalf("Filter() = %v, want [2 2 4]", got)
	}
	if !reflect.DeepEqual(calls, items) {
		t.Fatalf("predicate calls = %v, want %v", calls, items)
	}
	if !reflect.DeepEqual(items, original) {
		t.Fatalf("Filter() modified input: got %v, want %v", items, original)
	}
}

func TestPartition(t *testing.T) {
	items := []int{3, 2, 2, 1, 4}
	original := append([]int(nil), items...)
	var calls []int

	matched, unmatched := colkit.Partition(items, func(item int) bool {
		calls = append(calls, item)
		return item%2 == 0
	})

	if !reflect.DeepEqual(matched, []int{2, 2, 4}) {
		t.Fatalf("Partition() matched = %v, want [2 2 4]", matched)
	}
	if !reflect.DeepEqual(unmatched, []int{3, 1}) {
		t.Fatalf("Partition() unmatched = %v, want [3 1]", unmatched)
	}
	if !reflect.DeepEqual(calls, items) {
		t.Fatalf("predicate calls = %v, want %v", calls, items)
	}
	if !reflect.DeepEqual(items, original) {
		t.Fatalf("Partition() modified input: got %v, want %v", items, original)
	}
}

func TestTransformationsReturnWritableSlicesForEmptyInput(t *testing.T) {
	calls := 0
	predicate := func(item int) bool {
		calls++
		return true
	}

	mapped := colkit.Map([]int(nil), func(item int) string {
		calls++
		return ""
	})
	mapped = append(mapped, "value")
	filtered := colkit.Filter([]int{}, predicate)
	filtered = append(filtered, 1)
	matched, unmatched := colkit.Partition([]int(nil), predicate)
	matched = append(matched, 1)
	unmatched = append(unmatched, 2)

	if calls != 0 {
		t.Fatalf("empty input callback calls = %d, want 0", calls)
	}
	if mapped == nil || filtered == nil || matched == nil || unmatched == nil {
		t.Fatal("an empty-input transformation returned a nil slice")
	}
}

func TestFilterAndPartitionWithOneEmptySide(t *testing.T) {
	filtered := colkit.Filter([]int{1, 3}, func(item int) bool { return item%2 == 0 })
	if filtered == nil || len(filtered) != 0 {
		t.Fatalf("Filter() = %#v, want non-nil empty slice", filtered)
	}

	matched, unmatched := colkit.Partition([]int{2, 4}, func(item int) bool { return item%2 == 0 })
	if !reflect.DeepEqual(matched, []int{2, 4}) {
		t.Fatalf("Partition() matched = %v, want [2 4]", matched)
	}
	if unmatched == nil || len(unmatched) != 0 {
		t.Fatalf("Partition() unmatched = %#v, want non-nil empty slice", unmatched)
	}

	matched, unmatched = colkit.Partition([]int{1, 3}, func(item int) bool { return item%2 == 0 })
	if matched == nil || len(matched) != 0 {
		t.Fatalf("Partition() matched = %#v, want non-nil empty slice", matched)
	}
	if !reflect.DeepEqual(unmatched, []int{1, 3}) {
		t.Fatalf("Partition() unmatched = %v, want [1 3]", unmatched)
	}
}

func TestTransformationCallbackPanicsPropagate(t *testing.T) {
	panicValue := &struct{ message string }{message: "callback panic"}

	defer func() {
		if recovered := recover(); recovered != panicValue {
			t.Fatalf("recovered panic = %#v, want %#v", recovered, panicValue)
		}
	}()

	colkit.Map([]int{1}, func(int) int {
		panic(panicValue)
	})
}

func TestTransformationsAllowNilCallbacksForEmptyInput(t *testing.T) {
	var transform func(int) string
	var predicate func(int) bool

	mapped := colkit.Map([]int(nil), transform)
	filtered := colkit.Filter([]int(nil), predicate)
	matched, unmatched := colkit.Partition([]int(nil), predicate)

	if mapped == nil || filtered == nil || matched == nil || unmatched == nil {
		t.Fatal("an empty-input transformation with a nil callback returned a nil slice")
	}
}
