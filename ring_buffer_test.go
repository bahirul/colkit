package colkit_test

import (
	"fmt"
	"testing"

	"github.com/bahirul/colkit"
)

func TestNewRingBufferValidatesCapacity(t *testing.T) {
	assertPanic(t, "negative capacity", func() {
		colkit.NewRingBuffer[int](-1)
	})
}

func TestRingBufferPushPeekAndPopFIFO(t *testing.T) {
	buffer := colkit.NewRingBuffer[int](3)
	for index, value := range []int{0, 2, 2} {
		buffer.Push(value)
		if buffer.Len() != index+1 {
			t.Fatalf("Len() after Push() = %d, want %d", buffer.Len(), index+1)
		}
	}

	for attempt := 0; attempt < 2; attempt++ {
		value, ok := buffer.Peek()
		if !ok || value != 0 {
			t.Fatalf("Peek() = (%d, %t), want (0, true)", value, ok)
		}
		if buffer.Len() != 3 {
			t.Fatalf("Len() after Peek() = %d, want 3", buffer.Len())
		}
	}

	for index, want := range []int{0, 2, 2} {
		got, ok := buffer.Pop()
		if !ok || got != want {
			t.Fatalf("Pop() = (%d, %t), want (%d, true)", got, ok, want)
		}
		if buffer.Len() != 2-index {
			t.Fatalf("Len() after Pop() = %d, want %d", buffer.Len(), 2-index)
		}
	}
}

func TestRingBufferOverwritesOldestAcrossWraparound(t *testing.T) {
	buffer := colkit.NewRingBuffer[int](3)
	for _, value := range []int{1, 2, 3, 4, 5} {
		buffer.Push(value)
	}

	first, _ := buffer.Pop()
	if first != 3 {
		t.Fatalf("first Pop() = %d, want 3", first)
	}
	buffer.Push(6)

	for _, want := range []int{4, 5, 6} {
		got, ok := buffer.Pop()
		if !ok || got != want {
			t.Fatalf("Pop() = (%d, %t), want (%d, true)", got, ok, want)
		}
	}
}

func TestRingBufferCapacityOneKeepsNewestValue(t *testing.T) {
	buffer := colkit.NewRingBuffer[string](1)
	buffer.Push("first")
	buffer.Push("second")

	if buffer.Len() != 1 || buffer.Cap() != 1 {
		t.Fatalf("(Len(), Cap()) = (%d, %d), want (1, 1)", buffer.Len(), buffer.Cap())
	}
	value, ok := buffer.Pop()
	if !ok || value != "second" {
		t.Fatalf("Pop() = (%q, %t), want (second, true)", value, ok)
	}
}

func TestRingBufferEmptyZeroCapacityAndZeroValue(t *testing.T) {
	buffers := []*colkit.RingBuffer[int]{
		colkit.NewRingBuffer[int](0),
		{},
	}
	for _, buffer := range buffers {
		buffer.Push(1)
		if buffer.Len() != 0 || buffer.Cap() != 0 {
			t.Fatalf("disabled (Len(), Cap()) = (%d, %d), want (0, 0)", buffer.Len(), buffer.Cap())
		}
		if value, ok := buffer.Peek(); ok || value != 0 {
			t.Fatalf("empty Peek() = (%d, %t), want (0, false)", value, ok)
		}
		if value, ok := buffer.Pop(); ok || value != 0 {
			t.Fatalf("empty Pop() = (%d, %t), want (0, false)", value, ok)
		}
	}
}

func TestRingBufferMixedOperationsMatchFIFOModel(t *testing.T) {
	const capacity = 7
	buffer := colkit.NewRingBuffer[int](capacity)
	var model []int

	for step := 0; step < 1000; step++ {
		if len(model) == 0 || step%4 != 0 {
			value := (step*17 + 3) % 31
			buffer.Push(value)
			if len(model) == capacity {
				model = model[1:]
			}
			model = append(model, value)
		} else {
			got, ok := buffer.Pop()
			if !ok || got != model[0] {
				t.Fatalf("step %d Pop() = (%d, %t), want (%d, true)", step, got, ok, model[0])
			}
			model = model[1:]
		}

		if buffer.Len() != len(model) {
			t.Fatalf("step %d Len() = %d, want %d", step, buffer.Len(), len(model))
		}
		if buffer.Cap() != capacity {
			t.Fatalf("step %d Cap() = %d, want %d", step, buffer.Cap(), capacity)
		}
		if len(model) > 0 {
			value, ok := buffer.Peek()
			if !ok || value != model[0] {
				t.Fatalf("step %d Peek() = (%d, %t), want (%d, true)", step, value, ok, model[0])
			}
		}
	}
}

func TestRingBufferOperationsDoNotAllocateAfterConstruction(t *testing.T) {
	buffer := colkit.NewRingBuffer[int](8)
	allocations := testing.AllocsPerRun(100, func() {
		for value := 0; value < 32; value++ {
			buffer.Push(value)
			buffer.Peek()
			buffer.Pop()
		}
	})
	if allocations != 0 {
		t.Fatalf("allocations per run = %f, want 0", allocations)
	}
}

func ExampleRingBuffer() {
	buffer := colkit.NewRingBuffer[int](3)
	for _, value := range []int{1, 2, 3, 4} {
		buffer.Push(value)
	}

	for buffer.Len() > 0 {
		value, _ := buffer.Pop()
		fmt.Println(value)
	}
	// Output:
	// 2
	// 3
	// 4
}
