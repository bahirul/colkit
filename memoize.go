package colkit

import "sync"

type memoizedCall[V any] struct {
	done       chan struct{}
	value      V
	panicValue any
	panicked   bool
}

// Memoize caches successful results by key and is safe for concurrent use
func Memoize[K comparable, V any](fn func(K) V) func(K) V {
	return memoize(fn, nil)
}

func memoize[K comparable, V any](fn func(K) V, waiting func()) func(K) V {
	if fn == nil {
		panic("colkit: nil function passed to Memoize")
	}

	var mu sync.Mutex
	calls := make(map[K]*memoizedCall[V])

	return func(key K) V {
		mu.Lock()
		call, found := calls[key]
		if found {
			mu.Unlock()
			if waiting != nil {
				waiting()
			}
			<-call.done
			if call.panicked {
				panic(call.panicValue)
			}

			return call.value
		}

		call = &memoizedCall[V]{done: make(chan struct{})}
		calls[key] = call
		mu.Unlock()

		func() {
			defer func() {
				if panicValue := recover(); panicValue != nil {
					mu.Lock()
					call.panicValue = panicValue
					call.panicked = true
					delete(calls, key)
					close(call.done)
					mu.Unlock()
				}
			}()

			call.value = fn(key)
		}()

		if call.panicked {
			panic(call.panicValue)
		}

		mu.Lock()
		close(call.done)
		mu.Unlock()

		return call.value
	}
}
