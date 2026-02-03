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
}
