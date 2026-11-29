package colkit

import (
	"math"
	"sort"
)

type topKEntry[T any] struct {
	value    T
	sequence uint64
}

// TopK incrementally retains a fixed number of least- or greatest-priority values
//
// The zero value is valid with zero capacity. A TopK must not be copied after
// first use and is not safe for concurrent use
type TopK[T any] struct {
	entries           []topKEntry[T]
	compare           func(a, b T) int
	order             PriorityOrder
	capacity          int
	nextSequence      uint64
	sequenceExhausted bool
}

// NewTopK returns an empty selector that retains at most k values
//
// NewTopK panics if k is negative, compare is nil, or order is invalid
func NewTopK[T any](k int, compare func(a, b T) int, order PriorityOrder) *TopK[T] {
	if k < 0 {
		panic("colkit: negative TopK capacity")
	}
	if compare == nil {
		panic("colkit: TopK comparator is nil")
	}
	if order != MinPriority && order != MaxPriority {
		panic("colkit: invalid TopK priority order")
	}
	return &TopK[T]{entries: make([]topKEntry[T], 0, k), compare: compare, order: order, capacity: k}
}

// Add considers value for retention among the configured top values
func (t *TopK[T]) Add(value T) {
	if t.capacity == 0 {
		return
	}
	if t.sequenceExhausted {
		panic("colkit: TopK insertion sequence exhausted")
	}
	entry := topKEntry[T]{value: value, sequence: t.nextSequence}
	if t.nextSequence == math.MaxUint64 {
		t.sequenceExhausted = true
	} else {
		t.nextSequence++
	}
	if len(t.entries) < t.capacity {
		t.entries = append(t.entries, entry)
		t.siftUp(len(t.entries) - 1)
		return
	}
	if !t.better(entry, t.entries[0]) {
		return
	}
	t.entries[0] = entry
	t.siftDown(0)
}

// Values returns an independently backed snapshot in configured priority order
func (t *TopK[T]) Values() []T {
	entries := append([]topKEntry[T]{}, t.entries...)
	sort.Slice(entries, func(i, j int) bool { return t.better(entries[i], entries[j]) })
	values := make([]T, len(entries))
	for i, entry := range entries {
		values[i] = entry.value
	}
	return values
}

// Len returns the number of retained values
func (t *TopK[T]) Len() int { return len(t.entries) }

// Cap returns the maximum number of retained values
func (t *TopK[T]) Cap() int { return t.capacity }

func (t *TopK[T]) better(a, b topKEntry[T]) bool {
	result := t.compare(a.value, b.value)
	if result == 0 {
		return a.sequence < b.sequence
	}
	if t.order == MinPriority {
		return result < 0
	}
	return result > 0
}

func (t *TopK[T]) worse(a, b topKEntry[T]) bool { return t.better(b, a) }

func (t *TopK[T]) siftUp(index int) {
	for index > 0 {
		parent := (index - 1) / 2
		if !t.worse(t.entries[index], t.entries[parent]) {
			return
		}
		t.entries[index], t.entries[parent] = t.entries[parent], t.entries[index]
		index = parent
	}
}

func (t *TopK[T]) siftDown(index int) {
	for {
		left := index*2 + 1
		if left >= len(t.entries) {
			return
		}
		worst := left
		right := left + 1
		if right < len(t.entries) && t.worse(t.entries[right], t.entries[left]) {
			worst = right
		}
		if !t.worse(t.entries[worst], t.entries[index]) {
			return
		}
		t.entries[index], t.entries[worst] = t.entries[worst], t.entries[index]
		index = worst
	}
}
