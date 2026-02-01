package main

type LSM struct {
	memtableSizeLimit int
	memtable          *Memtable
}

func NewLSM() *LSM {
	return &LSM{
		memtable: NewMemtable(),
	}
}

func (l *LSM) Put(key, value string) {
	// l.memtable.Size
}
