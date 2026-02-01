package main

import "github.com/emirpasic/gods/trees/redblacktree"

type Memtable struct {
	ApproxSize int

	*redblacktree.Tree
}

func NewMemtable() *Memtable {
	return &Memtable{}
}

func (m *Memtable) Put(key, value string) {

}
