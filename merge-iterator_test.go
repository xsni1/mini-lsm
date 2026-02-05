package main

import (
	"fmt"
	"testing"
)

func TestMergeIterator(t *testing.T) {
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

	for mergeIterator.IsValid() {
		fmt.Println(mergeIterator.Key(), mergeIterator.Value())
		mergeIterator.Next()
	}
}
