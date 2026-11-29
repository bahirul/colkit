package colkit_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/bahirul/colkit"
)

func TestBinarySearchFindsValues(t *testing.T) {
	items := []int{1, 3, 5, 7, 9}
	original := append([]int(nil), items...)
	tests := []struct {
		name      string
		target    int
		wantIndex int
	}{
		{name: "first", target: 1, wantIndex: 0},
		{name: "middle", target: 5, wantIndex: 2},
		{name: "last", target: 9, wantIndex: 4},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			index, found := colkit.BinarySearch(items, test.target)
			if !found || index != test.wantIndex {
				t.Fatalf("BinarySearch(%d) = (%d, %t), want (%d, true)", test.target, index, found, test.wantIndex)
			}
		})
	}

	if !reflect.DeepEqual(items, original) {
		t.Fatalf("BinarySearch() modified input: got %v, want %v", items, original)
	}
}

func TestBinarySearchReturnsFirstDuplicate(t *testing.T) {
	index, found := colkit.BinarySearch([]int{1, 3, 3, 3, 7}, 3)
	if !found || index != 1 {
		t.Fatalf("BinarySearch() = (%d, %t), want (1, true)", index, found)
	}
}

func TestBinarySearchReturnsInsertionIndex(t *testing.T) {
	items := []int{2, 4, 8}
	tests := []struct {
		name      string
		target    int
		wantIndex int
	}{
		{name: "before", target: 1, wantIndex: 0},
		{name: "between", target: 6, wantIndex: 2},
		{name: "after", target: 10, wantIndex: 3},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			index, found := colkit.BinarySearch(items, test.target)
			if found || index != test.wantIndex {
				t.Fatalf("BinarySearch(%d) = (%d, %t), want (%d, false)", test.target, index, found, test.wantIndex)
			}
		})
	}
}

func TestBinarySearchHandlesEmptyInput(t *testing.T) {
	tests := []struct {
		name  string
		items []int
	}{
		{name: "nil", items: nil},
		{name: "empty", items: []int{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			index, found := colkit.BinarySearch(test.items, 1)
			if found || index != 0 {
				t.Fatalf("BinarySearch() = (%d, %t), want (0, false)", index, found)
			}
		})
	}
}

func TestBinarySearchSupportsStringsAndNamedTypes(t *testing.T) {
	stringIndex, stringFound := colkit.BinarySearch([]string{"api", "platform", "web"}, "platform")
	if !stringFound || stringIndex != 1 {
		t.Fatalf("string BinarySearch() = (%d, %t), want (1, true)", stringIndex, stringFound)
	}

	type score int
	scoreIndex, scoreFound := colkit.BinarySearch([]score{10, 20, 30}, score(20))
	if !scoreFound || scoreIndex != 1 {
		t.Fatalf("named-type BinarySearch() = (%d, %t), want (1, true)", scoreIndex, scoreFound)
	}
}

func TestBinarySearchUsesCmpNaNOrdering(t *testing.T) {
	nan := math.NaN()
	items := []float64{nan, nan, -1, 2}

	index, found := colkit.BinarySearch(items, nan)
	if !found || index != 0 {
		t.Fatalf("NaN BinarySearch() = (%d, %t), want (0, true)", index, found)
	}
}
