package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"sync"
)

const (
	ManifestFlushEvent      = "flush"
	ManifestCompactionEvent = "compaction"
)

type Manifest struct {
	path string
	file *os.File
	mu   sync.Mutex
}

func NewManifest(path string) (*Manifest, error) {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	return &Manifest{path: path, file: file}, nil
}

type ManifestRecord struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type ManifestFlush struct {
	SSTID int64 `json:"sst_id"`
}

type ManifestCompaction struct {
	NewSSTs     []int64   `json:"new_ssts"`
	RemovedSSTs []int64   `json:"removed_ssts"`
	L0          []int64   `json:"l0"`
	Levels      [][]int64 `json:"levels"`
}

// manifest's format is kind of JSONL
func (m *Manifest) Add(typ string, data any) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	encodedData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	encodedRecord, err := json.Marshal(ManifestRecord{Type: typ, Data: encodedData})
	if err != nil {
		return err
	}

	encodedRecord = append(encodedRecord, '\n')
	if _, err := m.file.Write(encodedRecord); err != nil {
		return err
	}

	return m.file.Sync()
}

func (m *Manifest) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.file == nil {
		return nil
	}

	err := m.file.Close()
	m.file = nil
	return err
}

func ReadManifest(path string) ([]ManifestRecord, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	records := []ManifestRecord{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		record := ManifestRecord{}
		if err := json.Unmarshal(line, &record); err != nil {
			return nil, err
		}
		records = append(records, record)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return records, nil
}
