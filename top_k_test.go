package colkit_test

import (
	"cmp"
	"fmt"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/bahirul/colkit"
)

func TestTopKRetainsValuesInRequestedOrder(t *testing.T) {
	for _, test := range []struct {
		name  string
		order colkit.PriorityOrder
		want  []int
	}{
		{"greatest", colkit.MaxPriority, []int{9, 7, 5}},
		{"least", colkit.MinPriority, []int{1, 2, 3}},
	} {
		t.Run(test.name, func(t *testing.T) {
			top := colkit.NewTopK(3, cmp.Compare[int], test.order)
			for _, value := range []int{5, 1, 7, 3, 9, 2} {
				top.Add(value)
			}
			if got := top.Values(); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("Values() = %v, want %v", got, test.want)
			}
			if top.Len() != 3 || top.Cap() != 3 {
				t.Fatalf("(Len(), Cap()) = (%d, %d), want (3, 3)", top.Len(), top.Cap())
			}
		})
	}
}

func TestTopKPreservesStableTiesIncludingBoundary(t *testing.T) {
	type sample struct {
		name  string
		score int
	}
	top := colkit.NewTopK(3, func(a, b sample) int { return (a.score - b.score) * 9 }, colkit.MaxPriority)
	for _, value := range []sample{{"first", 10}, {"low", 1}, {"second", 10}, {"third", 10}, {"late", 10}} {
		top.Add(value)
	}
	want := []sample{{"first", 10}, {"second", 10}, {"third", 10}}
	if got := top.Values(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Values() = %v, want %v", got, want)
	}
}

func TestTopKValuesIsIndependentSnapshot(t *testing.T) {
	top := colkit.NewTopK(2, cmp.Compare[int], colkit.MaxPriority)
	top.Add(1)
	top.Add(2)
	values := top.Values()
	values[0] = 99
	if got := top.Values(); !reflect.DeepEqual(got, []int{2, 1}) {
		t.Fatalf("Values() = %v, want [2 1]", got)
	}
}

func TestTopKZeroCapacityAndZeroValue(t *testing.T) {
	selectors := []*colkit.TopK[int]{colkit.NewTopK(0, cmp.Compare[int], colkit.MaxPriority), {}}
	for _, top := range selectors {
		top.Add(10)
		values := top.Values()
		if values == nil || len(values) != 0 {
			t.Fatalf("Values() = %#v, want non-nil empty", values)
		}
		if top.Len() != 0 || top.Cap() != 0 {
			t.Fatalf("(Len(), Cap()) = (%d, %d), want (0, 0)", top.Len(), top.Cap())
		}
	}
}

func TestTopKDuplicatesAndCapacityAboveInput(t *testing.T) {
	top := colkit.NewTopK(5, cmp.Compare[int], colkit.MinPriority)
	for _, value := range []int{2, 1, 2} {
		top.Add(value)
	}
	if got := top.Values(); !reflect.DeepEqual(got, []int{1, 2, 2}) {
		t.Fatalf("Values() = %v, want [1 2 2]", got)
	}
}

func TestNewTopKValidatesConfiguration(t *testing.T) {
	assertPanic(t, "negative capacity", func() { colkit.NewTopK(-1, cmp.Compare[int], colkit.MaxPriority) })
	assertPanic(t, "nil comparator", func() { colkit.NewTopK[int](1, nil, colkit.MaxPriority) })
	assertPanic(t, "invalid order", func() { colkit.NewTopK(1, cmp.Compare[int], colkit.PriorityOrder(99)) })
}

func TestTopKPropagatesComparatorPanic(t *testing.T) {
	top := colkit.NewTopK(2, func(a, b int) int { panic("comparison failed") }, colkit.MaxPriority)
	top.Add(1)
	assertPanic(t, "comparator", func() { top.Add(2) })
}

func TestTopKAddComparisonGrowthIsLogarithmic(t *testing.T) {
	comparisons := 0
	top := colkit.NewTopK(32, func(a, b int) int { comparisons++; return cmp.Compare(a, b) }, colkit.MaxPriority)
	for value := 0; value < 10_000; value++ {
		top.Add(value)
	}
	if comparisons > 120_000 {
		t.Fatalf("Add comparisons = %d, want at most 120000", comparisons)
	}
}

func TestTopKMatchesStableSortedModel(t *testing.T) {
	type sample struct {
		sequence int
		score    int
	}
	for _, order := range []colkit.PriorityOrder{colkit.MinPriority, colkit.MaxPriority} {
		for capacity := 0; capacity <= 20; capacity++ {
			top := colkit.NewTopK(capacity, func(a, b sample) int {
				return cmp.Compare(a.score, b.score)
			}, order)
			var all []sample
			for sequence := 0; sequence < 500; sequence++ {
				value := sample{sequence: sequence, score: (sequence*37 + 11) % 29}
				top.Add(value)
				all = append(all, value)
			}

			sort.SliceStable(all, func(i, j int) bool {
				if order == colkit.MinPriority {
					return all[i].score < all[j].score
				}

				return all[i].score > all[j].score
			})
			want := all[:min(capacity, len(all))]
			if got := top.Values(); !reflect.DeepEqual(got, want) {
				t.Fatalf("order %d, capacity %d: Values() = %v, want %v", order, capacity, got, want)
			}
		}
	}
}

func ExampleTopK_latency() {
	durations := []time.Duration{12 * time.Millisecond, 80 * time.Millisecond, 25 * time.Millisecond, 140 * time.Millisecond}
	slowest := colkit.NewTopK(2, cmp.Compare[time.Duration], colkit.MaxPriority)
	for _, duration := range durations {
		slowest.Add(duration)
	}

	fmt.Println(slowest.Values())
	// Output: [140ms 80ms]
}

func ExampleTopK_profileSamples() {
	type sample struct {
		function string
		cpuTime  time.Duration
	}
	samples := []sample{{"parse", 8 * time.Millisecond}, {"render", 21 * time.Millisecond}, {"store", 13 * time.Millisecond}}
	hottest := colkit.NewTopK(2, func(a, b sample) int {
		return cmp.Compare(a.cpuTime, b.cpuTime)
	}, colkit.MaxPriority)
	for _, value := range samples {
		hottest.Add(value)
	}

	for _, value := range hottest.Values() {
		fmt.Println(value.function, value.cpuTime)
	}
	// Output:
	// render 21ms
	// store 13ms
}
