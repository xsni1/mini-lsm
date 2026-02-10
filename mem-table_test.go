package main

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMemtable(t *testing.T) {
	t.Run("should find previously put element", func(t *testing.T) {
		memtable := NewMemtable()

		memtable.Put("key", "val123")

		val, found := memtable.Get("key")
		assert.True(t, found)
		assert.Equal(t, "val123", val)
	})

	t.Run("should return false when getting non-existing element", func(t *testing.T) {
		memtable := NewMemtable()

		_, found := memtable.Get("key")
		assert.False(t, found)
	})

	t.Run("should scan through the range", func(t *testing.T) {
		memtable := NewMemtable()

		memtable.Put("aaaa", "val1")
		memtable.Put("bbbb", "val2")
		memtable.Put("cccc", "val3")
		memtable.Put("dddd", "val4")
		memtable.Put("eeee", "val5")
		memtable.Put("ffff", "val6")
		memtable.Put("gggg", "val7")
		memtable.Put("hhhh", "val8")

		iter := memtable.Scan("cccc", "ffff")

		values := []string{"val3", "val4", "val5", "val6"}
		i := 0
		for iter.IsValid() {
			assert.Equal(t, values[i], iter.Value())

			iter.Next()
			i++
		}
	})

	t.Run("memtable flush", func(t *testing.T) {
		memtable := NewMemtable()

		memtable.Put("aaaa", "val1")
		memtable.Put("bbbb", "val2")
		memtable.Put("cccc", "val3")
		memtable.Put("dddd", "val4")
		memtable.Put("eeee", "val5")
		memtable.Put("ffff", "val6")
		memtable.Put("gggg", "val7")
		memtable.Put("hhhh", "val8")

		sst := memtable.Flush("test1.sst", "id")
		defer os.Remove("test1.sst")

		iter := &SSTIterator{}
		iter.CreateAndSeekToFirst(sst)

		for iter.IsValid() {
			fmt.Println(iter.Key(), iter.Value())
			iter.Next()
		}
	})
}
