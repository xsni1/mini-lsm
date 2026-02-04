package main

import (
	"github.com/huandu/skiplist"
)

type Memtable struct {
	ApproxSize int

	skiplist *skiplist.SkipList
}

func NewMemtable() *Memtable {
	return &Memtable{
		skiplist: skiplist.New(skiplist.String),
	}
}

func (m *Memtable) Put(key, value string) {
	// if _, found := m.skiplist.GetValue(key); found {
	// 	return
	// }

	m.ApproxSize += len(key) + len(value)
	m.skiplist.Set(key, value)
}

func (m *Memtable) Get(key string) (string, bool) {
	val, found := m.skiplist.GetValue(key)

	if !found {
		return "", found
	}

	return val.(string), found
}

func (m *Memtable) Scan(upper, lower string) {
}

type MemtableIterator struct {
	upper string
	lower string
}

func (it *MemtableIterator) Key()     {}
func (it *MemtableIterator) Value()   {}
func (it *MemtableIterator) Next()    {}
func (it *MemtableIterator) IsValid() {}
