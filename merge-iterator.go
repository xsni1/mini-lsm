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

type HeapItem struct {
	Iterator Iterator
	Idx      int
}

type IteratorsHeap []*HeapItem

func (ih IteratorsHeap) Len() int {
	return len(ih)
}

func (ih IteratorsHeap) Less(i, j int) bool {
	if strings.Compare(ih[i].Iterator.Key(), ih[j].Iterator.Key()) == 0 {
		if ih[i].Idx < ih[j].Idx {
			return true
		}

		return false
	}

	if strings.Compare(ih[i].Iterator.Key(), ih[j].Iterator.Key()) == -1 {
		return true
	}

	return false
}

func (ih IteratorsHeap) Swap(i, j int) {
	ih[i], ih[j] = ih[j], ih[i]
}

func (ih *IteratorsHeap) Push(x any) {
	item := x.(*HeapItem)
	*ih = append(*ih, &HeapItem{Iterator: item.Iterator, Idx: item.Idx})
}

func (ih *IteratorsHeap) Pop() any {
	item := (*ih)[len(*ih)-1]

	(*ih)[len(*ih)-1] = nil
	*ih = (*ih)[:len(*ih)-1]

	return item
}

type MergeIterator struct {
	iteratorsHeap IteratorsHeap
	cur           *HeapItem
}

func NewMergeIterator(iters ...Iterator) *MergeIterator {
	var iteratorsHeap IteratorsHeap

	heap.Init(&iteratorsHeap)

	for i, iter := range iters {
		if iter.IsValid() {
			heap.Push(&iteratorsHeap, &HeapItem{Iterator: iter, Idx: i})
		}
	}

	if iteratorsHeap.Len() == 0 {
		return &MergeIterator{
			cur:           nil,
			iteratorsHeap: iteratorsHeap,
		}
	}

	return &MergeIterator{
		cur:           heap.Pop(&iteratorsHeap).(*HeapItem),
		iteratorsHeap: iteratorsHeap,
	}
}

func (mi *MergeIterator) Next() {
	prev := mi.cur.Iterator.Key()

	mi.cur.Iterator.Next()

	if mi.cur.Iterator.IsValid() {
		heap.Push(&mi.iteratorsHeap, mi.cur)
	}

	if mi.iteratorsHeap.Len() <= 0 {
		mi.cur = nil
		return
	}

	iter := heap.Pop(&mi.iteratorsHeap).(*HeapItem)

	for iter.Iterator.Key() == prev {
		iter.Iterator.Next()
		if iter.Iterator.IsValid() {
			heap.Push(&mi.iteratorsHeap, iter)
		}
		if len(mi.iteratorsHeap) == 0 {
			mi.cur = nil
			return
		}
		iter = heap.Pop(&mi.iteratorsHeap).(*HeapItem)
	}

	mi.cur = iter
}

func (mi *MergeIterator) Key() string {
	return mi.cur.Iterator.Key()
}

func (mi *MergeIterator) Value() string {
	return mi.cur.Iterator.Value()
}

func (mi *MergeIterator) IsValid() bool {
	return mi.cur != nil
}
