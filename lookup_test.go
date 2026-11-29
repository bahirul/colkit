package colkit_test

import (
	"reflect"
	"testing"

	"github.com/bahirul/colkit"
)

type product struct {
	ID       int
	Category string
	Name     string
}

func TestIndexBy(t *testing.T) {
	items := []product{
		{ID: 1, Name: "first"},
		{ID: 2, Name: "second"},
		{ID: 1, Name: "replacement"},
	}
	original := append([]product(nil), items...)

	var selectedIDs []int
	indexed := colkit.IndexBy(items, func(item product) int {
		selectedIDs = append(selectedIDs, item.ID)
		return item.ID
	})

	want := map[int]product{
		1: {ID: 1, Name: "replacement"},
		2: {ID: 2, Name: "second"},
	}
	if !reflect.DeepEqual(indexed, want) {
		t.Fatalf("IndexBy() = %#v, want %#v", indexed, want)
	}
	if !reflect.DeepEqual(selectedIDs, []int{1, 2, 1}) {
		t.Fatalf("selector order = %v, want [1 2 1]", selectedIDs)
	}
	if !reflect.DeepEqual(items, original) {
		t.Fatalf("IndexBy() modified input: got %#v, want %#v", items, original)
	}
}

func TestGroupBy(t *testing.T) {
	items := []product{
		{ID: 1, Category: "book", Name: "one"},
		{ID: 2, Category: "game", Name: "two"},
		{ID: 1, Category: "book", Name: "one"},
	}
	original := append([]product(nil), items...)

	var selectedCategories []string
	groups := colkit.GroupBy(items, func(item product) string {
		selectedCategories = append(selectedCategories, item.Category)
		return item.Category
	})

	wantBooks := []product{items[0], items[2]}
	if !reflect.DeepEqual(groups["book"], wantBooks) {
		t.Fatalf("book group = %#v, want %#v", groups["book"], wantBooks)
	}
	if !reflect.DeepEqual(groups["game"], []product{items[1]}) {
		t.Fatalf("game group = %#v, want %#v", groups["game"], []product{items[1]})
	}
	if groups["missing"] != nil {
		t.Fatalf("missing group = %#v, want nil", groups["missing"])
	}
	if !reflect.DeepEqual(selectedCategories, []string{"book", "game", "book"}) {
		t.Fatalf("selector order = %v, want [book game book]", selectedCategories)
	}
	if !reflect.DeepEqual(items, original) {
		t.Fatalf("GroupBy() modified input: got %#v, want %#v", items, original)
	}
}

func TestMapBy(t *testing.T) {
	items := []product{
		{ID: 1, Name: "first"},
		{ID: 2, Name: "second"},
		{ID: 1, Name: "replacement"},
	}
	original := append([]product(nil), items...)

	var calls []string
	mapped := colkit.MapBy(
		items,
		func(item product) int {
			calls = append(calls, "key:"+item.Name)
			return item.ID
		},
		func(item product) string {
			calls = append(calls, "value:"+item.Name)
			return item.Name
		},
	)

	want := map[int]string{1: "replacement", 2: "second"}
	if !reflect.DeepEqual(mapped, want) {
		t.Fatalf("MapBy() = %#v, want %#v", mapped, want)
	}
	wantCalls := []string{
		"key:first", "value:first",
		"key:second", "value:second",
		"key:replacement", "value:replacement",
	}
	if !reflect.DeepEqual(calls, wantCalls) {
		t.Fatalf("selector calls = %v, want %v", calls, wantCalls)
	}
	if !reflect.DeepEqual(items, original) {
		t.Fatalf("MapBy() modified input: got %#v, want %#v", items, original)
	}
}

func TestMapBySupportsZeroValues(t *testing.T) {
	mapped := colkit.MapBy(
		[]int{1},
		func(int) int { return 0 },
		func(int) string { return "" },
	)

	value, exists := mapped[0]
	if !exists || value != "" {
		t.Fatalf("MapBy() zero entry = %q, %t, want empty string, true", value, exists)
	}
}

func TestMapByCallbackPanicPropagates(t *testing.T) {
	panicValue := &struct{ message string }{message: "value panic"}

	defer func() {
		if recovered := recover(); recovered != panicValue {
			t.Fatalf("recovered panic = %#v, want %#v", recovered, panicValue)
		}
	}()

	colkit.MapBy(
		[]int{1},
		func(item int) int { return item },
		func(int) int { panic(panicValue) },
	)
}

func TestCreateLookup(t *testing.T) {
	items := []string{"go", "rust", "go"}
	original := append([]string(nil), items...)

	lookup := colkit.CreateLookup(items)

	if len(lookup) != 2 {
		t.Fatalf("lookup length = %d, want 2", len(lookup))
	}
	if _, ok := lookup["go"]; !ok {
		t.Fatal("lookup does not contain go")
	}
	if _, ok := lookup["python"]; ok {
		t.Fatal("lookup unexpectedly contains python")
	}
	if !reflect.DeepEqual(items, original) {
		t.Fatalf("CreateLookup() modified input: got %v, want %v", items, original)
	}
}

func TestFrequencyMap(t *testing.T) {
	items := []int{2, 1, 2, 2}
	original := append([]int(nil), items...)

	frequencies := colkit.FrequencyMap(items)

	want := map[int]int{1: 1, 2: 3}
	if !reflect.DeepEqual(frequencies, want) {
		t.Fatalf("FrequencyMap() = %v, want %v", frequencies, want)
	}
	if frequencies[3] != 0 {
		t.Fatalf("missing value count = %d, want 0", frequencies[3])
	}
	if !reflect.DeepEqual(items, original) {
		t.Fatalf("FrequencyMap() modified input: got %v, want %v", items, original)
	}
}

func TestLookupBuildersReturnWritableMapsForEmptyInput(t *testing.T) {
	selectorCalls := 0
	selector := func(item int) int {
		selectorCalls++
		return item
	}

	indexed := colkit.IndexBy([]int(nil), selector)
	indexed[1] = 1
	groups := colkit.GroupBy([]int{}, selector)
	groups[1] = []int{1}
	mapped := colkit.MapBy([]int(nil), selector, selector)
	mapped[1] = 1
	lookup := colkit.CreateLookup([]int(nil))
	lookup[1] = struct{}{}
	frequencies := colkit.FrequencyMap([]int{})
	frequencies[1] = 1

	if selectorCalls != 0 {
		t.Fatalf("empty input selector calls = %d, want 0", selectorCalls)
	}
	if indexed == nil || groups == nil || mapped == nil || lookup == nil || frequencies == nil {
		t.Fatal("an empty-input builder returned a nil map")
	}
}
