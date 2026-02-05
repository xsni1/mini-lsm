package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMergeIterator(t *testing.T) {
	t.Run("all memtables valid", func(t *testing.T) {
		memtable1 := NewMemtable()
		memtable1.Put("a", "1")
		memtable1.Put("c", "2")
		memtable1.Put("h", "3")

		memtable2 := NewMemtable()
		memtable2.Put("b", "4")
		memtable2.Put("i", "5")
		memtable2.Put("x", "6")

		memtable3 := NewMemtable()
		memtable3.Put("u", "7")
		memtable3.Put("q", "8")
		memtable3.Put("w", "9")

		memtable4 := NewMemtable()
		memtable4.Put("s", "10")
		memtable4.Put("z", "11")
		memtable4.Put("g", "12")

		mergeIterator := NewMergeIterator(
			memtable1.Scan("a", "x"),
			memtable2.Scan("a", "x"),
			memtable3.Scan("a", "x"),
			memtable4.Scan("a", "x"),
		)

		correctOrder := [][]string{
			{"a", "1"},
			{"b", "4"},
			{"c", "2"},
			{"g", "12"},
			{"h", "3"},
			{"i", "5"},
			{"q", "8"},
			{"s", "10"},
			{"u", "7"},
			{"w", "9"},
			{"x", "6"},
			{"z", "11"},
		}
		i := 0
		for mergeIterator.IsValid() {
			assert.Equal(t, correctOrder[i][0], mergeIterator.Key())
			assert.Equal(t, correctOrder[i][1], mergeIterator.Value())
			mergeIterator.Next()
			i++
		}
	})

	t.Run("earlier iterators are of higher prio in case of same keys", func(t *testing.T) {
		memtable1 := NewMemtable()
		memtable1.Put("a", "1")
		memtable1.Put("c", "2")
		memtable1.Put("h", "3")

		memtable2 := NewMemtable()
		memtable2.Put("a", "2")
		memtable2.Put("b", "4")
		memtable2.Put("i", "5")
		memtable2.Put("x", "6")

		memtable3 := NewMemtable()
		memtable3.Put("a", "3")
		memtable3.Put("u", "7")
		memtable3.Put("q", "8")
		memtable3.Put("w", "9")

		memtable4 := NewMemtable()
		memtable4.Put("a", "4")
		memtable4.Put("s", "10")
		memtable4.Put("z", "11")
		memtable4.Put("g", "12")

		mergeIterator := NewMergeIterator(
			memtable1.Scan("a", "x"),
			memtable2.Scan("a", "x"),
			memtable3.Scan("a", "x"),
			memtable4.Scan("a", "x"),
		)

		correctOrder := [][]string{
			{"a", "1"},
			{"b", "4"},
			{"c", "2"},
			{"g", "12"},
			{"h", "3"},
			{"i", "5"},
			{"q", "8"},
			{"s", "10"},
			{"u", "7"},
			{"w", "9"},
			{"x", "6"},
			{"z", "11"},
		}
		i := 0
		for mergeIterator.IsValid() {
			assert.Equal(t, correctOrder[i][0], mergeIterator.Key())
			assert.Equal(t, correctOrder[i][1], mergeIterator.Value())
			mergeIterator.Next()
			i++
		}
	})

	t.Run("one of the memtables not valid", func(t *testing.T) {
		memtable1 := NewMemtable()
		memtable1.Put("a", "1")
		memtable1.Put("c", "2")
		memtable1.Put("h", "3")

		memtable2 := NewMemtable()
		memtable2.Put("b", "4")
		memtable2.Put("i", "5")
		memtable2.Put("x", "6")

		memtable3 := NewMemtable()

		memtable4 := NewMemtable()
		memtable4.Put("s", "10")
		memtable4.Put("z", "11")
		memtable4.Put("g", "12")

		mergeIterator := NewMergeIterator(
			memtable1.Scan("a", "x"),
			memtable2.Scan("a", "x"),
			memtable3.Scan("a", "x"),
			memtable4.Scan("a", "x"),
		)

		correctOrder := [][]string{
			{"a", "1"},
			{"b", "4"},
			{"c", "2"},
			{"g", "12"},
			{"h", "3"},
			{"i", "5"},
			{"s", "10"},
			{"x", "6"},
			{"z", "11"},
		}
		i := 0
		for mergeIterator.IsValid() {
			assert.Equal(t, correctOrder[i][0], mergeIterator.Key())
			assert.Equal(t, correctOrder[i][1], mergeIterator.Value())
			mergeIterator.Next()
			i++
		}
	})

	t.Run("one of the memtables not valid", func(t *testing.T) {
		memtable1 := NewMemtable()
		memtable2 := NewMemtable()
		memtable3 := NewMemtable()
		memtable4 := NewMemtable()

		mergeIterator := NewMergeIterator(
			memtable1.Scan("a", "x"),
			memtable2.Scan("a", "x"),
			memtable3.Scan("a", "x"),
			memtable4.Scan("a", "x"),
		)

		assert.False(t, mergeIterator.IsValid())
	})
}
