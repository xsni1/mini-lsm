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

func NewLSM(ctx context.Context, memtableSizeLimit int) *LSM {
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

		compactionStrategy: &FullCompact{},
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

	// Newer keys are of higher priority, hence iterate starting from the end
	sstIters := []Iterator{}
	for i := len(l.l0sstables) - 1; i > -1; i-- {
		sstIter := &SSTIterator{}
		sstIter.CreateAndSeekToKey(l.sstables[l.l0sstables[i]], lo)
		sstIters = append(sstIters, sstIter)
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

		sst := oldestMemtable.Flush(l.memtablesPath, l.memtableId.Load())
		l.memtableId.Add(1)

		l.memtablesMu.Lock()

		l.immutableMemtables = l.immutableMemtables[1:]
		l.l0sstables = append(l.l0sstables, sst.id)
		l.sstables[sst.id] = sst

		l.memtablesMu.Unlock()
	}
}

func (l *LSM) TryCompact() {
	l.memtablesMu.Lock()
	defer l.memtablesMu.Unlock()

	fmt.Println("@@@@@@@@@@@@@@@@@@@@@@@")
	// fmt.Println("imm memtables: ", len(l.immutableMemtables))
	// fmt.Println("sstables: ", len(l.sstables))
	// fmt.Println("l0: ", len(l.l0sstables))
	// for i, v := range l.levels {
	// 	fmt.Println(fmt.Sprintf("level [%d]:", i), len(v))
	// }

	task := l.compactionStrategy.Prepare(l.l0sstables, l.levels)

	// locks
	// TODO: new iterator for l1 (and beyond) sstables, as they are already sorted and not overlapping
	var iter Iterator

	switch task := task.(type) {
	case FullCompactTask:
		fmt.Println("task l0 len: ", len(task.l0))
		fmt.Println("task l1 len: ", len(task.l1))

		// should be done in more general way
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

		// fmt.Println("1.")
		// a := NewMergeIterator(l0Iters...)
		// for a.IsValid() {
		// 	fmt.Println(a.Key(), " : ", a.Value())
		// 	a.Next()
		// }

		l1Iters := []Iterator{}
		for i := len(task.l1) - 1; i >= 0; i-- {
			iterInn := &SSTIterator{}
			iterInn.CreateAndSeekToFirst(l.sstables[task.l1[i]])
			l1Iters = append(l1Iters, iterInn)
		}

		// fmt.Println("2.")
		// a = NewMergeIterator(l1Iters...)
		// for a.IsValid() {
		// 	fmt.Println(a.Key(), " : ", a.Value())
		// 	a.Next()
		// }

		fmt.Println("l0 iters: ", len(l0Iters))
		fmt.Println("l1 iters: ", len(l1Iters))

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
		fmt.Println("%s : %s", iter.Key(), iter.Value())

		builder.Add(iter.Key(), iter.Value())
		if builder.Size() > l.memtableSizeLimit {
			sstId := l.memtableId.Add(1)
			sst := builder.Build(fmt.Sprintf(l.memtablesPath, sstId), sstId)
			newSsts = append(newSsts, sst)
			builder = NewSSTBuilder()
		}

		iter.Next()
	}

	fmt.Println("@@@@@")
	fmt.Println("new ssts: ", len(newSsts))

	// TODO: is it needed?
	if !builder.curBlock.Empty() {
		builder.FinishCurrentBlock()
		sstId := l.memtableId.Add(1)
		sst := builder.Build(fmt.Sprintf(l.memtablesPath, sstId), sstId)
		newSsts = append(newSsts, sst)
	}

	fmt.Println("new ssts: ", len(newSsts))
	fmt.Println("@@@@@")

	// for _, v := range newSsts {
	// 	fmt.Println("nowy: ", v.file.Name())
	// }

	// =======
	// after having ssts we have to apply them
	// check if correct order is kept

	l.stateMu.Lock()
	defer l.stateMu.Unlock()

	for _, v := range l.sstables {
		// unlink syscall is called underneath, linux does not remove the file until
		// no handles are being held to it.
		// fmt.Println("sst: " + v.file.Name())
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
	// fmt.Println("PO sstables: ", len(l.sstables))
	// fmt.Println("l0: ", len(l.l0sstables))
	// for i, v := range l.levels {
	// 	fmt.Println(fmt.Sprintf("level [%d]:", i), len(v))
	// }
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
		timer := time.NewTicker(10000 * time.Millisecond)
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
