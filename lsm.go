package main

import (
	"fmt"
	"sync"
)

type LSM struct {
	memtableSizeLimit  int
	memtableMaxAmount  int
	memtable           *Memtable
	immutableMemtables []*Memtable
	memtablesMu        sync.RWMutex
	l0sstables         []SST
	stateMu            sync.Mutex
}

func NewLSM() *LSM {
	return &LSM{
		memtableSizeLimit:  20,
		memtableMaxAmount:  2,
		immutableMemtables: make([]*Memtable, 0),
		memtable:           NewMemtable(),
	}
}

func (l *LSM) Put(key, value string) {
	// 1. put do memtable
	// 2. jesli memtable jest pelny, stworzyc nowy memtable
	// 3. jesli max ilosc memtable zflushowac memtable to do sstable
	// 4. zapisac sst do mapy

	// tutaj lock bo korzystamy z aktualnego memtable
	l.memtable.Put(key, value)

	fmt.Printf("memtable size: %d\n", l.memtable.ApproxSize)

	// w momencie gdy memtable jest bliski limitu dwa wątki mogą jednoczesnie
	// probowac stworzenie nowego memtable
	if l.memtable.ApproxSize >= l.memtableSizeLimit {
		// nadal moze byc tak ze dwa wątki znajdą się w tym miejscu
		l.stateMu.Lock()

		// dlatego po przejsciu locka sprawdzamy jeszcze raz warunek czy byc moze tymczasem memtable nie zostal juz stworzony
		if l.memtable.ApproxSize >= l.memtableSizeLimit {
			// Write lock to prevent any reads get some in-flight state of our immutable memtables / memtable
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

func (l *LSM) TryFreezeOldestMemtable() {
	if l.memtableMaxAmount < len(l.immutableMemtables) {

		// oldestMemtable := l.immutableMemtables[0]

		// obie operacje powinny byc w jednym locku raczej, bo
		// nie chemy aby odbyl sie Get() gdy memtable juz nie ma w pamieci
		// i nie jest jeszcze na dysku w postaci sstable
		// raczej chcemy plik zrobic przed wzieciem locka? zeby ogranicznyc
		// obszar krytyczny

		// usunac ją z tablicy
		// zapisac jako plik

		// 1. zrobic sstable i zapisac na dysk
		// 2. write lock zeby nic nie czytalo
		// 3. usunac memtable
		// 4. dodac sstable do l0sstables
	}
}
