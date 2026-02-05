package main

import (
	"container/heap"
	"strings"
)

type Iterator interface {
	Key() string
	Value() string
	IsValid() bool
	Next()
}

type IteratorsHeap []Iterator

func (ih IteratorsHeap) Len() int {
	return len(ih)
}

func (ih IteratorsHeap) Less(i, j int) bool {
	if !ih[i].IsValid() && !ih[j].IsValid() {
		return true
	}

	if !ih[i].IsValid() {
		return true
	}

	if !ih[j].IsValid() {
		return false
	}

	if strings.Compare(ih[i].Key(), ih[j].Key()) == -1 {
		return true
	}

	return false
}

func (ih IteratorsHeap) Swap(i, j int) {
	ih[i], ih[j] = ih[j], ih[i]
}

func (ih *IteratorsHeap) Push(x any) {
	iter := x.(Iterator)
	*ih = append(*ih, iter)
}

func (ih *IteratorsHeap) Pop() any {
	iter := (*ih)[len(*ih)-1]

	(*ih)[len(*ih)-1] = nil
	*ih = (*ih)[:len(*ih)-1]

	return iter
}

type MergeIterator struct {
	iteratorsHeap IteratorsHeap
	curIterator   Iterator
}

func NewMergeIterator(iters ...Iterator) *MergeIterator {
	var iteratorsHeap IteratorsHeap

	heap.Init(&iteratorsHeap)

	for _, iter := range iters {
		if iter.IsValid() {
			heap.Push(&iteratorsHeap, iter)
		}
	}

	if iteratorsHeap.Len() == 0 {
		return &MergeIterator{
			curIterator:   nil,
			iteratorsHeap: iteratorsHeap,
		}
	}

	return &MergeIterator{
		curIterator:   heap.Pop(&iteratorsHeap).(Iterator),
		iteratorsHeap: iteratorsHeap,
	}
}

func (mi *MergeIterator) Next() {
	mi.curIterator.Next()

	if mi.curIterator.IsValid() {
		heap.Push(&mi.iteratorsHeap, mi.curIterator)
	}

	if mi.iteratorsHeap.Len() <= 0 {
		mi.curIterator = nil
		return
	}

	iter := heap.Pop(&mi.iteratorsHeap).(Iterator)

	mi.curIterator = iter
}

func (mi *MergeIterator) Key() string {
	return mi.curIterator.Key()
}

func (mi *MergeIterator) Value() string {
	return mi.curIterator.Value()
}

func (mi *MergeIterator) IsValid() bool {
	return mi.curIterator != nil
}
