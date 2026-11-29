package colkit

import (
	"sync/atomic"
	"testing"
)

func TestMemoizeWaitersShareInFlightSuccess(t *testing.T) {
	const waiters = 19

	started := make(chan struct{})
	release := make(chan struct{})
	joined := make(chan struct{}, waiters)
	var calls atomic.Int32
	memoized := memoize(func(input int) int {
		calls.Add(1)
		close(started)
		<-release
		return input * 2
	}, func() {
		joined <- struct{}{}
	})

	results := make(chan int, waiters+1)
	go func() { results <- memoized(4) }()
	<-started
	for waiter := 0; waiter < waiters; waiter++ {
		go func() { results <- memoized(4) }()
	}
	for waiter := 0; waiter < waiters; waiter++ {
		<-joined
	}
	close(release)

	for result := 0; result < waiters+1; result++ {
		if got := <-results; got != 8 {
			t.Fatalf("memoized result = %d, want 8", got)
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("function calls = %d, want 1", got)
	}
}

func TestMemoizeWaitersShareInFlightPanic(t *testing.T) {
	const waiters = 19

	panicValue := &struct{ message string }{message: "failed"}
	started := make(chan struct{})
	release := make(chan struct{})
	joined := make(chan struct{}, waiters)
	var calls atomic.Int32
	memoized := memoize(func(string) int {
		call := calls.Add(1)
		if call == 1 {
			close(started)
			<-release
			panic(panicValue)
		}

		return 9
	}, func() {
		joined <- struct{}{}
	})

	panics := make(chan any, waiters+1)
	invoke := func() {
		defer func() { panics <- recover() }()
		memoized("key")
	}
	go invoke()
	<-started
	for waiter := 0; waiter < waiters; waiter++ {
		go invoke()
	}
	for waiter := 0; waiter < waiters; waiter++ {
		<-joined
	}
	close(release)

	for result := 0; result < waiters+1; result++ {
		if got := <-panics; got != panicValue {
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
