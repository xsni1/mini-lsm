package main

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/huandu/skiplist"
)

type Memtable struct {
	ApproxSize atomic.Uint32

	skiplist *skiplist.SkipList
	// TODO: THIS SKIPLIST IS NOT LOCK-FREE!!!! TF?
	skiplistMu sync.RWMutex
}

func NewMemtable() *Memtable {
	return &Memtable{
		skiplist:   skiplist.New(skiplist.String),
		skiplistMu: sync.RWMutex{},
	}
}

func (m *Memtable) Put(key, value string) {
	m.ApproxSize.Add(uint32(len(key) + len(value)))

	m.skiplistMu.Lock()
	defer m.skiplistMu.Unlock()

	m.skiplist.Set(key, value)
}

func (m *Memtable) Get(key string) (string, bool) {
	m.skiplistMu.RLock()
	defer m.skiplistMu.RUnlock()

	val, found := m.skiplist.GetValue(key)

	if !found {
		return "", found
	}

	return val.(string), found
}

func (m *Memtable) Scan(lower, upper string) *MemtableIterator {
	m.skiplistMu.RLock()
	defer m.skiplistMu.RUnlock()

	lo := m.skiplist.Find(lower)

	// TODO: what happens when something is inserted inbetween?
	//       element should probably be cloned
	return &MemtableIterator{
		cur:   lo,
		upper: upper,
	}
}

func (m *Memtable) Flush(path string, sstId int64) *SST {
	m.skiplistMu.RLock()
	defer m.skiplistMu.RUnlock()

	builder := NewSSTBuilder()
	cur := m.skiplist.Front()

	for cur != nil {
		builder.Add(cur.Key().(string), cur.Value.(string))
		cur = cur.Next()
	}

	builder.FinishCurrentBlock()

	return builder.Build(fmt.Sprintf(path, sstId), sstId)
}

type MemtableIterator struct {
	cur   *skiplist.Element
	upper string
}

func (it *MemtableIterator) Key() string {
	return it.cur.Key().(string)
}

func (it *MemtableIterator) Value() string {
	return it.cur.Value.(string)
}

func (it *MemtableIterator) Next() {
	it.cur = it.cur.Next()

	if it.cur != nil && strings.Compare(it.cur.Value.(string), it.upper) == 1 {
		it.cur = nil
	}
}

func (it *MemtableIterator) IsValid() bool {
	return it.cur != nil
}
