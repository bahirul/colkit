package colkit_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/bahirul/colkit"
)

func integerCompare(a, b int) int {
	return (a - b) * 7
}

func TestPriorityQueueOrdersMinAndMax(t *testing.T) {
	for _, test := range []struct {
		name  string
		order colkit.PriorityOrder
		want  []int
	}{
		{name: "min", order: colkit.MinPriority, want: []int{1, 2, 3, 3, 5}},
		{name: "max", order: colkit.MaxPriority, want: []int{5, 3, 3, 2, 1}},
	} {
		t.Run(test.name, func(t *testing.T) {
			queue := colkit.NewPriorityQueue(integerCompare, test.order)
			for _, value := range []int{3, 1, 5, 3, 2} {
				queue.Push(value)
			}

			var got []int
			for queue.Len() > 0 {
				value, ok := queue.Pop()
				if !ok {
					t.Fatal("Pop() unexpectedly reported an empty queue")
				}
				got = append(got, value)
			}

			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("drained values = %v, want %v", got, test.want)
			}
		})
	}
}

func TestPriorityQueuePreservesStablePriorityTies(t *testing.T) {
	type job struct {
		name     string
		priority int
	}
	queue := colkit.NewPriorityQueue(func(a, b job) int {
		return a.priority - b.priority
	}, colkit.MinPriority)
	jobs := []job{{"first", 2}, {"urgent", 1}, {"second", 2}, {"later", 3}, {"third", 2}}
	for _, job := range jobs {
		queue.Push(job)
	}

	var names []string
	for queue.Len() > 0 {
		job, _ := queue.Pop()
		names = append(names, job.name)
	}
	want := []string{"urgent", "first", "second", "third", "later"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("stable order = %v, want %v", names, want)
	}
}

func TestPriorityQueuePeekDoesNotMutate(t *testing.T) {
	queue := colkit.NewPriorityQueue(integerCompare, colkit.MinPriority)
	queue.Push(2)
	queue.Push(1)

	for attempt := 0; attempt < 2; attempt++ {
		value, ok := queue.Peek()
		if !ok || value != 1 {
			t.Fatalf("Peek() = (%d, %t), want (1, true)", value, ok)
		}
		if queue.Len() != 2 {
			t.Fatalf("Len() after Peek() = %d, want 2", queue.Len())
		}
	}
}

func TestPriorityQueueEmptyAndZeroValueBehavior(t *testing.T) {
	queues := []*colkit.PriorityQueue[int]{
		colkit.NewPriorityQueue(integerCompare, colkit.MinPriority),
		{},
	}
	for _, queue := range queues {
		if value, ok := queue.Peek(); ok || value != 0 {
			t.Fatalf("empty Peek() = (%d, %t), want (0, false)", value, ok)
		}
		if value, ok := queue.Pop(); ok || value != 0 {
			t.Fatalf("empty Pop() = (%d, %t), want (0, false)", value, ok)
		}
		if queue.Len() != 0 {
			t.Fatalf("empty Len() = %d, want 0", queue.Len())
		}
	}

	assertPanic(t, "zero-value Push", func() {
		var queue colkit.PriorityQueue[int]
		queue.Push(1)
	})
}

func TestPriorityQueueSupportsZeroValuesAndExactLengths(t *testing.T) {
	queue := colkit.NewPriorityQueue(integerCompare, colkit.MinPriority)
	for index, value := range []int{2, 0, 1} {
		queue.Push(value)
		if queue.Len() != index+1 {
			t.Fatalf("Len() after push = %d, want %d", queue.Len(), index+1)
		}
	}

	for index, want := range []int{0, 1, 2} {
		got, ok := queue.Pop()
		if !ok || got != want {
			t.Fatalf("Pop() = (%d, %t), want (%d, true)", got, ok, want)
		}
		if queue.Len() != 2-index {
			t.Fatalf("Len() after pop = %d, want %d", queue.Len(), 2-index)
		}
	}
}

func TestNewPriorityQueueValidatesConfiguration(t *testing.T) {
	assertPanic(t, "nil comparator", func() {
		colkit.NewPriorityQueue[int](nil, colkit.MinPriority)
	})
	assertPanic(t, "invalid order", func() {
		colkit.NewPriorityQueue(integerCompare, colkit.PriorityOrder(99))
	})
}

func TestPriorityQueuePropagatesComparatorPanic(t *testing.T) {
	queue := colkit.NewPriorityQueue(func(a, b int) int {
		panic("comparator failure")
	}, colkit.MinPriority)
	queue.Push(1)
	assertPanic(t, "comparator", func() {
		queue.Push(2)
	})
}

func TestPriorityQueueMixedOperationsMatchStableModel(t *testing.T) {
	type item struct {
		id       int
		priority int
	}
	queue := colkit.NewPriorityQueue(func(a, b item) int {
		return a.priority - b.priority
	}, colkit.MinPriority)
	var model []item

	for step := 0; step < 500; step++ {
		if len(model) == 0 || step%3 != 0 {
			value := item{id: step, priority: (step*17 + 5) % 11}
			queue.Push(value)
			model = append(model, value)
		} else {
			wantIndex := 0
			for index := 1; index < len(model); index++ {
				if model[index].priority < model[wantIndex].priority {
					wantIndex = index
				}
			}
			want := model[wantIndex]
			model = append(model[:wantIndex], model[wantIndex+1:]...)

			got, ok := queue.Pop()
			if !ok || got != want {
				t.Fatalf("step %d Pop() = (%v, %t), want (%v, true)", step, got, ok, want)
			}
		}

		if queue.Len() != len(model) {
			t.Fatalf("step %d Len() = %d, want %d", step, queue.Len(), len(model))
		}
	}
}

func TestPriorityQueueMutationComparisonGrowthIsLogarithmic(t *testing.T) {
	comparisons := 0
	queue := colkit.NewPriorityQueue(func(a, b int) int {
		comparisons++
		return a - b
	}, colkit.MinPriority)

	const size = 1024
	for value := size; value > 0; value-- {
		queue.Push(value)
	}
	pushComparisons := comparisons
	if pushComparisons > size*11 {
		t.Fatalf("Push comparisons = %d, want at most %d", pushComparisons, size*11)
	}

	comparisons = 0
	for queue.Len() > 0 {
		queue.Pop()
	}
	if comparisons > size*22 {
		t.Fatalf("Pop comparisons = %d, want at most %d", comparisons, size*22)
	}
}

func assertPanic(t *testing.T, name string, operation func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatalf("%s did not panic", name)
		}
	}()
	operation()
}

func ExamplePriorityQueue_min() {
	queue := colkit.NewPriorityQueue(integerCompare, colkit.MinPriority)
	queue.Push(4)
	queue.Push(1)
	queue.Push(3)

	for queue.Len() > 0 {
		value, _ := queue.Pop()
		fmt.Println(value)
	}
	// Output:
	// 1
	// 3
	// 4
}

func ExamplePriorityQueue_stable() {
	type job struct {
		name     string
		priority int
	}
	queue := colkit.NewPriorityQueue(func(a, b job) int {
		return a.priority - b.priority
	}, colkit.MaxPriority)
	queue.Push(job{name: "first", priority: 10})
	queue.Push(job{name: "second", priority: 10})

	first, _ := queue.Pop()
	second, _ := queue.Pop()
	fmt.Println(first.name, second.name)
	// Output: first second
}
