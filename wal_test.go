package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWAL_RecoverUnflushedMemtableAfterRestart(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "%d.sst")

	ctx, cancel := context.WithCancel(context.Background())
	lsm := OpenLSM(ctx, 1<<20, 4, path)
	value := strings.Repeat("wal-value", 16)
	lsm.Put("unflushed-key", value)
	cancel()
	if lsm.wal != nil {
		require.NoError(t, lsm.wal.Close())
	}
	require.Empty(t, lsm.l0sstables)

	reopenCtx, reopenCancel := context.WithCancel(context.Background())
	recovered := OpenLSM(reopenCtx, 1<<20, 4, path)
	defer reopenCancel()

	got, ok := recovered.Get("unflushed-key")
	require.True(t, ok)
	assert.Equal(t, value, got)
	assert.Empty(t, recovered.l0sstables)
}
