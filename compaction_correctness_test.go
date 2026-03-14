package main

import (
	"context"
	"fmt"
	"math/rand"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type kv struct {
	k string
	v string
}

func newTestLSM(t *testing.T, memtableSizeLimit int) *LSM {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	const maxLevels = 4
	lsm := NewLSM(ctx, memtableSizeLimit, maxLevels)
	// Stop background flusher/compactor threads to keep tests deterministic.
	cancel()

	lsm.memtablesPath = filepath.Join(t.TempDir(), "%d.sst")
	// Make TryFlushOldestMemtable flush immediately once a memtable becomes immutable.
	lsm.memtableMaxAmount = 1

	// Make sure tests exercise the simple leveled compaction strategy.
	lsm.compactionStrategy = &SimpleLeveledCompact{
		level0Trigger:    4,
		sizeRatioTrigger: 200,
		maxLevels:        maxLevels,
	}

	return lsm
}

func drainScan(it Iterator) []kv {
	out := make([]kv, 0)
	for it.IsValid() {
		out = append(out, kv{k: it.Key(), v: it.Value()})
		it.Next()
	}
	return out
}

func drainScanToMap(it Iterator) map[string]string {
	out := make(map[string]string)
	for it.IsValid() {
		out[it.Key()] = it.Value()
		it.Next()
	}
	return out
}

func oracleToSortedKVs(oracle map[string]string) []kv {
	keys := make([]string, 0, len(oracle))
	for k := range oracle {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]kv, 0, len(keys))
	for _, k := range keys {
		out = append(out, kv{k: k, v: oracle[k]})
	}
	return out
}

func assertStrictlyIncreasingKeys(t *testing.T, kvs []kv) {
	t.Helper()
	for i := 1; i < len(kvs); i++ {
		if !(kvs[i-1].k < kvs[i].k) {
			t.Fatalf("keys not strictly increasing at idx=%d: prev=%q cur=%q", i, kvs[i-1].k, kvs[i].k)
		}
	}
}

func flushAllImmutables(lsm *LSM) {
	for {
		lsm.memtablesMu.RLock()
		n := len(lsm.immutableMemtables)
		lsm.memtablesMu.RUnlock()
		if n == 0 {
			return
		}
		lsm.TryFlushOldestMemtable()
	}
}

func TestCompaction_PreservesAnswers_AfterL0L1Merge(t *testing.T) {
	lsm := newTestLSM(t, 256)

	oracle := map[string]string{}
	keys := []string{"k00", "k01", "k02", "k03", "k04", "k05", "k06", "k07", "k08", "k09"}

	// Phase 1: create some L0 files and compact them into L1.
	for i := 0; i < 120; i++ {
		k := keys[i%len(keys)]
		v := fmt.Sprintf("p1-%03d-", i) + strings.Repeat("a", 32)
		lsm.Put(k, v)
		oracle[k] = v
	}

	flushAllImmutables(lsm)

	require.Greater(t, len(lsm.l0sstables), 0)
	lsm.TryCompact()
	require.Equal(t, 0, len(lsm.l0sstables))
	require.Equal(t, 4, len(lsm.levels))

	// Phase 2: introduce overwrites/new keys into fresh L0 and compact again.
	for i := 0; i < 200; i++ {
		k := keys[(i*7)%len(keys)]
		v := fmt.Sprintf("p2-%03d-", i) + strings.Repeat("b", 32)
		lsm.Put(k, v)
		oracle[k] = v
	}
	for i := 0; i < 50; i++ {
		k := fmt.Sprintf("k-new-%02d", i)
		v := fmt.Sprintf("p2n-%02d-", i) + strings.Repeat("c", 32)
		lsm.Put(k, v)
		oracle[k] = v
	}
	flushAllImmutables(lsm)
	require.Greater(t, len(lsm.l0sstables), 0)

	// Snapshot observable state via Scan and then ensure compaction does not change it.
	// Note: upper bound is intentionally high to avoid being affected by value-based upper bound bugs.
	before := drainScanToMap(lsm.Scan("", "~~~~"))

	lsm.TryCompact()

	after := drainScanToMap(lsm.Scan("", "~~~~"))
	assert.Equal(t, before, after)

	// Also verify point lookups against the oracle.
	for k, want := range oracle {
		got, ok := lsm.Get(k)
		require.True(t, ok, "expected key present: %q", k)
		assert.Equal(t, want, got, "mismatch for key=%q", k)
	}
}

func TestCompaction_OutputIsSortedAndUnique(t *testing.T) {
	lsm := newTestLSM(t, 192)

	// Write enough keys to create multiple SSTs and then compact.
	for i := 0; i < 400; i++ {
		k := fmt.Sprintf("k%04d", i%120)
		v := fmt.Sprintf("v%04d-", i) + strings.Repeat("x", 24)
		lsm.Put(k, v)
	}
	flushAllImmutables(lsm)
	require.Greater(t, len(lsm.l0sstables), 0)

	lsm.TryCompact()
	require.Equal(t, 0, len(lsm.l0sstables))
	require.Greater(t, len(lsm.levels), 0)
	require.Greater(t, len(lsm.levels[0]), 0)

	// Check that the compacted output (level 0 in this implementation) is globally sorted and unique.
	all := drainScan(lsm.Scan("", "~~~~"))
	assertStrictlyIncreasingKeys(t, all)

	// Check each SST individually as well.
	for _, sstID := range lsm.levels[0] {
		sst := lsm.sstables[sstID]
		require.NotNil(t, sst)
		it := &SSTIterator{}
		it.CreateAndSeekToFirst(sst)
		kvs := drainScan(it)
		assertStrictlyIncreasingKeys(t, kvs)
	}
}

func TestCompaction_RandomizedAgainstOracle(t *testing.T) {
	seed := int64(1337)
	r := rand.New(rand.NewSource(seed))

	lsm := newTestLSM(t, 1024)
	oracle := map[string]string{}

	keyspace := 50
	makeKey := func() string { return fmt.Sprintf("k%03d", r.Intn(keyspace)) }
	makeVal := func(step int) string {
		// Values start with 'v' so they are always < "~~~~" in string order.
		return fmt.Sprintf("v%06d-", step) + strings.Repeat("y", 16)
	}

	steps := 2000
	verify := func(step int) {
		t.Helper()
		for k, want := range oracle {
			got, ok := lsm.Get(k)
			require.True(t, ok, "seed=%d step=%d key=%q", seed, step, k)
			require.Equal(t, want, got, "seed=%d step=%d key=%q", seed, step, k)
		}
		gotKVs := drainScan(lsm.Scan("", "~~~~"))
		wantKVs := oracleToSortedKVs(oracle)
		require.Equal(t, wantKVs, gotKVs, "seed=%d step=%d", seed, step)
	}

	for step := 0; step < steps; step++ {
		x := r.Intn(100)
		switch {
		case x < 70:
			k := makeKey()
			v := makeVal(step)
			lsm.Put(k, v)
			oracle[k] = v
		case x < 90:
			k := makeKey()
			got, ok := lsm.Get(k)
			want, exists := oracle[k]
			if !exists {
				assert.False(t, ok, "seed=%d step=%d key=%q", seed, step, k)
			} else {
				require.True(t, ok, "seed=%d step=%d key=%q", seed, step, k)
				assert.Equal(t, want, got, "seed=%d step=%d key=%q", seed, step, k)
			}
		default:
			gotKVs := drainScan(lsm.Scan("", "~~~~"))
			wantKVs := oracleToSortedKVs(oracle)
			assert.Equal(t, wantKVs, gotKVs, "seed=%d step=%d", seed, step)
		}

		if step%25 == 0 {
			flushAllImmutables(lsm)
		}
		if step%100 == 0 {
			lsm.TryCompact()
			verify(step)
		}
	}

	flushAllImmutables(lsm)
	lsm.TryCompact()
	verify(steps)
}
