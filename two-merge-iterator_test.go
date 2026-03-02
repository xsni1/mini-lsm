package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTwoMergeIterator(t *testing.T) {
	t.Run("two blocks merge", func(t *testing.T) {
		block1 := NewBlock()
		block1.Add("a", "1")
		block1.Add("c", "3")
		block1.Add("e", "5")
		block1.Add("f", "6")
		block1.Add("h", "10")

		block2 := NewBlock()
		block2.Add("a", "10")
		block2.Add("b", "2")
		block2.Add("d", "9")
		block2.Add("f", "22")
		block2.Add("g", "12")
		block2.Add("x", "23")

		iter1 := &BlockIterator{}
		iter1.CreateAndSeekToFirst(block1)

		iter2 := &BlockIterator{}
		iter2.CreateAndSeekToFirst(block2)

		twoMergeIterator := NewTwoMergeIterator(iter1, iter2)
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "a", twoMergeIterator.Key())
		assert.Equal(t, "1", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "b", twoMergeIterator.Key())
		assert.Equal(t, "2", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "c", twoMergeIterator.Key())
		assert.Equal(t, "3", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "d", twoMergeIterator.Key())
		assert.Equal(t, "9", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "e", twoMergeIterator.Key())
		assert.Equal(t, "5", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "f", twoMergeIterator.Key())
		assert.Equal(t, "6", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "g", twoMergeIterator.Key())
		assert.Equal(t, "12", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "h", twoMergeIterator.Key())
		assert.Equal(t, "10", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "x", twoMergeIterator.Key())
		assert.Equal(t, "23", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.False(t, twoMergeIterator.IsValid())
	})

	t.Run("two merge iterator out of two merge iterators", func(t *testing.T) {
		block1 := NewBlock()
		block1.Add("a", "1")
		block1.Add("c", "3")
		block1.Add("e", "5")
		block1.Add("f", "6")
		block1.Add("h", "10")

		block2 := NewBlock()
		block2.Add("a", "10")
		block2.Add("b", "2")
		block2.Add("d", "9")
		block2.Add("f", "22")
		block2.Add("g", "12")
		block2.Add("x", "23")

		iter1 := &BlockIterator{}
		iter1.CreateAndSeekToFirst(block1)

		iter2 := &BlockIterator{}
		iter2.CreateAndSeekToFirst(block2)

		twoMergeIterator := NewTwoMergeIterator(iter1, iter2)
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "a", twoMergeIterator.Key())
		assert.Equal(t, "1", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "b", twoMergeIterator.Key())
		assert.Equal(t, "2", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "c", twoMergeIterator.Key())
		assert.Equal(t, "3", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "d", twoMergeIterator.Key())
		assert.Equal(t, "9", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "e", twoMergeIterator.Key())
		assert.Equal(t, "5", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "f", twoMergeIterator.Key())
		assert.Equal(t, "6", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "g", twoMergeIterator.Key())
		assert.Equal(t, "12", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "h", twoMergeIterator.Key())
		assert.Equal(t, "10", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.True(t, twoMergeIterator.IsValid())
		assert.Equal(t, "x", twoMergeIterator.Key())
		assert.Equal(t, "23", twoMergeIterator.Value())

		twoMergeIterator.Next()
		assert.False(t, twoMergeIterator.IsValid())
	})
}
