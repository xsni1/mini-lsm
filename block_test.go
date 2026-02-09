package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBlock(t *testing.T) {
	t.Run("exceed max block size", func(t *testing.T) {
		block := NewBlock()
		assert.Equal(t, 2, block.Size())

		assert.True(t, block.Add("1", "2"))
		assert.Equal(t, 10, block.Size())

		assert.True(t, block.Add("2", "3"))
		assert.Equal(t, 18, block.Size())

		assert.True(t, block.Add("4", "5"))
		assert.Equal(t, 26, block.Size())

		assert.True(t, block.Add(strings.Repeat("a", 1000), strings.Repeat("b", 1000)))
		assert.Equal(t, 2032, block.Size())

		assert.True(t, block.Add(strings.Repeat("a", 1000), strings.Repeat("b", 1000)))
		assert.Equal(t, 4038, block.Size())

		// 4096 - 6 - 4038 = 52
		assert.True(t, block.Add(strings.Repeat("a", 26), strings.Repeat("b", 26)))
		assert.Equal(t, 4096, block.Size())

		assert.False(t, block.Add("a", "b"))
	})

	t.Run("encode full block (4096 bytes)", func(t *testing.T) {
		block := NewBlock()
		assert.Equal(t, 2, block.Size())

		assert.True(t, block.Add("1", "2"))
		assert.Equal(t, 10, block.Size())

		assert.True(t, block.Add("2", "3"))
		assert.Equal(t, 18, block.Size())

		assert.True(t, block.Add("4", "5"))
		assert.Equal(t, 26, block.Size())

		assert.True(t, block.Add(strings.Repeat("a", 1000), strings.Repeat("b", 1000)))
		assert.Equal(t, 2032, block.Size())

		assert.True(t, block.Add(strings.Repeat("a", 1000), strings.Repeat("b", 1000)))
		assert.Equal(t, 4038, block.Size())

		assert.True(t, block.Add(strings.Repeat("a", 26), strings.Repeat("b", 26)))
		assert.Equal(t, 4096, block.Size())

		encoded := block.Encode()
		newBlock := NewBlock()
		newBlock.Decode(encoded)

		assert.Equal(t, block.offsets, newBlock.offsets)
		assert.Equal(t, block.data, newBlock.data)
		assert.Equal(t, block.Size(), newBlock.Size())
	})

	t.Run("block iterator", func(t *testing.T) {
		block := NewBlock()
		assert.Equal(t, 2, block.Size())

		assert.True(t, block.Add("1", "2"))
		assert.Equal(t, 10, block.Size())

		assert.True(t, block.Add("2", "3"))
		assert.Equal(t, 18, block.Size())

		assert.True(t, block.Add("4", "5"))
		assert.Equal(t, 26, block.Size())

		assert.True(t, block.Add(strings.Repeat("a", 1000), strings.Repeat("b", 1000)))
		assert.Equal(t, 2032, block.Size())

		assert.True(t, block.Add(strings.Repeat("a", 1000), strings.Repeat("b", 1000)))
		assert.Equal(t, 4038, block.Size())

		iter := &BlockIterator{}
		iter.CreateAndSeekToFirst(block)

		assert.Equal(t, "1", iter.Key())
		assert.Equal(t, "2", iter.Value())

		iter.Next()

		assert.Equal(t, "2", iter.Key())
		assert.Equal(t, "3", iter.Value())

		iter.Next()

		assert.Equal(t, "4", iter.Key())
		assert.Equal(t, "5", iter.Value())

		iter.Next()

		assert.Equal(t, strings.Repeat("a", 1000), iter.Key())
		assert.Equal(t, strings.Repeat("b", 1000), iter.Value())
	})

	t.Run("block iterator - create and seek - valid, invalid", func(t *testing.T) {
		block := NewBlock()
		assert.Equal(t, 2, block.Size())

		assert.True(t, block.Add("1", "2"))
		assert.Equal(t, 10, block.Size())

		assert.True(t, block.Add("2", "3"))
		assert.Equal(t, 18, block.Size())

		assert.True(t, block.Add("4", "5"))
		assert.Equal(t, 26, block.Size())

		assert.True(t, block.Add(strings.Repeat("a", 1000), strings.Repeat("b", 1000)))
		assert.Equal(t, 2032, block.Size())

		assert.True(t, block.Add(strings.Repeat("b", 1000), strings.Repeat("b", 1000)))
		assert.Equal(t, 4038, block.Size())

		assert.True(t, block.Add("y", "qwe"))
		assert.Equal(t, 4048, block.Size())

		iter := &BlockIterator{}
		iter.CreateAndSeekToKey(block, "2")
		assert.True(t, iter.IsValid())
		assert.Equal(t, "2", iter.Key())
		assert.Equal(t, "3", iter.Value())

		iter2 := &BlockIterator{}
		iter2.CreateAndSeekToKey(block, "4")
		assert.True(t, iter2.IsValid())
		assert.Equal(t, "4", iter2.Key())
		assert.Equal(t, "5", iter2.Value())

		iter3 := &BlockIterator{}
		iter3.CreateAndSeekToKey(block, "3")
		assert.True(t, iter3.IsValid())
		assert.Equal(t, "4", iter2.Key())
		assert.Equal(t, "5", iter2.Value())

		iter4 := &BlockIterator{}
		iter4.CreateAndSeekToKey(block, "o")
		assert.True(t, iter4.IsValid())
		assert.Equal(t, "y", iter4.Key())
		assert.Equal(t, "qwe", iter4.Value())

		iter5 := &BlockIterator{}
		iter5.CreateAndSeekToKey(block, "z")
		assert.False(t, iter5.IsValid())

		iter6 := &BlockIterator{}
		iter6.CreateAndSeekToKey(block, "1")
		assert.True(t, iter6.IsValid())
		assert.Equal(t, "1", iter6.Key())
		assert.Equal(t, "2", iter6.Value())
	})
}
