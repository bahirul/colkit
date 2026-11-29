package colkit_test

import (
	"reflect"
	"testing"

	"github.com/bahirul/colkit"
)

type setItem struct {
	ID   int
	Name string
}

func TestUnique(t *testing.T) {
	items := []int{3, 1, 3, 2, 1}
	original := append([]int(nil), items...)

	got := colkit.Unique(items)
	want := []int{3, 1, 2}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Unique() = %v, want %v", got, want)
	}
	if !reflect.DeepEqual(items, original) {
		t.Fatalf("Unique() modified input: got %v, want %v", items, original)
	}
}

func TestIntersection(t *testing.T) {
	left := []int{3, 1, 2, 3, 4, 2}
	right := []int{2, 3, 3, 5}
	originalLeft := append([]int(nil), left...)
	originalRight := append([]int(nil), right...)

	got := colkit.Intersection(left, right)
	want := []int{3, 2}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Intersection() = %v, want %v", got, want)
	}
	if !reflect.DeepEqual(left, originalLeft) || !reflect.DeepEqual(right, originalRight) {
		t.Fatal("Intersection() modified an input")
	}
}

func TestIntersectionDisjointAndIdenticalInputs(t *testing.T) {
	disjoint := colkit.Intersection([]string{"a", "b"}, []string{"c"})
	if len(disjoint) != 0 || disjoint == nil {
		t.Fatalf("disjoint Intersection() = %#v, want non-nil empty slice", disjoint)
	}

	identical := colkit.Intersection([]string{"b", "a", "b"}, []string{"b", "a", "b"})
	if !reflect.DeepEqual(identical, []string{"b", "a"}) {
		t.Fatalf("identical Intersection() = %v, want [b a]", identical)
	}
}

func TestDifference(t *testing.T) {
	left := []int{3, 1, 2, 3, 4, 2}
	right := []int{2, 5, 2}
	originalLeft := append([]int(nil), left...)
	originalRight := append([]int(nil), right...)

	got := colkit.Difference(left, right)
	want := []int{3, 1, 4}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Difference() = %v, want %v", got, want)
	}
	if !reflect.DeepEqual(left, originalLeft) || !reflect.DeepEqual(right, originalRight) {
		t.Fatal("Difference() modified an input")
	}

	reverse := colkit.Difference(right, left)
	if !reflect.DeepEqual(reverse, []int{5}) {
		t.Fatalf("reverse Difference() = %v, want [5]", reverse)
	}
}

func TestDifferenceWithEmptyRightMatchesUnique(t *testing.T) {
	left := []string{"b", "a", "b"}

	got := colkit.Difference(left, nil)
	want := colkit.Unique(left)

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Difference(left, nil) = %v, want %v", got, want)
	}
}

func TestSetOperationsSupportComparableStructs(t *testing.T) {
	a := setItem{ID: 1, Name: "one"}
	b := setItem{ID: 2, Name: "two"}

	unique := colkit.Unique([]setItem{a, b, a})
	if !reflect.DeepEqual(unique, []setItem{a, b}) {
		t.Fatalf("Unique() structs = %#v, want %#v", unique, []setItem{a, b})
	}

	intersection := colkit.Intersection([]setItem{a, b}, []setItem{b})
	if !reflect.DeepEqual(intersection, []setItem{b}) {
		t.Fatalf("Intersection() structs = %#v, want %#v", intersection, []setItem{b})
	}

	difference := colkit.Difference([]setItem{a, b}, []setItem{b})
	if !reflect.DeepEqual(difference, []setItem{a}) {
		t.Fatalf("Difference() structs = %#v, want %#v", difference, []setItem{a})
	}
}

func TestSetOperationsReturnWritableSlicesForEmptyInput(t *testing.T) {
	unique := colkit.Unique([]int(nil))
	unique = append(unique, 1)
	intersection := colkit.Intersection([]int{}, []int{1})
	intersection = append(intersection, 1)
	difference := colkit.Difference([]int(nil), []int{})
	difference = append(difference, 1)

	if unique == nil || intersection == nil || difference == nil {
		t.Fatal("an empty-input set operation returned a nil slice")
	}
}
