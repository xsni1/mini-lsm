package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type LSM struct {
	memtableId         atomic.Int64
	memtablesPath      string
	memtableSizeLimit  int
	memtableMaxAmount  int
	memtable           *Memtable
	immutableMemtables []*Memtable
	memtablesMu        sync.RWMutex
	l0sstables         []*SST
	stateMu            sync.Mutex
}

func NewLSM(ctx context.Context) *LSM {
	lsm := &LSM{
		memtableId:         atomic.Int64{},
		memtablesPath:      "%d.sst",
		memtableSizeLimit:  2000,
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

func (l *LSM) TryFlushOldestMemtable() {
	// TODO: idk if thats correct
	l.memtablesMu.RLock()
	length := len(l.immutableMemtables)
	l.memtablesMu.RUnlock()

	if l.memtableMaxAmount < length {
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
