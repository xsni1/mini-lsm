package main

type LSMStateSnapshot struct {
	MemtableApproxSize int64           `json:"memtable_approx_size"`
	ImmutableMemtables []MemtableState `json:"immutable_memtables"`
	L0SSTables         []SSTState      `json:"l0_sstables"`
	Levels             []LevelState    `json:"levels"`
	SSTableCount       int             `json:"sstable_count"`
	NextSSTID          int64           `json:"next_sst_id"`
	MemtablesPath      string          `json:"memtables_path"`
	ManifestPath       string          `json:"manifest_path"`
}

type MemtableState struct {
	ApproxSize int64 `json:"approx_size"`
}

type LevelState struct {
	Level    int        `json:"level"`
	SSTables []SSTState `json:"sstables"`
}

type SSTState struct {
	ID        int64  `json:"id"`
	Path      string `json:"path"`
	SizeBytes int64  `json:"size_bytes"`
	Blocks    int    `json:"blocks"`
	FirstKey  string `json:"first_key"`
	LastKey   string `json:"last_key"`
}

func (l *LSM) StateSnapshot() LSMStateSnapshot {
	l.memtablesMu.RLock()
	defer l.memtablesMu.RUnlock()

	snapshot := LSMStateSnapshot{
		MemtableApproxSize: int64(l.memtable.ApproxSize.Load()),
		ImmutableMemtables: make([]MemtableState, 0, len(l.immutableMemtables)),
		L0SSTables:         make([]SSTState, 0, len(l.l0sstables)),
		Levels:             make([]LevelState, 0, len(l.levels)),
		SSTableCount:       len(l.sstables),
		NextSSTID:          l.memtableId.Load() + 1,
		MemtablesPath:      l.memtablesPath,
		ManifestPath:       l.manifestPath(),
	}

	for _, memtable := range l.immutableMemtables {
		snapshot.ImmutableMemtables = append(snapshot.ImmutableMemtables, MemtableState{
			ApproxSize: int64(memtable.ApproxSize.Load()),
		})
	}

	for _, sstID := range l.l0sstables {
		snapshot.L0SSTables = append(snapshot.L0SSTables, l.sstState(sstID))
	}

	for i, level := range l.levels {
		levelState := LevelState{
			Level:    i + 1,
			SSTables: make([]SSTState, 0, len(level)),
		}
		for _, sstID := range level {
			levelState.SSTables = append(levelState.SSTables, l.sstState(sstID))
		}
		snapshot.Levels = append(snapshot.Levels, levelState)
	}

	return snapshot
}

func (l *LSM) sstState(id int64) SSTState {
	sst := l.sstables[id]
	if sst == nil {
		return SSTState{ID: id}
	}

	state := SSTState{
		ID:     id,
		Path:   sst.file.Name(),
		Blocks: len(sst.meta),
	}
	if len(sst.meta) > 0 {
		state.FirstKey = sst.meta[0].firstKey
		state.LastKey = sst.meta[len(sst.meta)-1].lastKey
	}
	if stat, err := sst.file.Stat(); err == nil {
		state.SizeBytes = stat.Size()
	}

	return state
}
