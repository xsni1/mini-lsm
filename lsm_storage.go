package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func (l *LSM) storageDir() string {
	return filepath.Dir(fmt.Sprintf(l.memtablesPath, 0))
}

func (l *LSM) manifestPath() string {
	return filepath.Join(l.storageDir(), "MANIFEST")
}

func (l *LSM) walPath() string {
	return filepath.Join(l.storageDir(), "WAL")
}

func (l *LSM) ensureStorageDir() {
	if err := os.MkdirAll(l.storageDir(), 0755); err != nil {
		panic("failed to create storage directory: " + err.Error())
	}
}

func (l *LSM) syncDir() {
	l.ensureStorageDir()
	dir, err := os.Open(l.storageDir())
	if err != nil {
		panic("failed to open storage directory: " + err.Error())
	}
	defer dir.Close()

	if err := dir.Sync(); err != nil {
		panic("failed to sync storage directory: " + err.Error())
	}
}

func (l *LSM) getManifest() *Manifest {
	path := l.manifestPath()
	if l.manifest != nil && l.manifest.path == path {
		return l.manifest
	}

	if l.manifest != nil {
		if err := l.manifest.Close(); err != nil {
			panic("failed to close manifest: " + err.Error())
		}
	}

	manifest, err := NewManifest(path)
	if err != nil {
		panic("failed to open manifest: " + err.Error())
	}
	l.manifest = manifest
	return manifest
}

func (l *LSM) getWAL() *WAL {
	path := l.walPath()
	if l.wal != nil && l.wal.path == path {
		return l.wal
	}

	if l.wal != nil {
		if err := l.wal.Close(); err != nil {
			panic("failed to close WAL: " + err.Error())
		}
	}

	wal, err := NewWAL(path)
	if err != nil {
		panic("failed to open WAL: " + err.Error())
	}
	l.wal = wal
	l.syncDir()
	return wal
}

func cloneSSTIDs(ids []int64) []int64 {
	if ids == nil {
		return nil
	}

	cloned := make([]int64, len(ids))
	copy(cloned, ids)
	return cloned
}

func cloneLevels(levels [][]int64) [][]int64 {
	cloned := make([][]int64, len(levels))
	for i := range levels {
		cloned[i] = cloneSSTIDs(levels[i])
	}
	return cloned
}

func (l *LSM) addManifestRecord(typ string, data any) {
	if err := l.getManifest().Add(typ, data); err != nil {
		panic("failed to write manifest record: " + err.Error())
	}
	l.syncDir()
}
