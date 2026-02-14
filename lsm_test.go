package main

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLSM_Scan(t *testing.T) {
	lsm := NewLSM(context.Background(), 50)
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

	// 2nd contains 7-x?

	lsm.TryFlushOldestMemtable()
	assert.Equal(t, 1, len(lsm.immutableMemtables))

	iter := lsm.Scan("2", "x")

	for iter.IsValid() {
		fmt.Println(iter.Key(), iter.Value())
		iter.Next()
	}
}
