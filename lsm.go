package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type LSM struct {
	stateMu sync.Mutex

	memtableId         atomic.Int64
	memtablesPath      string
	memtableSizeLimit  int
	memtableMaxAmount  int
	memtable           *Memtable
	immutableMemtables []*Memtable
	memtablesMu        sync.RWMutex

	// Slice to save the order of the SSTs
	// TODO: it should contain only IDs
	l0sstables []*SST
	sstables   map[string]*SST
}

func NewLSM(ctx context.Context, memtableSizeLimit int) *LSM {
	lsm := &LSM{
		memtableId:         atomic.Int64{},
		memtablesPath:      "%d.sst",
		memtableSizeLimit:  memtableSizeLimit,
		memtableMaxAmount:  2,
		memtable:           NewMemtable(),
		immutableMemtables: make([]*Memtable, 0),
		memtablesMu:        sync.RWMutex{},
		l0sstables:         make([]*SST, 0),
		stateMu:            sync.Mutex{},
	}

	lsm.runFlusherThread(ctx)

	return lsm
}

func (l *LSM) Put(key, value string) {
	l.memtablesMu.RLock()

	l.memtable.Put(key, value)
	size := l.memtable.ApproxSize.Load()

	l.memtablesMu.RUnlock()

	if size >= uint32(l.memtableSizeLimit) {
		// Multiple threads could potentially see memtable as above its size limit
		// at the same time, which could lead to creating multiple memtables.
		// Hence we lock here and check the condition again below.
		l.stateMu.Lock()

		// It is okay to access live memtable - l.memtable here, as we are the only reader/writer
		// since stateMu is taken
		if l.memtable.ApproxSize.Load() >= uint32(l.memtableSizeLimit) {
			// Write lock to prevent any reads to get some in-flight state of our immutable memtables / memtable
			l.memtablesMu.Lock()
			l.immutableMemtables = append(l.immutableMemtables, l.memtable)
			l.memtable = NewMemtable()
			l.memtablesMu.Unlock()
		}

		l.stateMu.Unlock()
	}
}

func (l *LSM) Get(key string) (string, bool) {
	if val, found := l.memtable.Get(key); found {
		return val, true
	}

	for _, memtable := range l.immutableMemtables {
		if val, found := memtable.Get(key); found {
			return val, true
		}
	}

	return "", false
}

func (l *LSM) Scan(lo, hi string) *TwoMergeIterator {
	// RLOCK -> klon -> UNRLOCK?

	// fmt.Println(l.l0sstables)
	// fmt.Println("l0sstables: ")
	// s := l.l0sstables
	// for _, v := range s {
	// 	fmt.Println(v.meta)
	// 	it := SSTIterator{}
	// 	it.CreateAndSeekToFirst(v)
	// 	for it.IsValid() {
	// 		fmt.Println(it.Key(), it.Value())
	// 		it.Next()
	// 	}
	// }
	// fmt.Println("@@@@")

	// fmt.Println("imms: ")
	// for _, v := range l.immutableMemtables {
	// 	fmt.Println(v)
	// 	it := v.Scan("0", "x")
	// 	for it.IsValid() {
	// 		fmt.Println(it.Key(), it.Value())
	// 		it.Next()
	// 	}
	// }
	// fmt.Println("@@@@")

	// Newer keys are of higher priority, hence iterate starting from the end
	// for _, sst := range l.l0sstables
	sstIters := []Iterator{}
	for i := len(l.l0sstables)-1; i > -1; i-- {
		sstIter := &SSTIterator{}
		sstIter.CreateAndSeekToKey(l.l0sstables[i], lo)
		sstIters = append(sstIters, sstIter)
	}

	curMemtable := l.memtable.Scan(lo, hi)
	memtableIters := []Iterator{curMemtable}
	for i := len(l.immutableMemtables)-1; i > -1; i-- {
		memtableIters = append(memtableIters, l.immutableMemtables[i].Scan(lo, hi))
	}

	return NewTwoMergeIterator(NewMergeIterator(memtableIters...), NewMergeIterator(sstIters...))
}

func (l *LSM) TryFlushOldestMemtable() {
	// TODO: idk if thats correct
	l.memtablesMu.RLock()
	length := len(l.immutableMemtables)
	l.memtablesMu.RUnlock()

	if l.memtableMaxAmount <= length {
		fmt.Println("flushing memtable")
		// TODO: in the future there should probably be stateMu taken
		// memtable rlock?

		l.memtablesMu.RLock()
		oldestMemtable := l.immutableMemtables[0]
		l.memtablesMu.RUnlock()

		sst := oldestMemtable.Flush(l.memtablesPath, l.memtableId.Load())
		l.memtableId.Add(1)

		l.memtablesMu.Lock()

		l.immutableMemtables = l.immutableMemtables[1:]
		l.l0sstables = append(l.l0sstables, sst)

		l.memtablesMu.Unlock()
	}
}

func (l *LSM) runFlusherThread(ctx context.Context) {
	go func() {
		timer := time.NewTicker(50 * time.Millisecond)
		for {
			select {
			case <-timer.C:
				l.TryFlushOldestMemtable()
			case <-ctx.Done():
				timer.Stop()
			}
		}

	}()
}
