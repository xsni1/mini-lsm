package main

import "fmt"

func (l *LSM) TryFlushOldestMemtable() {
	// TODO: idk if thats correct
	l.memtablesMu.RLock()
	length := len(l.immutableMemtables)
	l.memtablesMu.RUnlock()

	if l.memtableMaxAmount > length {
		return
	}

	fmt.Println("flushing memtable")
	// TODO: in the future there should probably be stateMu taken
	// memtable rlock?

	l.memtablesMu.RLock()
	oldestMemtable := l.immutableMemtables[0]
	l.memtablesMu.RUnlock()

	sstID := l.memtableId.Add(1)
	sst := oldestMemtable.Flush(l.memtablesPath, sstID)
	l.syncDir()

	l.memtablesMu.Lock()
	defer l.memtablesMu.Unlock()

	l.immutableMemtables = l.immutableMemtables[1:]
	l.l0sstables = append(l.l0sstables, sst.id)
	l.sstables[sst.id] = sst
	l.addManifestRecord(ManifestFlushEvent, ManifestFlush{SSTID: sst.id})
}
