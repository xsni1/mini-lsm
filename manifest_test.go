package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newManifestTestLSM(t *testing.T, dir string) *LSM {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	lsm := NewLSM(ctx, 64, 4)
	cancel()

	lsm.memtablesPath = filepath.Join(dir, "%d.sst")
	lsm.memtableMaxAmount = 1
	lsm.compactionStrategy = &SimpleLeveledCompact{
		level0Trigger:    4,
		sizeRatioTrigger: 200,
		maxLevels:        4,
	}

	return lsm
}

func TestManifest_RecoverFlushes(t *testing.T) {
	dir := t.TempDir()
	lsm := newManifestTestLSM(t, dir)

	oracle := map[string]string{}
	for i := 0; i < 8; i++ {
		key := fmt.Sprintf("k%02d", i)
		value := fmt.Sprintf("v%02d-", i) + strings.Repeat("x", 80)
		lsm.Put(key, value)
		oracle[key] = value
		flushAllImmutables(lsm)
	}

	recovered := newManifestTestLSM(t, dir)
	recovered.RecoverFromManifest()

	assert.Equal(t, lsm.l0sstables, recovered.l0sstables)
	assert.Equal(t, lsm.levels, recovered.levels)
	for key, want := range oracle {
		got, ok := recovered.Get(key)
		require.True(t, ok, "expected key present: %q", key)
		assert.Equal(t, want, got)
	}
}

func TestManifest_RecoverAfterCompaction(t *testing.T) {
	dir := t.TempDir()
	lsm := newManifestTestLSM(t, dir)

	oracle := map[string]string{}
	for i := 0; i < 12; i++ {
		key := fmt.Sprintf("k%02d", i%6)
		value := fmt.Sprintf("v%02d-", i) + strings.Repeat("y", 80)
		lsm.Put(key, value)
		oracle[key] = value
		flushAllImmutables(lsm)
	}
	require.GreaterOrEqual(t, len(lsm.l0sstables), 4)

	lsm.TryCompact()
	require.Empty(t, lsm.l0sstables)
	require.NotEmpty(t, lsm.levels[0])

	recovered := newManifestTestLSM(t, dir)
	recovered.RecoverFromManifest()

	assert.Equal(t, lsm.l0sstables, recovered.l0sstables)
	assert.Equal(t, lsm.levels, recovered.levels)
	for key, want := range oracle {
		got, ok := recovered.Get(key)
		require.True(t, ok, "expected key present: %q", key)
		assert.Equal(t, want, got)
	}
}

func TestOpenLSM_RecoverFromManifestBeforeStarting(t *testing.T) {
	dir := t.TempDir()
	lsm := newManifestTestLSM(t, dir)

	value := strings.Repeat("z", 80)
	lsm.Put("key", value)
	flushAllImmutables(lsm)
	require.NotEmpty(t, lsm.l0sstables)

	ctx, cancel := context.WithCancel(context.Background())
	recovered := OpenLSM(ctx, 64, 4, filepath.Join(dir, "%d.sst"))
	cancel()

	assert.Equal(t, lsm.l0sstables, recovered.l0sstables)
	got, ok := recovered.Get("key")
	require.True(t, ok)
	assert.Equal(t, value, got)
}
