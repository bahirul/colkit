package colkit_test

import (
	"math"
	"sync"
	"testing"

	"github.com/bahirul/colkit"
)

func TestNewLRUCacheRejectsNegativeCapacity(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewLRUCache() did not panic for negative capacity")
		}
	}()

	colkit.NewLRUCache[string, int](-1)
}

func TestLRUCacheZeroCapacityAndZeroValue(t *testing.T) {
	caches := map[string]*colkit.LRUCache[string, int]{
		"constructed": colkit.NewLRUCache[string, int](0),
		"zero value":  {},
	}

	for name, cache := range caches {
		t.Run(name, func(t *testing.T) {
			cache.Put("answer", 42)

			if got := cache.Len(); got != 0 {
				t.Fatalf("Len() = %d, want 0", got)
			}
			if value, found := cache.Get("answer"); found || value != 0 {
				t.Fatalf("Get() = (%d, %t), want (0, false)", value, found)
			}
		})
	}
}

func TestLRUCachePutGetAndStoredZeroValue(t *testing.T) {
	cache := colkit.NewLRUCache[string, int](2)
	cache.Put("zero", 0)
	cache.Put("answer", 42)

	if value, found := cache.Get("zero"); !found || value != 0 {
		t.Fatalf("Get(zero) = (%d, %t), want (0, true)", value, found)
	}
	if value, found := cache.Get("missing"); found || value != 0 {
		t.Fatalf("Get(missing) = (%d, %t), want (0, false)", value, found)
	}
	if got := cache.Len(); got != 2 {
		t.Fatalf("Len() = %d, want 2", got)
	}
}

func TestLRUCacheUpdateChangesValueAndRecency(t *testing.T) {
	cache := colkit.NewLRUCache[string, int](2)
	cache.Put("first", 1)
	cache.Put("second", 2)
	cache.Put("first", 10)
	cache.Put("third", 3)

	if value, found := cache.Get("first"); !found || value != 10 {
		t.Fatalf("Get(first) = (%d, %t), want (10, true)", value, found)
	}
	if _, found := cache.Get("second"); found {
		t.Fatal("Get(second) found an entry that should have been evicted")
	}
	if got := cache.Len(); got != 2 {
		t.Fatalf("Len() = %d, want 2", got)
	}
}

func TestLRUCacheGetChangesRecencyAndMissDoesNot(t *testing.T) {
	cache := colkit.NewLRUCache[string, int](3)
	cache.Put("first", 1)
	cache.Put("second", 2)
	cache.Put("third", 3)
	cache.Get("first")
	cache.Get("missing")
	cache.Put("fourth", 4)

	if _, found := cache.Get("second"); found {
		t.Fatal("Get(second) found the least recently used entry")
	}
	for _, key := range []string{"first", "third", "fourth"} {
		if _, found := cache.Get(key); !found {
			t.Fatalf("Get(%q) missed a retained entry", key)
		}
	}
}

func TestLRUCacheDeterministicMultiStepEviction(t *testing.T) {
	cache := colkit.NewLRUCache[int, string](2)
	cache.Put(1, "one")
	cache.Put(2, "two")
	cache.Put(3, "three")

	if _, found := cache.Get(1); found {
		t.Fatal("key 1 was not evicted first")
	}

	cache.Get(2)
	cache.Put(4, "four")
	if _, found := cache.Get(3); found {
		t.Fatal("key 3 was not evicted after key 2 became most recent")
	}
}

func TestLRUCacheSupportsArbitraryValuesAndPointerKeys(t *testing.T) {
	type value struct {
		items []int
	}

	key := new(int)
	stored := value{items: []int{1, 2}}
	cache := colkit.NewLRUCache[*int, value](1)
	cache.Put(key, stored)
	stored.items[0] = 9

	got, found := cache.Get(key)
	if !found || got.items[0] != 9 {
		t.Fatalf("Get() = (%v, %t), want shallow-copied value with shared slice", got, found)
	}
}

func TestLRUCacheNaNKeyDoesNotConsumeCapacity(t *testing.T) {
	cache := colkit.NewLRUCache[float64, int](1)
	key := math.NaN()
	cache.Put(key, 1)
	cache.Put(key, 2)
	cache.Put(2, 3)
	if got := cache.Len(); got != 1 {
		t.Fatalf("Len() = %d, want 1", got)
	}

	if value, found := cache.Get(key); found || value != 0 {
		t.Fatalf("Get(NaN) = (%d, %t), want (0, false)", value, found)
	}

	if value, found := cache.Get(2); !found || value != 3 {
		t.Fatalf("Get(2) = (%d, %t), want (3, true)", value, found)
	}
}

func TestLRUCacheNaNCompositeKeyDoesNotAffectEviction(t *testing.T) {
	type key struct{ number float64 }
	cache := colkit.NewLRUCache[any, int](2)
	cache.Put("first", 1)
	cache.Put("second", 2)
	cache.Put(key{math.NaN()}, 4)
	cache.Put(key{math.NaN()}, 5)
	cache.Put("third", 3)
	if got := cache.Len(); got != 2 {
		t.Fatalf("Len() = %d, want 2", got)
	}

	if _, found := cache.Get("first"); found {
		t.Fatal("Get(first) found the least recently used entry")
	}

	if value, found := cache.Get("second"); !found || value != 2 {
		t.Fatalf("Get(second) = (%d, %t), want (2, true)", value, found)
	}
}

func TestLRUCacheUncomparableInterfaceKeyPanics(t *testing.T) {
	cache := colkit.NewLRUCache[any, int](1)
	cache.Put("retained", 1)
	assertPanic(t, "Put with a slice key", func() {
		cache.Put([]int{1}, 2)
	})
	if value, found := cache.Get("retained"); !found || value != 1 {
		t.Fatalf("Get(retained) = (%d, %t), want (1, true)", value, found)
	}
}

func TestLRUCacheConcurrentAccess(t *testing.T) {
	cache := colkit.NewLRUCache[int, int](32)
	// workers tracks concurrent callers until each fixed operation loop exits
	var workers sync.WaitGroup

	for worker := 0; worker < 8; worker++ {
		workers.Add(1)
		// run overlapping operations to exercise all synchronized methods
		go func(worker int) {
			defer workers.Done()

			for i := 0; i < 1000; i++ {
				key := (worker*1000 + i) % 64
				cache.Put(key, i)
				cache.Get(key)
				cache.Len()
			}
		}(worker)
	}

	workers.Wait()
	if got := cache.Len(); got > 32 {
		t.Fatalf("Len() = %d, want at most 32", got)
	}
}
