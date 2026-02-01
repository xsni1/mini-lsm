package main

import "github.com/emirpasic/gods/trees/redblacktree"

type Memtable struct {
	ApproxSize int

	tree *redblacktree.Tree
}

func NewMemtable() *Memtable {
	return &Memtable{
		tree: redblacktree.NewWithStringComparator(),
	}
}

func (m *Memtable) Put(key, value string) {
	if _, found := m.tree.Get(key); found {
		return
	}

	m.ApproxSize += len(key) + len(value)
	m.tree.Put(key, value)
}

func (m *Memtable) Get(key string) (string, bool) {
	val, found := m.tree.Get(key)

	if !found {
		return "", found
	}

	return val.(string), found
}
