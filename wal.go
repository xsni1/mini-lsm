package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"sync"
)

type WAL struct {
	path string
	file *os.File
	mu   sync.Mutex
}

type WALRecord struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func NewWAL(path string) (*WAL, error) {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	return &WAL{path: path, file: file}, nil
}

func (w *WAL) Add(key, value string) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	encodedRecord, err := json.Marshal(WALRecord{Key: key, Value: value})
	if err != nil {
		return err
	}

	encodedRecord = append(encodedRecord, '\n')
	if _, err := w.file.Write(encodedRecord); err != nil {
		return err
	}

	return w.file.Sync()
}

func (w *WAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		return nil
	}

	err := w.file.Close()
	w.file = nil
	return err
}

func ReadWAL(path string) ([]WALRecord, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()

	records := []WALRecord{}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024), 64*1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		record := WALRecord{}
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
