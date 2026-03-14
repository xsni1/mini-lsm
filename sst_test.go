package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSST(t *testing.T) {
	t.Run("fill block", func(t *testing.T) {
		sst := NewSSTBuilder()

		sst.Add("key", "val")

		assert.Equal(t, 14, sst.curBlock.Size())
		assert.Equal(t, "key", sst.firstKey)
		assert.Equal(t, "key", sst.lastKey)

		sst.Add("key-2", "val-2")
		assert.Equal(t, 30, sst.curBlock.Size())
		assert.Equal(t, "key", sst.firstKey)
		assert.Equal(t, "key-2", sst.lastKey)

		sst.Add("abc", "val-3")
		assert.Equal(t, 44, sst.curBlock.Size())
		assert.Equal(t, "key", sst.firstKey)
		assert.Equal(t, "abc", sst.lastKey)

		sst.Add("key-of-long-val", strings.Repeat("b", 1000))
		assert.Equal(t, 1065, sst.curBlock.Size())
		assert.Equal(t, "key", sst.firstKey)
		assert.Equal(t, "key-of-long-val", sst.lastKey)

		sst.Add("key-of-long-val-2", strings.Repeat("b", 1000))
		assert.Equal(t, 2088, sst.curBlock.Size())
		assert.Equal(t, "key", sst.firstKey)
		assert.Equal(t, "key-of-long-val-2", sst.lastKey)

		sst.Add("key-of-long-val-3", strings.Repeat("b", 1000))
		assert.Equal(t, 3111, sst.curBlock.Size())
		assert.Equal(t, "key", sst.firstKey)
		assert.Equal(t, "key-of-long-val-3", sst.lastKey)

		// block overflow
		sst.Add("key-of-long-val-4", strings.Repeat("b", 1000))
		assert.Equal(t, 1025, sst.curBlock.Size())
		assert.Equal(t, "key-of-long-val-4", sst.firstKey)
		assert.Equal(t, "key-of-long-val-4", sst.lastKey)
	})

	t.Run("finish building sst", func(t *testing.T) {
		sst := NewSSTBuilder()

		sst.Add("key", "val")

		assert.Equal(t, 14, sst.curBlock.Size())
		assert.Equal(t, "key", sst.firstKey)
		assert.Equal(t, "key", sst.lastKey)

		sst.Add("key-2", "val-2")
		assert.Equal(t, 30, sst.curBlock.Size())
		assert.Equal(t, "key", sst.firstKey)
		assert.Equal(t, "key-2", sst.lastKey)

		sst.Add("abc", "val-3")
		assert.Equal(t, 44, sst.curBlock.Size())
		assert.Equal(t, "key", sst.firstKey)
		assert.Equal(t, "abc", sst.lastKey)

		sst.Add("key-of-long-val", strings.Repeat("b", 1000))
		assert.Equal(t, 1065, sst.curBlock.Size())
		assert.Equal(t, "key", sst.firstKey)
		assert.Equal(t, "key-of-long-val", sst.lastKey)

		sst.Add("key-of-long-val-2", strings.Repeat("b", 1000))
		assert.Equal(t, 2088, sst.curBlock.Size())
		assert.Equal(t, "key", sst.firstKey)
		assert.Equal(t, "key-of-long-val-2", sst.lastKey)

		sst.Add("key-of-long-val-3", strings.Repeat("x", 1000))
		assert.Equal(t, 3111, sst.curBlock.Size())
		assert.Equal(t, "key", sst.firstKey)
		assert.Equal(t, "key-of-long-val-3", sst.lastKey)

		sst.FinishCurrentBlock()
		sst.Build("1.sst", int64(1))

		openedSst := OpenSST("1.sst")
		defer os.Remove("1.sst")

		assert.Equal(t, uint16(3111), openedSst.metaOffset)
		assert.Equal(t, sst.meta, openedSst.meta)
	})

	t.Run("sst iterator", func(t *testing.T) {
		sstBuilder := NewSSTBuilder()

		sstBuilder.Add("key", "val")

		assert.Equal(t, 14, sstBuilder.curBlock.Size())
		assert.Equal(t, "key", sstBuilder.firstKey)
		assert.Equal(t, "key", sstBuilder.lastKey)

		sstBuilder.Add("key-2", "val-2")
		assert.Equal(t, 30, sstBuilder.curBlock.Size())
		assert.Equal(t, "key", sstBuilder.firstKey)
		assert.Equal(t, "key-2", sstBuilder.lastKey)

		sstBuilder.Add("abc", "val-3")
		assert.Equal(t, 44, sstBuilder.curBlock.Size())
		assert.Equal(t, "key", sstBuilder.firstKey)
		assert.Equal(t, "abc", sstBuilder.lastKey)

		sstBuilder.Add("key-of-long-val", strings.Repeat("b", 1000))
		assert.Equal(t, 1065, sstBuilder.curBlock.Size())
		assert.Equal(t, "key", sstBuilder.firstKey)
		assert.Equal(t, "key-of-long-val", sstBuilder.lastKey)

		sstBuilder.Add("key-of-long-val-2", strings.Repeat("b", 1000))
		assert.Equal(t, 2088, sstBuilder.curBlock.Size())
		assert.Equal(t, "key", sstBuilder.firstKey)
		assert.Equal(t, "key-of-long-val-2", sstBuilder.lastKey)

		sstBuilder.Add("key-of-long-val-3", strings.Repeat("b", 1000))
		assert.Equal(t, 3111, sstBuilder.curBlock.Size())
		assert.Equal(t, "key", sstBuilder.firstKey)
		assert.Equal(t, "key-of-long-val-3", sstBuilder.lastKey)

		// block overflow
		sstBuilder.Add("key-of-long-val-4", strings.Repeat("b", 1000))
		assert.Equal(t, 1025, sstBuilder.curBlock.Size())
		assert.Equal(t, "key-of-long-val-4", sstBuilder.firstKey)
		assert.Equal(t, "key-of-long-val-4", sstBuilder.lastKey)

		sstBuilder.FinishCurrentBlock()
		assert.Equal(t, 2, len(sstBuilder.meta))

		sst := sstBuilder.Build("2.sst", int64(2))
		defer os.Remove("2.sst")

		sstIter := &SSTIterator{}
		sstIter.CreateAndSeekToFirst(sst)

		assert.Equal(t, "key", sstIter.Key())
		assert.Equal(t, "val", sstIter.Value())

		sstIter.Next()
		assert.Equal(t, "key-2", sstIter.Key())
		assert.Equal(t, "val-2", sstIter.Value())

		sstIter.Next()
		assert.Equal(t, "abc", sstIter.Key())
		assert.Equal(t, "val-3", sstIter.Value())

		sstIter.Next()
		assert.Equal(t, "key-of-long-val", sstIter.Key())
		assert.Equal(t, strings.Repeat("b", 1000), sstIter.Value())

		sstIter.Next()
		assert.Equal(t, "key-of-long-val-2", sstIter.Key())
		assert.Equal(t, strings.Repeat("b", 1000), sstIter.Value())

		sstIter.Next()
		assert.Equal(t, "key-of-long-val-3", sstIter.Key())
		assert.Equal(t, strings.Repeat("b", 1000), sstIter.Value())

		sstIter.Next()
		assert.Equal(t, "key-of-long-val-4", sstIter.Key())
		assert.Equal(t, strings.Repeat("b", 1000), sstIter.Value())
	})

	t.Run("sst - create and seek to key", func(t *testing.T) {
		sstBuilder := NewSSTBuilder()

		sstBuilder.Add("abc", "val-3")
		assert.Equal(t, 16, sstBuilder.curBlock.Size())
		assert.Equal(t, "abc", sstBuilder.firstKey)
		assert.Equal(t, "abc", sstBuilder.lastKey)

		sstBuilder.Add("key", "val")
		assert.Equal(t, 28, sstBuilder.curBlock.Size())
		assert.Equal(t, "abc", sstBuilder.firstKey)
		assert.Equal(t, "key", sstBuilder.lastKey)

		sstBuilder.Add("key-2", "val-2")
		assert.Equal(t, 44, sstBuilder.curBlock.Size())
		assert.Equal(t, "abc", sstBuilder.firstKey)
		assert.Equal(t, "key-2", sstBuilder.lastKey)

		sstBuilder.Add("key-of-long-val", strings.Repeat("b", 1000))
		assert.Equal(t, 1065, sstBuilder.curBlock.Size())
		assert.Equal(t, "abc", sstBuilder.firstKey)
		assert.Equal(t, "key-of-long-val", sstBuilder.lastKey)

		sstBuilder.Add("key-of-long-val-2", strings.Repeat("b", 1000))
		assert.Equal(t, 2088, sstBuilder.curBlock.Size())
		assert.Equal(t, "abc", sstBuilder.firstKey)
		assert.Equal(t, "key-of-long-val-2", sstBuilder.lastKey)

		sstBuilder.Add("key-of-long-val-3", strings.Repeat("b", 1000))
		assert.Equal(t, 3111, sstBuilder.curBlock.Size())
		assert.Equal(t, "abc", sstBuilder.firstKey)
		assert.Equal(t, "key-of-long-val-3", sstBuilder.lastKey)

		// block overflow
		sstBuilder.Add("key-of-long-val-4", strings.Repeat("b", 1000))
		assert.Equal(t, 1025, sstBuilder.curBlock.Size())
		assert.Equal(t, "key-of-long-val-4", sstBuilder.firstKey)
		assert.Equal(t, "key-of-long-val-4", sstBuilder.lastKey)

		sstBuilder.FinishCurrentBlock()
		assert.Equal(t, 2, len(sstBuilder.meta))

		sst := sstBuilder.Build("2.sst", int64(2))
		defer os.Remove("2.sst")

		sstIter := &SSTIterator{}
		sstIter.CreateAndSeekToKey(sst, "kez")
		assert.False(t, sstIter.IsValid())

		expected := [][]string{
			{"key-2", "val-2"},
			{"key-of-long-val", strings.Repeat("b", 1000)},
			{"key-of-long-val-2", strings.Repeat("b", 1000)},
			{"key-of-long-val-3", strings.Repeat("b", 1000)},
			{"key-of-long-val-4", strings.Repeat("b", 1000)},
		}
		sstIter.CreateAndSeekToKey(sst, "key-2")
		i := 0
		for sstIter.IsValid() {
			assert.Equal(t, expected[i][0], sstIter.Key())
			assert.Equal(t, expected[i][1], sstIter.Value())
			sstIter.Next()
			i++
		}

		// searched key is smaller than everything
		expected = [][]string{
			{"abc", "val-3"},
			{"key", "val"},
			{"key-2", "val-2"},
			{"key-of-long-val", strings.Repeat("b", 1000)},
			{"key-of-long-val-2", strings.Repeat("b", 1000)},
			{"key-of-long-val-3", strings.Repeat("b", 1000)},
			{"key-of-long-val-4", strings.Repeat("b", 1000)},
		}
		i = 0
		sstIter.CreateAndSeekToKey(sst, "0")
		assert.True(t, sstIter.IsValid())
		for sstIter.IsValid() {
			assert.Equal(t, expected[i][0], sstIter.Key())
			assert.Equal(t, expected[i][1], sstIter.Value())
			sstIter.Next()
			i++
		}

		// first is the answer
		expected = [][]string{
			{"abc", "val-3"},
			{"key", "val"},
			{"key-2", "val-2"},
			{"key-of-long-val", strings.Repeat("b", 1000)},
			{"key-of-long-val-2", strings.Repeat("b", 1000)},
			{"key-of-long-val-3", strings.Repeat("b", 1000)},
			{"key-of-long-val-4", strings.Repeat("b", 1000)},
		}
		i = 0
		sstIter.CreateAndSeekToKey(sst, "abc")
		assert.True(t, sstIter.IsValid())
		for sstIter.IsValid() {
			assert.Equal(t, expected[i][0], sstIter.Key())
			assert.Equal(t, expected[i][1], sstIter.Value())
			sstIter.Next()
			i++
		}

		// last is the answer
		sstIter.CreateAndSeekToKey(sst, "key-of-long-val-4")
		assert.True(t, sstIter.IsValid())
		assert.Equal(t, "key-of-long-val-4", sstIter.Key())
		assert.Equal(t, strings.Repeat("b", 1000), sstIter.Value())
	})

	t.Run("sst - create and seek to key", func(t *testing.T) {
		sstBuilder := NewSSTBuilder()

		// overflow can happen here if the value of the loop is too big, 
		// as the offset is stored in uint16
		for i := range 35 {
			sstBuilder.Add(fmt.Sprint(i), strings.Repeat(fmt.Sprint(i), 1000))
		}

		sstBuilder.FinishCurrentBlock()

		sst := sstBuilder.Build("2.sst", int64(2))
		defer os.Remove("2.sst")


		sstIter := &SSTIterator{}
		sstIter.CreateAndSeekToKey(sst, "1")

		cur := 1
		for sstIter.IsValid() {
			assert.Equal(t, fmt.Sprint(cur), sstIter.Key())
			sstIter.Next()
			cur++
		}

	})
}
