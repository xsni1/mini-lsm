package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
)

type LSM struct {
	stateMu sync.Mutex
	writeMu sync.Mutex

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
	manifest   *Manifest
	wal        *WAL
	walEnabled bool

	compactionStrategy CompactStrategy
}

func NewLSM(ctx context.Context, memtableSizeLimit int, maxLevels int) *LSM {
	lsm := newLSM(memtableSizeLimit, maxLevels, "%d.sst")
	lsm.runFlusherThread(ctx)
	lsm.runCompactThread(ctx)

	return lsm
}

func OpenLSM(ctx context.Context, memtableSizeLimit int, maxLevels int, memtablesPath string) *LSM {
	lsm := newLSM(memtableSizeLimit, maxLevels, memtablesPath)
	lsm.walEnabled = true
	lsm.ensureStorageDir()
	lsm.RecoverFromManifest()
	lsm.RecoverFromWAL()
	lsm.runFlusherThread(ctx)
	lsm.runCompactThread(ctx)

	return lsm
}

func newLSM(memtableSizeLimit int, maxLevels int, memtablesPath string) *LSM {
	lsm := &LSM{
		memtableId:         atomic.Int64{},
		memtablesPath:      memtablesPath,
		memtableSizeLimit:  memtableSizeLimit,
		memtableMaxAmount:  2,
		memtable:           NewMemtable(),
		immutableMemtables: make([]*Memtable, 0),
		memtablesMu:        sync.RWMutex{},
		l0sstables:         make([]int64, 0),
		stateMu:            sync.Mutex{},
		writeMu:            sync.Mutex{},
		sstables:           make(map[int64]*SST),

		levels: make([][]int64, maxLevels),

		compactionStrategy: &SimpleLeveledCompact{
			level0Trigger:    4,
			sizeRatioTrigger: 200,
			maxLevels:        maxLevels,
		},
		// compactionStrategy: &FullCompact{},
	}

	return lsm
}

func (l *LSM) Put(key, value string) {
	l.writeMu.Lock()
	defer l.writeMu.Unlock()

	l.memtablesMu.RLock()

	if l.walEnabled {
		if err := l.getWAL().Add(key, value); err != nil {
			panic("failed to write WAL record: " + err.Error())
		}
	}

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
