package colkit

// Deque is a dynamically sized double-ended queue
//
// The zero value is ready to use. A Deque must not be copied after first use
// and is not safe for concurrent use
type Deque[T any] struct {
	values []T
	front  int
	length int
}

// NewDeque returns an empty deque
func NewDeque[T any]() *Deque[T] {
	return &Deque[T]{}
}

// PushFront adds value to the front of the deque
func (d *Deque[T]) PushFront(value T) {
	d.ensureSpace()

	d.front--
	if d.front < 0 {
		d.front = len(d.values) - 1
	}
	d.values[d.front] = value
	d.length++
}

// PushBack adds value to the back of the deque
func (d *Deque[T]) PushBack(value T) {
	d.ensureSpace()

	index := (d.front + d.length) % len(d.values)
	d.values[index] = value
	d.length++
}

// PeekFront returns the front value without removing it
func (d *Deque[T]) PeekFront() (value T, ok bool) {
	if d.length == 0 {
		return value, false
	}

	return d.values[d.front], true
}

// PeekBack returns the back value without removing it
func (d *Deque[T]) PeekBack() (value T, ok bool) {
	if d.length == 0 {
		return value, false
	}

	index := (d.front + d.length - 1) % len(d.values)
	return d.values[index], true
}

// PopFront removes and returns the front value
func (d *Deque[T]) PopFront() (value T, ok bool) {
	if d.length == 0 {
		return value, false
	}

	value = d.values[d.front]
	var zero T
	d.values[d.front] = zero
	d.front = (d.front + 1) % len(d.values)
	d.length--
	if d.length == 0 {
		d.front = 0
	}

	return value, true
}

// PopBack removes and returns the back value
func (d *Deque[T]) PopBack() (value T, ok bool) {
	if d.length == 0 {
		return value, false
	}

	index := (d.front + d.length - 1) % len(d.values)
	value = d.values[index]
	var zero T
	d.values[index] = zero
	d.length--
	if d.length == 0 {
		d.front = 0
	}

	return value, true
}

// Len returns the number of values in the deque
func (d *Deque[T]) Len() int {
	return d.length
}

func (d *Deque[T]) ensureSpace() {
	if d.length < len(d.values) {
		return
	}

	capacity := len(d.values) * 2
	if capacity == 0 {
		capacity = 1
	}

	values := make([]T, capacity)
	for index := 0; index < d.length; index++ {
		values[index] = d.values[(d.front+index)%len(d.values)]
	}
	d.values = values
	d.front = 0
}
