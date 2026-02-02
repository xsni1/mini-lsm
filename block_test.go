package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBlock(t *testing.T) {
	t.Run("exceed max block size", func(t *testing.T) {
		block := NewBlock()
		assert.Equal(t, 2, block.size)

		assert.True(t, block.Add("1", "2"))
		assert.Equal(t, 10, block.size)

		assert.True(t, block.Add("2", "3"))
		assert.Equal(t, 18, block.size)

		assert.True(t, block.Add("4", "5"))
		assert.Equal(t, 26, block.size)

		assert.True(t, block.Add(strings.Repeat("a", 1000), strings.Repeat("b", 1000)))
		assert.Equal(t, 2032, block.size)

		assert.True(t, block.Add(strings.Repeat("a", 1000), strings.Repeat("b", 1000)))
		assert.Equal(t, 4038, block.size)

		// 4096 - 6 - 4038 = 52
		assert.True(t, block.Add(strings.Repeat("a", 26), strings.Repeat("b", 26)))
		assert.Equal(t, 4096, block.size)

		assert.False(t, block.Add("a", "b"))
	})
}
