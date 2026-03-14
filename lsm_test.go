package main

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLSM_Scan(t *testing.T) {
	t.Run("2 blocks merge iterator", func(t *testing.T) {
		lsm := NewLSM(context.Background(), 50, 4)
		lsm.Put("2", strings.Repeat("abcdefgh", 4))
		lsm.Put("1", strings.Repeat("a", 4))

		ac, _ := lsm.Get("2")
		assert.Equal(t, strings.Repeat("abcdefgh", 4), ac)

		ac, _ = lsm.Get("1")
		assert.Equal(t, strings.Repeat("a", 4), ac)
		assert.Equal(t, 0, len(lsm.immutableMemtables))

		// new memtable
		lsm.Put("a", strings.Repeat("qwe", 4))
		assert.Equal(t, 1, len(lsm.immutableMemtables))

		// 1st memtable contains 1-2-a keys

		lsm.Put("7", strings.Repeat("asdpo", 4))
		assert.Equal(t, 1, len(lsm.immutableMemtables))

		lsm.Put("x", strings.Repeat("poityu234", 4))
		assert.Equal(t, 2, len(lsm.immutableMemtables))

		// 2nd contains 7-x

		lsm.TryFlushOldestMemtable()
		assert.Equal(t, 1, len(lsm.immutableMemtables))

		iter := lsm.Scan("2", "x")

		expected := [][]string{
			{"2", strings.Repeat("abcdefgh", 4)},
			{"7", strings.Repeat("asdpo", 4)},
			{"a", strings.Repeat("qwe", 4)},
			{"x", strings.Repeat("poityu234", 4)},
		}
		i := 0
		for iter.IsValid() {
			assert.Equal(t, expected[i][0], iter.Key())
			assert.Equal(t, expected[i][1], iter.Value())
			iter.Next()
			i++
		}
	})

	t.Run("more blocks", func(t *testing.T) {
		lsm := NewLSM(context.Background(), 50, 4)
		lsm.Put("2", strings.Repeat("abcdefgh", 4))
		lsm.Put("1", strings.Repeat("a", 4))

		ac, _ := lsm.Get("2")
		assert.Equal(t, strings.Repeat("abcdefgh", 4), ac)

		ac, _ = lsm.Get("1")
		assert.Equal(t, strings.Repeat("a", 4), ac)
		assert.Equal(t, 0, len(lsm.immutableMemtables))

		// new memtable
		lsm.Put("a", strings.Repeat("qwe", 4))
		assert.Equal(t, 1, len(lsm.immutableMemtables))

		// 1st memtable contains 1-2-a keys

		lsm.Put("7", strings.Repeat("asdpo", 4))
		assert.Equal(t, 1, len(lsm.immutableMemtables))

		lsm.Put("x", strings.Repeat("poityu234", 4))
		assert.Equal(t, 2, len(lsm.immutableMemtables))

		// 2nd contains 7-x

		lsm.Put("ab", strings.Repeat("qweqwewqe", 3))
		lsm.Put("7b", strings.Repeat("qweqwewqe", 3))
		lsm.Put("7a", strings.Repeat("qweqwewqe", 3))
		lsm.Put("7d", strings.Repeat("qweqwewqe", 3))
		lsm.Put("a", strings.Repeat("qweqwewqe", 3))

		lsm.TryFlushOldestMemtable()

		expected := [][]string{
			{"1", "aaaa"},
			{"2", strings.Repeat("abcdefgh", 4)},
			{"7", strings.Repeat("asdpo", 4)},
			{"7a", strings.Repeat("qweqwewqe", 3)},
			{"7b", strings.Repeat("qweqwewqe", 3)},
			{"7d", strings.Repeat("qweqwewqe", 3)},
			{"a", strings.Repeat("qweqwewqe", 3)},
			{"ab", strings.Repeat("qweqwewqe", 3)},
			{"x", strings.Repeat("poityu234", 4)},
		}
		iter := lsm.Scan("0", "z")
		i := 0
		for iter.IsValid() {
			assert.Equal(t, expected[i][0], iter.Key())
			assert.Equal(t, expected[i][1], iter.Value())
			iter.Next()
			i++
		}

		expected = [][]string{
			{"2", strings.Repeat("abcdefgh", 4)},
			{"7", strings.Repeat("asdpo", 4)},
			{"7a", strings.Repeat("qweqwewqe", 3)},
			{"7b", strings.Repeat("qweqwewqe", 3)},
		}
		iter = lsm.Scan("2", "7b")
		i = 0
		for iter.IsValid() {
			assert.Equal(t, expected[i][0], iter.Key())
			assert.Equal(t, expected[i][1], iter.Value())
			iter.Next()
			i++
		}
	})

	t.Run("get operation", func(t *testing.T) {
		lsm := NewLSM(context.Background(), 50, 4)
		lsm.Put("2", strings.Repeat("abcdefgh", 4))
		lsm.Put("1", strings.Repeat("a", 4))

		ac, _ := lsm.Get("2")
		assert.Equal(t, strings.Repeat("abcdefgh", 4), ac)

		ac, _ = lsm.Get("1")
		assert.Equal(t, strings.Repeat("a", 4), ac)
		assert.Equal(t, 0, len(lsm.immutableMemtables))

		// new memtable
		lsm.Put("a", strings.Repeat("qwe", 4))
		assert.Equal(t, 1, len(lsm.immutableMemtables))

		// 1st memtable contains 1-2-a keys

		lsm.Put("7", strings.Repeat("asdpo", 4))
		assert.Equal(t, 1, len(lsm.immutableMemtables))

		lsm.Put("x", strings.Repeat("poityu234", 4))
		assert.Equal(t, 2, len(lsm.immutableMemtables))

		// 2nd contains 7-x

		lsm.Put("ab", strings.Repeat("qweqwewqe", 3))
		lsm.Put("7b", strings.Repeat("qweqwewqe", 3))
		lsm.Put("7a", strings.Repeat("qweqwewqe", 3))
		lsm.Put("7d", strings.Repeat("qweqwewqe", 3))
		lsm.Put("a", strings.Repeat("qweqwewqe", 3))

		lsm.Put("a234", strings.Repeat("qweqwewqe", 7))
		lsm.Put("9458ujh", strings.Repeat("qweqwewqe", 7))
		lsm.Put("34895", strings.Repeat("qweqwewqe", 7))
		lsm.Put("23049", strings.Repeat("qweqwewqe", 7))
		lsm.Put("45ji", strings.Repeat("qweqwewqe", 7))
		lsm.Put("34u5u", strings.Repeat("qweqwewqe", 7))

		lsm.TryFlushOldestMemtable()
		lsm.TryFlushOldestMemtable()
		lsm.TryFlushOldestMemtable()
		lsm.TryFlushOldestMemtable()
		lsm.TryFlushOldestMemtable()
		lsm.TryFlushOldestMemtable()

		found, _ := lsm.Get("ab")
		assert.Equal(t, strings.Repeat("qweqwewqe", 3), found)

		found, _ = lsm.Get("a")
		assert.Equal(t, strings.Repeat("qweqwewqe", 3), found)

		_, ok := lsm.Get("z")
		assert.False(t, ok)

		_, ok = lsm.Get("z892347")
		assert.False(t, ok)
	})
}
