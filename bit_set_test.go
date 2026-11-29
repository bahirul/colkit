package colkit_test

import (
	"fmt"
	"math/bits"
	"testing"

	"github.com/bahirul/colkit"
)

func TestBitSetConstructorsAndZeroValue(t *testing.T) {
	sets := []*colkit.BitSet{
		colkit.NewBitSet(),
		colkit.NewBitSetWithCapacity(0),
		colkit.NewBitSetWithCapacity(bits.UintSize + 1),
		{},
	}

	for _, set := range sets {
		if set.Count() != 0 || set.Has(0) {
			t.Fatalf("empty set has Count() = %d and Has(0) = %t", set.Count(), set.Has(0))
		}

		set.Set(0)
		if !set.Has(0) || set.Count() != 1 {
			t.Fatalf("after Set(0), Has(0) = %t and Count() = %d", set.Has(0), set.Count())
		}
	}
}

func TestNewBitSetWithCapacityRejectsNegativeCapacity(t *testing.T) {
	assertPanic(t, "negative capacity", func() {
		colkit.NewBitSetWithCapacity(-1)
	})
}

func TestBitSetIndexOperationsRejectNegativeIndex(t *testing.T) {
	set := colkit.NewBitSet()
	operations := map[string]func(){
		"Set":   func() { set.Set(-1) },
		"Clear": func() { set.Clear(-1) },
		"Has":   func() { set.Has(-1) },
	}

	for name, operation := range operations {
		t.Run(name, func(t *testing.T) {
			assertPanic(t, "negative index", operation)
		})
	}
}

func TestBitSetWordBoundariesAreIndependent(t *testing.T) {
	set := colkit.NewBitSet()
	indexes := []int{0, 1, bits.UintSize - 1, bits.UintSize, bits.UintSize + 1, bits.UintSize*3 + 7}

	for _, index := range indexes {
		set.Set(index)
	}
	if set.Count() != len(indexes) {
		t.Fatalf("Count() = %d, want %d", set.Count(), len(indexes))
	}

	for _, index := range indexes {
		if !set.Has(index) {
			t.Fatalf("Has(%d) = false, want true", index)
		}
		if index > 0 && set.Has(index-1) && !containsIndex(indexes, index-1) {
			t.Fatalf("adjacent Has(%d) = true, want false", index-1)
		}
	}

	set.Clear(bits.UintSize)
	if set.Has(bits.UintSize) {
		t.Fatalf("Has(%d) after Clear() = true, want false", bits.UintSize)
	}
	if !set.Has(bits.UintSize-1) || !set.Has(bits.UintSize+1) {
		t.Fatal("Clear() changed an adjacent bit")
	}
}

func TestBitSetSetAndClearAreIdempotent(t *testing.T) {
	set := colkit.NewBitSet()
	set.Set(42)
	set.Set(42)
	if set.Count() != 1 {
		t.Fatalf("Count() after duplicate Set() = %d, want 1", set.Count())
	}

	set.Clear(42)
	set.Clear(42)
	set.Clear(bits.UintSize * 100)
	if set.Count() != 0 || set.Has(42) {
		t.Fatalf("after Clear(), Count() = %d and Has(42) = %t", set.Count(), set.Has(42))
	}
}

func TestBitSetResetClearsAndReusesSet(t *testing.T) {
	set := colkit.NewBitSetWithCapacity(bits.UintSize * 4)
	for _, index := range []int{0, bits.UintSize, bits.UintSize*3 + 1} {
		set.Set(index)
	}

	set.Reset()
	if set.Count() != 0 {
		t.Fatalf("Count() after Reset() = %d, want 0", set.Count())
	}
	for _, index := range []int{0, bits.UintSize, bits.UintSize*3 + 1} {
		if set.Has(index) {
			t.Fatalf("Has(%d) after Reset() = true, want false", index)
		}
	}

	set.Set(7)
	if !set.Has(7) || set.Count() != 1 {
		t.Fatal("set is not usable after Reset()")
	}
}

func TestBitSetOperationsMatchReferenceModel(t *testing.T) {
	set := colkit.NewBitSet()
	model := make(map[int]bool)

	for step := 0; step < 2000; step++ {
		index := (step*97 + 11) % (bits.UintSize*20 + 3)
		switch step % 11 {
		case 0:
			set.Reset()
			clear(model)
		case 1, 2, 3, 4, 5, 6:
			set.Set(index)
			model[index] = true
		default:
			set.Clear(index)
			delete(model, index)
		}

		if set.Has(index) != model[index] {
			t.Fatalf("step %d Has(%d) = %t, want %t", step, index, set.Has(index), model[index])
		}
		if set.Count() != len(model) {
			t.Fatalf("step %d Count() = %d, want %d", step, set.Count(), len(model))
		}
	}
}

func TestBitSetOutOfRangeReadsAndClearsDoNotAllocate(t *testing.T) {
	set := colkit.NewBitSet()
	allocations := testing.AllocsPerRun(100, func() {
		set.Has(bits.UintSize * 100)
		set.Clear(bits.UintSize * 100)
	})
	if allocations != 0 {
		t.Fatalf("allocations per run = %f, want 0", allocations)
	}
}

func containsIndex(indexes []int, target int) bool {
	for _, index := range indexes {
		if index == target {
			return true
		}
	}

	return false
}

func ExampleBitSet() {
	var set colkit.BitSet
	set.Set(2)
	set.Set(65)

	fmt.Println(set.Has(2), set.Has(3), set.Count())
	set.Clear(2)
	fmt.Println(set.Count())
	// Output:
	// true false 2
	// 1
}
