package colkit_test

import (
	"reflect"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bahirul/colkit"
)

func TestMemoizeCachesResultsByKey(t *testing.T) {
	type key struct {
		Name string
		ID   int
	}

	calls := 0
	memoized := colkit.Memoize(func(input key) string {
		calls++
		return input.Name
	})

	if got := memoized(key{Name: "first", ID: 1}); got != "first" {
		t.Fatalf("first call = %q, want first", got)
	}
	if got := memoized(key{Name: "first", ID: 1}); got != "first" {
		t.Fatalf("cached call = %q, want first", got)
	}
	if got := memoized(key{Name: "second", ID: 2}); got != "second" {
		t.Fatalf("distinct key call = %q, want second", got)
	}
	if calls != 2 {
		t.Fatalf("function calls = %d, want 2", calls)
	}
}

func TestMemoizeCachesZeroAndNilResults(t *testing.T) {
	zeroCalls := 0
	zero := colkit.Memoize(func(string) int {
		zeroCalls++
		return 0
	})

	if zero("key") != 0 || zero("key") != 0 || zeroCalls != 1 {
		t.Fatalf("zero result was not cached; calls = %d", zeroCalls)
	}

	nilCalls := 0
	nilResult := colkit.Memoize(func(string) []int {
		nilCalls++
		return nil
	})

	if nilResult("key") != nil || nilResult("key") != nil || nilCalls != 1 {
		t.Fatalf("nil result was not cached; calls = %d", nilCalls)
	}
}

func TestMemoizeRejectsNilFunction(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Memoize(nil) did not panic")
		}
	}()

	_ = colkit.Memoize[string, int](nil)
}

func TestMemoizeSharesMutableResults(t *testing.T) {
	memoized := colkit.Memoize(func(string) []int {
		return []int{1}
	})

	first := memoized("key")
	first[0] = 2
	if got := memoized("key"); !reflect.DeepEqual(got, []int{2}) {
		t.Fatalf("cached slice = %v, want [2]", got)
	}
}

func TestMemoizeRetriesAfterPanic(t *testing.T) {
	panicValue := &struct{ message string }{message: "failed"}
	calls := 0
	memoized := colkit.Memoize(func(string) int {
		calls++
		if calls == 1 {
			panic(panicValue)
		}

		return 7
	})

	func() {
		defer func() {
			if got := recover(); got != panicValue {
				t.Fatalf("panic value = %#v, want %#v", got, panicValue)
			}
		}()
		memoized("key")
	}()

	if got := memoized("key"); got != 7 {
		t.Fatalf("retry = %d, want 7", got)
	}
	if got := memoized("key"); got != 7 {
		t.Fatalf("cached retry = %d, want 7", got)
	}
	if calls != 2 {
		t.Fatalf("function calls = %d, want 2", calls)
	}
}

func TestMemoizeSingleFlightSuccess(t *testing.T) {
	const callers = 20
	previousProcs := runtime.GOMAXPROCS(1)
	t.Cleanup(func() { runtime.GOMAXPROCS(previousProcs) })

	started := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32
	memoized := colkit.Memoize(func(input int) int {
		calls.Add(1)
		close(started)
		<-release
		return input * 2
	})

	results := make(chan int, callers)
	go func() { results <- memoized(4) }()
	awaitSignal(t, started, "initial computation")

	for caller := 0; caller < callers-1; caller++ {
		ready := make(chan struct{})
		go func() {
			close(ready)
			results <- memoized(4)
		}()
		awaitSignal(t, ready, "waiting caller")
		runtime.Gosched()
	}
	close(release)

	for caller := 0; caller < callers; caller++ {
		if got := awaitValue(t, results, "memoized result"); got != 8 {
			t.Fatalf("memoized result = %d, want 8", got)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("function calls = %d, want 1", got)
	}
}

func TestMemoizeSharesOverlappingPanic(t *testing.T) {
	const callers = 20
	previousProcs := runtime.GOMAXPROCS(1)
	t.Cleanup(func() { runtime.GOMAXPROCS(previousProcs) })

	panicValue := &struct{ message string }{message: "failed"}
	started := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int32
	memoized := colkit.Memoize(func(string) int {
		call := calls.Add(1)
		if call == 1 {
			close(started)
			<-release
			panic(panicValue)
		}

		return 9
	})

	panics := make(chan any, callers)
	invoke := func() {
		defer func() { panics <- recover() }()
		memoized("key")
	}
	go invoke()
	awaitSignal(t, started, "initial computation")

	for caller := 0; caller < callers-1; caller++ {
		ready := make(chan struct{})
		go func() {
			close(ready)
			invoke()
		}()
		awaitSignal(t, ready, "waiting caller")
		runtime.Gosched()
	}
	close(release)

	for caller := 0; caller < callers; caller++ {
		if got := awaitValue(t, panics, "panic result"); got != panicValue {
			t.Fatalf("panic value = %#v, want %#v", got, panicValue)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("overlapping function calls = %d, want 1", got)
	}
	if got := memoized("key"); got != 9 {
		t.Fatalf("retry result = %d, want 9", got)
	}
}

func TestMemoizeComputesDifferentKeysConcurrently(t *testing.T) {
	started := make(chan int, 2)
	release := make(chan struct{})
	memoized := colkit.Memoize(func(key int) int {
		started <- key
		<-release
		return key
	})

	results := make(chan int, 2)
	go func() { results <- memoized(1) }()
	go func() { results <- memoized(2) }()

	seen := map[int]bool{}
	seen[awaitValue(t, started, "first computation start")] = true
	seen[awaitValue(t, started, "second computation start")] = true
	if !seen[1] || !seen[2] {
		t.Fatalf("started keys = %v, want keys 1 and 2", seen)
	}
	close(release)
	awaitValue(t, results, "first result")
	awaitValue(t, results, "second result")
}

func awaitSignal(t *testing.T, signal <-chan struct{}, name string) {
	t.Helper()

	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", name)
	}
}

func awaitValue[T any](t *testing.T, values <-chan T, name string) T {
	t.Helper()

	select {
	case value := <-values:
		return value
	case <-time.After(5 * time.Second):
		t.Fatalf("timed out waiting for %s", name)
		var zero T
		return zero
	}
}
