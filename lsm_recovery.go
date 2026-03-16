package main

import (
	"encoding/json"
	"fmt"
)

func (l *LSM) RecoverFromManifest() {
	records, err := ReadManifest(l.manifestPath())
	if err != nil {
		panic("failed to read manifest: " + err.Error())
	}

	l0sstables := []int64{}
	levels := make([][]int64, len(l.levels))
	maxSstID := int64(0)
	trackMax := func(ids []int64) {
		for _, id := range ids {
			maxSstID = max(maxSstID, id)
		}
	}

	for _, record := range records {
		switch record.Type {
		case ManifestFlushEvent:
			flush := ManifestFlush{}
			if err := json.Unmarshal(record.Data, &flush); err != nil {
				panic("failed to decode flush manifest record: " + err.Error())
			}

			l0sstables = append(l0sstables, flush.SSTID)
			maxSstID = max(maxSstID, flush.SSTID)
		case ManifestCompactionEvent:
			compaction := ManifestCompaction{}
			if err := json.Unmarshal(record.Data, &compaction); err != nil {
				panic("failed to decode compaction manifest record: " + err.Error())
			}

			l0sstables = cloneSSTIDs(compaction.L0)
			levels = make([][]int64, max(len(l.levels), len(compaction.Levels)))
			for i := range compaction.Levels {
				levels[i] = cloneSSTIDs(compaction.Levels[i])
			}
			trackMax(compaction.NewSSTs)
			trackMax(compaction.RemovedSSTs)
			trackMax(l0sstables)
			for _, level := range levels {
				trackMax(level)
			}
		default:
			panic("unknown manifest record type: " + record.Type)
		}
	}

	sstables := map[int64]*SST{}
	openSSTs := func(ids []int64) {
		for _, id := range ids {
			if _, exists := sstables[id]; exists {
				continue
			}

			sst := OpenSST(fmt.Sprintf(l.memtablesPath, id))
			sst.id = id
			sstables[id] = sst
		}
	}
	openSSTs(l0sstables)
	for _, level := range levels {
		openSSTs(level)
	}

	l.stateMu.Lock()
	defer l.stateMu.Unlock()
	l.memtablesMu.Lock()
	defer l.memtablesMu.Unlock()

	l.l0sstables = l0sstables
	l.levels = levels
	l.sstables = sstables
	l.memtableId.Store(maxSstID)
}

func (l *LSM) RecoverFromWAL() {
	records, err := ReadWAL(l.walPath())
	if err != nil {
		panic("failed to read WAL: " + err.Error())
	}

	for _, record := range records {
		l.memtable.Put(record.Key, record.Value)
	}
}
