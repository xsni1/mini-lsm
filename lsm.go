package main

import (
	"context"
	"fmt"
	"os"
	"strings"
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
	l0sstables []int64
	levels     [][]int64
	sstables   map[int64]*SST

	compactionStrategy CompactStrategy
}

func NewLSM(ctx context.Context, memtableSizeLimit int, maxLevels int) *LSM {
	lsm := &LSM{
		memtableId:         atomic.Int64{},
		memtablesPath:      "%d.sst",
		memtableSizeLimit:  memtableSizeLimit,
		memtableMaxAmount:  2,
		memtable:           NewMemtable(),
		immutableMemtables: make([]*Memtable, 0),
		memtablesMu:        sync.RWMutex{},
		l0sstables:         make([]int64, 0),
		stateMu:            sync.Mutex{},
		sstables:           make(map[int64]*SST),

		levels: make([][]int64, maxLevels),

		compactionStrategy: &SimpleLeveledCompact{
			level0Trigger:    4,
			sizeRatioTrigger: 200,
			maxLevels:        maxLevels,
		},
		// compactionStrategy: &FullCompact{},
	}

	lsm.runFlusherThread(ctx)
	lsm.runCompactThread(ctx)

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
	// RLOCK -> klon -> UNRLOCK?
	l.memtablesMu.RLock()
	defer l.memtablesMu.RUnlock()

	if val, found := l.memtable.Get(key); found {
		return val, true
	}

	for i := len(l.immutableMemtables) - 1; i > -1; i-- {
		if val, found := l.immutableMemtables[i].Get(key); found {
			return val, true
		}
	}

	for i := len(l.l0sstables) - 1; i > -1; i-- {
		iter := SSTIterator{}
		iter.CreateAndSeekToKey(l.sstables[l.l0sstables[i]], key)
		if iter.IsValid() {
			if strings.Compare(iter.Key(), key) == 0 {
				return iter.Value(), true
			}
		}
	}

	// TODO: !!!
	for _, v := range l.levels {
		for i := len(v) - 1; i > -1; i-- {
			iter := SSTIterator{}
			iter.CreateAndSeekToKey(l.sstables[v[i]], key)
			if iter.IsValid() {
				fmt.Println("key: ", iter.Key(), "i: ", i)
				if strings.Compare(iter.Key(), key) == 0 {
					return iter.Value(), true
				}
			}
		}

	}

	return "", false
}

func (l *LSM) Scan(lo, hi string) Iterator {
	// RLOCK -> klon -> UNRLOCK?
	l.memtablesMu.RLock()
	defer l.memtablesMu.RUnlock()

	// Newer keys are of higher priority, hence iterate starting from the end.
	// Priority order: L0 (newest) -> L1 -> L2 -> ...
	sstIters := []Iterator{}
	for i := len(l.l0sstables) - 1; i > -1; i-- {
		sstIter := &SSTIterator{}
		sstIter.CreateAndSeekToKey(l.sstables[l.l0sstables[i]], lo)
		sstIters = append(sstIters, sstIter)
	}
	for _, level := range l.levels {
		for i := len(level) - 1; i > -1; i-- {
			sstIter := &SSTIterator{}
			sstIter.CreateAndSeekToKey(l.sstables[level[i]], lo)
			sstIters = append(sstIters, sstIter)
		}
	}

	curMemtable := l.memtable.Scan(lo, hi)
	memtableIters := []Iterator{curMemtable}
	for i := len(l.immutableMemtables) - 1; i > -1; i-- {
		memtableIters = append(memtableIters, l.immutableMemtables[i].Scan(lo, hi))
	}

	return NewScanIterator(NewTwoMergeIterator(NewMergeIterator(memtableIters...), NewMergeIterator(sstIters...)), hi)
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

		sstId := l.memtableId.Add(1)
		sst := oldestMemtable.Flush(l.memtablesPath, sstId)

		l.memtablesMu.Lock()

		l.immutableMemtables = l.immutableMemtables[1:]
		l.l0sstables = append(l.l0sstables, sst.id)
		l.sstables[sst.id] = sst

		l.memtablesMu.Unlock()
	}
}

func (l *LSM) TryCompact() {
	fmt.Println("===================")
	fmt.Println("BEFORE")
	fmt.Println("LEVEL 0: ", l.l0sstables)
	for i, v := range l.levels {
		fmt.Println("LEVEL ", i+1, ": ", v)
	}
	fmt.Println("===================")
	l.memtablesMu.Lock()
	defer l.memtablesMu.Unlock()

	task := l.compactionStrategy.Prepare(l.l0sstables, l.levels)

	// locks
	// TODO: new iterator for l1 (and beyond) sstables, as they are already sorted and not overlapping
	var iter Iterator

	switch task := task.(type) {
	case SimpleLeveledCompactTask:
		// ulgy check but whatever
		if task.destLevel == 0 && len(task.lowerSsts) == 0 && len(task.upperSsts) == 0 {
			fmt.Println("nothing to compact")
			return
		}

		lowerSstsIter := []Iterator{}
		for i := len(task.lowerSsts) - 1; i >= 0; i-- {
			iterInn := &SSTIterator{}
			iterInn.CreateAndSeekToFirst(l.sstables[task.lowerSsts[i]])
			lowerSstsIter = append(lowerSstsIter, iterInn)
		}

		upperSstsIter := []Iterator{}
		for i := len(task.upperSsts) - 1; i >= 0; i-- {
			iterInn := &SSTIterator{}
			iterInn.CreateAndSeekToFirst(l.sstables[task.upperSsts[i]])
			upperSstsIter = append(upperSstsIter, iterInn)
		}

		if task.l0triggered {
			iter = NewTwoMergeIterator(
				NewMergeIterator(upperSstsIter...),
				NewMergeIterator(lowerSstsIter...),
			)
		} else {
			iter = NewTwoMergeIterator(
				NewMergeIterator(lowerSstsIter...),
				NewMergeIterator(upperSstsIter...),
			)
		}

	case FullCompactTask:
		if len(task.l0) == 0 {
			fmt.Println("nothing to compact")
			return
		}

		l0Iters := []Iterator{}
		for i := len(task.l0) - 1; i >= 0; i-- {
			iterInn := &SSTIterator{}
			iterInn.CreateAndSeekToFirst(l.sstables[task.l0[i]])
			l0Iters = append(l0Iters, iterInn)
		}

		l1Iters := []Iterator{}
		for i := len(task.l1) - 1; i >= 0; i-- {
			iterInn := &SSTIterator{}
			iterInn.CreateAndSeekToFirst(l.sstables[task.l1[i]])
			l1Iters = append(l1Iters, iterInn)
		}

		iter = NewTwoMergeIterator(
			NewMergeIterator(l0Iters...),
			NewMergeIterator(l1Iters...),
		)
	}

	if !iter.IsValid() {
		return
	}

	newSsts := []*SST{}
	builder := NewSSTBuilder()

	for iter.IsValid() {
		builder.Add(iter.Key(), iter.Value())
		if builder.Size() > l.memtableSizeLimit {
			sstId := l.memtableId.Add(1)
			builder.FinishCurrentBlock()
			sst := builder.Build(fmt.Sprintf(l.memtablesPath, sstId), sstId)
			newSsts = append(newSsts, sst)
			builder = NewSSTBuilder()
		}

		iter.Next()
	}

	if !builder.curBlock.Empty() {
		builder.FinishCurrentBlock()
		sstId := l.memtableId.Add(1)
		sst := builder.Build(fmt.Sprintf(l.memtablesPath, sstId), sstId)
		newSsts = append(newSsts, sst)
	}

	// =======
	// after having ssts we have to apply them
	// check if correct order is kept

	l.stateMu.Lock()
	defer l.stateMu.Unlock()

	switch task := task.(type) {
	case FullCompactTask:
		for _, v := range l.sstables {
			// unlink syscall is called underneath, linux does not remove the file until
			// no handles are being held to it.
			if err := os.Remove(v.file.Name()); err != nil {
				panic("failed to remove old sst file: " + err.Error())
			}
		}

		// TODO check if it is okay to clean map and slices this way
		l.sstables = map[int64]*SST{}
		l1 := []int64{}
		for _, v := range newSsts {
			l1 = append(l1, v.id)
			l.sstables[v.id] = v
		}

		l.l0sstables = []int64{}
		l.levels = [][]int64{}

		l.levels = append(l.levels, l1)
	case SimpleLeveledCompactTask:
		for _, v := range task.lowerSsts {
			if err := os.Remove(l.sstables[v].file.Name()); err != nil {
				panic("failed to remove old sst file: " + err.Error())
			}
			delete(l.sstables, v)
		}

		for _, v := range task.upperSsts {
			if err := os.Remove(l.sstables[v].file.Name()); err != nil {
				panic("failed to remove old sst file: " + err.Error())
			}
			delete(l.sstables, v)
		}

		if task.l0triggered {
			l.l0sstables = []int64{}
			l.levels[task.destLevel] = []int64{}
		} else {
			l.levels[task.destLevel-1] = []int64{}
			l.levels[task.destLevel] = []int64{}
		}

		l1 := []int64{}
		for _, v := range newSsts {
			l1 = append(l1, v.id)
			l.sstables[v.id] = v
		}

		l.levels[task.destLevel] = l1
	}

	fmt.Println("===================")
	fmt.Println("AFTER")
	fmt.Println("LEVEL 0: ", l.l0sstables)
	for i, v := range l.levels {
		fmt.Println("LEVEL ", i+1, ": ", v)
	}
	fmt.Println("===================")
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

func (l *LSM) runCompactThread(ctx context.Context) {
	go func() {
		timer := time.NewTicker(6000 * time.Millisecond)
		for {
			select {
			case <-timer.C:
				l.TryCompact()
			case <-ctx.Done():
				timer.Stop()
			}
		}
	}()
}
