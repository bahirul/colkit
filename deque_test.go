package colkit_test

import (
	"fmt"
	"testing"

	"github.com/bahirul/colkit"
)

func TestDequeEmptyConstructorAndZeroValue(t *testing.T) {
	deques := []*colkit.Deque[int]{
		colkit.NewDeque[int](),
		{},
	}

	for _, deque := range deques {
		if deque.Len() != 0 {
			t.Fatalf("Len() = %d, want 0", deque.Len())
		}

		assertDequeEmpty(t, deque)
	}
}

func TestDequePushPeekAndPopAtBothEnds(t *testing.T) {
	deque := colkit.NewDeque[int]()
	deque.PushBack(2)
	deque.PushFront(1)
	deque.PushBack(3)
	deque.PushFront(0)

	if deque.Len() != 4 {
		t.Fatalf("Len() = %d, want 4", deque.Len())
	}

	for attempt := 0; attempt < 2; attempt++ {
		front, frontOK := deque.PeekFront()
		back, backOK := deque.PeekBack()
		if !frontOK || front != 0 || !backOK || back != 3 {
			t.Fatalf("(PeekFront(), PeekBack()) = ((%d, %t), (%d, %t)), want ((0, true), (3, true))", front, frontOK, back, backOK)
		}
		if deque.Len() != 4 {
			t.Fatalf("Len() after peeks = %d, want 4", deque.Len())
		}
	}

	assertPopFront(t, deque, 0)
	assertPopBack(t, deque, 3)
	assertPopBack(t, deque, 2)
	assertPopFront(t, deque, 1)
	assertDequeEmpty(t, deque)
}

func TestDequeSingleDuplicateAndZeroValues(t *testing.T) {
	deque := colkit.NewDeque[int]()
	deque.PushBack(0)

	front, frontOK := deque.PeekFront()
	back, backOK := deque.PeekBack()
	if !frontOK || front != 0 || !backOK || back != 0 {
		t.Fatalf("single zero value was not visible at both ends")
	}

	assertPopBack(t, deque, 0)
	deque.PushFront(2)
	deque.PushFront(2)
	assertPopFront(t, deque, 2)
	assertPopFront(t, deque, 2)
	assertDequeEmpty(t, deque)
}

func TestDequeGrowthPreservesWrappedOrder(t *testing.T) {
	deque := colkit.NewDeque[int]()
	for value := 0; value < 32; value++ {
		deque.PushBack(value)
	}
	for value := 0; value < 19; value++ {
		assertPopFront(t, deque, value)
	}
	for value := 32; value < 96; value++ {
		deque.PushBack(value)
	}
	for value := -1; value >= -64; value-- {
		deque.PushFront(value)
	}

	for value := -64; value <= -1; value++ {
		assertPopFront(t, deque, value)
	}
	for value := 19; value < 96; value++ {
		assertPopFront(t, deque, value)
	}
	assertDequeEmpty(t, deque)
}

func TestDequeMixedOperationsMatchModel(t *testing.T) {
	deque := colkit.NewDeque[int]()
	var model []int

	for step := 0; step < 5000; step++ {
		switch {
		case len(model) == 0 || step%4 == 0:
			value := step*17 + 3
			deque.PushFront(value)
			model = append([]int{value}, model...)
		case step%4 == 1:
			value := step*19 + 5
			deque.PushBack(value)
			model = append(model, value)
		case step%4 == 2:
			got, ok := deque.PopFront()
			if !ok || got != model[0] {
				t.Fatalf("step %d PopFront() = (%d, %t), want (%d, true)", step, got, ok, model[0])
			}
			model = model[1:]
		default:
			last := len(model) - 1
			got, ok := deque.PopBack()
			if !ok || got != model[last] {
				t.Fatalf("step %d PopBack() = (%d, %t), want (%d, true)", step, got, ok, model[last])
			}
			model = model[:last]
		}

		if deque.Len() != len(model) {
			t.Fatalf("step %d Len() = %d, want %d", step, deque.Len(), len(model))
		}
		if len(model) > 0 {
			front, _ := deque.PeekFront()
			back, _ := deque.PeekBack()
			if front != model[0] || back != model[len(model)-1] {
				t.Fatalf("step %d ends = (%d, %d), want (%d, %d)", step, front, back, model[0], model[len(model)-1])
			}
		}
	}
}

func TestDequeReusesStorageAfterDrain(t *testing.T) {
	deque := colkit.NewDeque[int]()
	for value := 0; value < 64; value++ {
		deque.PushBack(value)
	}
	for deque.Len() > 0 {
		deque.PopFront()
	}

	allocations := testing.AllocsPerRun(100, func() {
		for value := 0; value < 64; value++ {
			deque.PushFront(value)
		}
		for deque.Len() > 0 {
			deque.PopBack()
		}
	})
	if allocations != 0 {
		t.Fatalf("allocations per run = %f, want 0", allocations)
	}
}

func assertPopFront(t *testing.T, deque *colkit.Deque[int], want int) {
	t.Helper()

	got, ok := deque.PopFront()
	if !ok || got != want {
		t.Fatalf("PopFront() = (%d, %t), want (%d, true)", got, ok, want)
	}
}

func assertPopBack(t *testing.T, deque *colkit.Deque[int], want int) {
	t.Helper()

	got, ok := deque.PopBack()
	if !ok || got != want {
		t.Fatalf("PopBack() = (%d, %t), want (%d, true)", got, ok, want)
	}
}

func assertDequeEmpty(t *testing.T, deque *colkit.Deque[int]) {
	t.Helper()

	operations := []struct {
		name string
		call func() (int, bool)
	}{
		{name: "PeekFront", call: deque.PeekFront},
		{name: "PeekBack", call: deque.PeekBack},
		{name: "PopFront", call: deque.PopFront},
		{name: "PopBack", call: deque.PopBack},
	}
	for _, operation := range operations {
		value, ok := operation.call()
		if ok || value != 0 {
			t.Fatalf("%s() = (%d, %t), want (0, false)", operation.name, value, ok)
		}
	}
	if deque.Len() != 0 {
		t.Fatalf("Len() after empty operations = %d, want 0", deque.Len())
	}
}

func ExampleDeque() {
	deque := colkit.NewDeque[string]()
	deque.PushBack("middle")
	deque.PushFront("first")
	deque.PushBack("last")

	for deque.Len() > 0 {
		value, _ := deque.PopFront()
		fmt.Println(value)
	}
	// Output:
	// first
	// middle
	// last
}
