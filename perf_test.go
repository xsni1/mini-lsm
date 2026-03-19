package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const benchmarkKeyCount = 100_000

func newBenchmarkLSM(b *testing.B, memtableSizeLimit int) *LSM {
	b.Helper()

	lsm := newLSM(memtableSizeLimit, 4, filepath.Join(b.TempDir(), "%d.sst"))
	lsm.memtableMaxAmount = 1
	lsm.compactionStrategy = &SimpleLeveledCompact{
		level0Trigger:    1 << 30,
		sizeRatioTrigger: 200,
		maxLevels:        4,
	}

	return lsm
}

func benchmarkKeys(n int) []string {
	keys := make([]string, n)
	for i := range keys {
		keys[i] = fmt.Sprintf("key-%09d", i)
	}
	return keys
}

func flushActiveMemtable(lsm *LSM) {
	lsm.memtablesMu.Lock()
	if lsm.memtable.ApproxSize.Load() > 0 {
		lsm.immutableMemtables = append(lsm.immutableMemtables, lsm.memtable)
		lsm.memtable = NewMemtable()
	}
	lsm.memtablesMu.Unlock()

	for {
		lsm.memtablesMu.RLock()
		remaining := len(lsm.immutableMemtables)
		lsm.memtablesMu.RUnlock()
		if remaining == 0 {
			return
		}

		lsm.memtablesMu.RLock()
		oldestMemtable := lsm.immutableMemtables[0]
		lsm.memtablesMu.RUnlock()

		sstID := lsm.memtableId.Add(1)
		sst := oldestMemtable.Flush(lsm.memtablesPath, sstID)
		lsm.syncDir()

		lsm.memtablesMu.Lock()
		lsm.immutableMemtables = lsm.immutableMemtables[1:]
		lsm.l0sstables = append(lsm.l0sstables, sst.id)
		lsm.sstables[sst.id] = sst
		lsm.memtablesMu.Unlock()
	}
}

func reportOpsPerSecond(b *testing.B, elapsed time.Duration, metric string) {
	b.Helper()
	if elapsed > 0 {
		b.ReportMetric(float64(b.N)/elapsed.Seconds(), metric)
	}
}

func BenchmarkLSM_Write(b *testing.B) {
	lsm := newBenchmarkLSM(b, 1<<30)
	keys := benchmarkKeys(benchmarkKeyCount)
	value := strings.Repeat("x", 100)

	b.ReportAllocs()
	b.ResetTimer()
	start := time.Now()
	for i := 0; i < b.N; i++ {
		lsm.Put(keys[i%len(keys)], value)
	}
	reportOpsPerSecond(b, time.Since(start), "writes/s")
}

func BenchmarkLSM_ReadMemtable(b *testing.B) {
	lsm := newBenchmarkLSM(b, 1<<30)
	keys := benchmarkKeys(benchmarkKeyCount)
	value := strings.Repeat("x", 100)
	for _, key := range keys {
		lsm.Put(key, value)
	}

	b.ReportAllocs()
	b.ResetTimer()
	start := time.Now()
	for i := 0; i < b.N; i++ {
		if _, ok := lsm.Get(keys[i%len(keys)]); !ok {
			b.Fatalf("missing key %q", keys[i%len(keys)])
		}
	}
	reportOpsPerSecond(b, time.Since(start), "reads/s")
}

func BenchmarkLSM_ReadSST(b *testing.B) {
	lsm := newBenchmarkLSM(b, 1<<30)
	keys := benchmarkKeys(benchmarkKeyCount)
	value := strings.Repeat("x", 100)
	for _, key := range keys {
		lsm.Put(key, value)
	}
	flushActiveMemtable(lsm)

	b.ReportAllocs()
	b.ResetTimer()
	start := time.Now()
	for i := 0; i < b.N; i++ {
		if _, ok := lsm.Get(keys[i%len(keys)]); !ok {
			b.Fatalf("missing key %q", keys[i%len(keys)])
		}
	}
	reportOpsPerSecond(b, time.Since(start), "reads/s")
}
