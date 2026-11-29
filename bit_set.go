package colkit

import "math/bits"

const bitSetWordSize = bits.UintSize

// BitSet stores non-negative integer-indexed flags in dynamically growing bit-packed storage
//
// The zero value is ready to use. A BitSet must not be copied after first use
// and is not safe for concurrent use
type BitSet struct {
	words []uint
}

// NewBitSet returns an empty bit set
func NewBitSet() *BitSet {
	return &BitSet{}
}

// NewBitSetWithCapacity returns an empty bit set preallocated for the given number of bits
//
// NewBitSetWithCapacity panics if capacity is negative
func NewBitSetWithCapacity(capacity int) *BitSet {
	if capacity < 0 {
		panic("colkit: negative bit set capacity")
	}

	wordCount := 0
	if capacity > 0 {
		wordCount = (capacity-1)/bitSetWordSize + 1
	}

	return &BitSet{words: make([]uint, wordCount)}
}

// Set marks index as present, growing the bit set when needed
//
// Set panics if index is negative
func (b *BitSet) Set(index int) {
	wordIndex, mask := bitSetPosition(index)
	if wordIndex >= len(b.words) {
		b.grow(wordIndex + 1)
	}

	b.words[wordIndex] |= mask
}

// Clear marks index as absent
//
// Clear panics if index is negative
func (b *BitSet) Clear(index int) {
	wordIndex, mask := bitSetPosition(index)
	if wordIndex >= len(b.words) {
		return
	}

	b.words[wordIndex] &^= mask
}

// Has reports whether index is present
//
// Has panics if index is negative
func (b *BitSet) Has(index int) bool {
	wordIndex, mask := bitSetPosition(index)
	if wordIndex >= len(b.words) {
		return false
	}

	return b.words[wordIndex]&mask != 0
}

// Count returns the number of present indexes
func (b *BitSet) Count() int {
	count := 0
	for _, word := range b.words {
		count += bits.OnesCount(word)
	}

	return count
}

// Reset clears every index while retaining storage for reuse
func (b *BitSet) Reset() {
	clear(b.words)
}

func bitSetPosition(index int) (wordIndex int, mask uint) {
	if index < 0 {
		panic("colkit: negative bit set index")
	}

	return index / bitSetWordSize, uint(1) << (index % bitSetWordSize)
}

func (b *BitSet) grow(required int) {
	newLength := max(1, len(b.words))
	for newLength < required {
		if newLength > required/2 {
			newLength = required
			break
		}

		newLength *= 2
	}

	words := make([]uint, newLength)
	copy(words, b.words)
	b.words = words
}
