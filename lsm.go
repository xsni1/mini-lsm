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
	l.memtable.Put(key, value)
	if l.memtable.ApproxSize > l.memtableSizeLimit {

	}
}

func (l *LSM) Get(key string) (string, bool) {
	return l.memtable.Get(key)
}
