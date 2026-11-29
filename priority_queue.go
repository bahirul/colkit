package colkit

import "math"

// PriorityOrder selects which comparator result has the highest priority
type PriorityOrder uint8

const (
	// MinPriority returns values from least to greatest according to the comparator
	MinPriority PriorityOrder = iota
	// MaxPriority returns values from greatest to least according to the comparator
	MaxPriority
)

type priorityQueueEntry[T any] struct {
	value    T
	sequence uint64
}

// PriorityQueue is a stable min- or max-priority binary heap
//
// The zero value supports Len, Peek, and Pop. Push on a zero-value queue panics
// because no comparator is available; PriorityQueue is not safe for concurrent use
type PriorityQueue[T any] struct {
	entries           []priorityQueueEntry[T]
	compare           func(a, b T) int
	order             PriorityOrder
	nextSequence      uint64
	sequenceExhausted bool
}

// NewPriorityQueue creates an empty stable priority queue
//
// NewPriorityQueue panics if compare is nil or order is invalid. The comparator
// must provide a consistent total preorder and follows cmp.Compare sign conventions
func NewPriorityQueue[T any](compare func(a, b T) int, order PriorityOrder) *PriorityQueue[T] {
	if compare == nil {
		panic("colkit: priority queue comparator is nil")
	}

	if order != MinPriority && order != MaxPriority {
		panic("colkit: invalid priority order")
	}

	return &PriorityQueue[T]{compare: compare, order: order}
}

// Push adds value to the queue
//
// Push panics if the queue has no comparator or its insertion sequence is exhausted
func (q *PriorityQueue[T]) Push(value T) {
	if q.compare == nil {
		panic("colkit: priority queue comparator is missing")
	}

	if q.sequenceExhausted {
		panic("colkit: priority queue insertion sequence exhausted")
	}

	entry := priorityQueueEntry[T]{value: value, sequence: q.nextSequence}
	if q.nextSequence == math.MaxUint64 {
		q.sequenceExhausted = true
	} else {
		q.nextSequence++
	}

	q.entries = append(q.entries, entry)
	q.siftUp(len(q.entries) - 1)
}

// Peek returns the next value without removing it
func (q *PriorityQueue[T]) Peek() (value T, ok bool) {
	if len(q.entries) == 0 {
		return value, false
	}

	return q.entries[0].value, true
}

// Pop removes and returns the next value
func (q *PriorityQueue[T]) Pop() (value T, ok bool) {
	if len(q.entries) == 0 {
		return value, false
	}

	value = q.entries[0].value
	last := len(q.entries) - 1
	q.entries[0] = q.entries[last]
	var zero priorityQueueEntry[T]
	q.entries[last] = zero
	q.entries = q.entries[:last]
	if len(q.entries) > 0 {
		q.siftDown(0)
	}

	return value, true
}

// Len returns the number of values in the queue
func (q *PriorityQueue[T]) Len() int {
	return len(q.entries)
}

func (q *PriorityQueue[T]) higherPriority(a, b priorityQueueEntry[T]) bool {
	result := q.compare(a.value, b.value)
	if result == 0 {
		return a.sequence < b.sequence
	}

	if q.order == MinPriority {
		return result < 0
	}

	return result > 0
}

func (q *PriorityQueue[T]) siftUp(index int) {
	for index > 0 {
		parent := (index - 1) / 2
		if !q.higherPriority(q.entries[index], q.entries[parent]) {
			return
		}

		q.entries[index], q.entries[parent] = q.entries[parent], q.entries[index]
		index = parent
	}
}

func (q *PriorityQueue[T]) siftDown(index int) {
	for {
		left := index*2 + 1
		if left >= len(q.entries) {
			return
		}

		preferred := left
		right := left + 1
		if right < len(q.entries) && q.higherPriority(q.entries[right], q.entries[left]) {
			preferred = right
		}

		if !q.higherPriority(q.entries[preferred], q.entries[index]) {
			return
		}

		q.entries[index], q.entries[preferred] = q.entries[preferred], q.entries[index]
		index = preferred
	}
}
