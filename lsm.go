package main

import "fmt"

type LSM struct {
	memtableSizeLimit  int
	memtable           *Memtable
	immutableMemtables []*Memtable
}

func NewLSM() *LSM {
	return &LSM{
		memtableSizeLimit:  20,
		immutableMemtables: make([]*Memtable, 0),
		memtable:           NewMemtable(),
	}
}

func (l *LSM) Put(key, value string) {
	l.memtable.Put(key, value)

	fmt.Printf("memtable size: %d\n", l.memtable.ApproxSize)

	if l.memtable.ApproxSize >= l.memtableSizeLimit {
		l.immutableMemtables = append(l.immutableMemtables, l.memtable)
		l.memtable = NewMemtable()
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
