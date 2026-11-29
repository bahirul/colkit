package colkit

// RingBuffer is a fixed-capacity FIFO buffer that overwrites its oldest value when full
//
// The zero value is a valid buffer with zero capacity. A RingBuffer must not be
// copied after first use and is not safe for concurrent use
type RingBuffer[T any] struct {
	values []T
	head   int
	length int
}

// NewRingBuffer returns an empty ring buffer with the given capacity
//
// NewRingBuffer panics if capacity is negative
func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	if capacity < 0 {
		panic("colkit: negative ring buffer capacity")
	}

	return &RingBuffer[T]{values: make([]T, capacity)}
}

// Push adds value as the newest value, overwriting the oldest value when full
func (b *RingBuffer[T]) Push(value T) {
	capacity := len(b.values)
	if capacity == 0 {
		return
	}

	if b.length < capacity {
		index := (b.head + b.length) % capacity
		b.values[index] = value
		b.length++

		return
	}

	b.values[b.head] = value
	b.head = (b.head + 1) % capacity
}

// Peek returns the oldest value without removing it
func (b *RingBuffer[T]) Peek() (value T, ok bool) {
	if b.length == 0 {
		return value, false
	}

	return b.values[b.head], true
}

// Pop removes and returns the oldest value
func (b *RingBuffer[T]) Pop() (value T, ok bool) {
	if b.length == 0 {
		return value, false
	}

	value = b.values[b.head]
	var zero T
	b.values[b.head] = zero
	b.head = (b.head + 1) % len(b.values)
	b.length--
	if b.length == 0 {
		b.head = 0
	}

	return value, true
}

// Len returns the number of retained values
func (b *RingBuffer[T]) Len() int {
	return b.length
}

// Cap returns the fixed capacity
func (b *RingBuffer[T]) Cap() int {
	return len(b.values)
}
