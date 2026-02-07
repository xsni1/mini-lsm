package main

type BlockMeta struct {
	offset   int
	firstKey string
	lastKey  string
}

type SST struct {
	data     []byte
	meta     []BlockMeta
	curBlock *Block
	firstKey string
	lastKey  string
}

func NewSST() *SST {
	return &SST{
		curBlock: NewBlock(),
	}
}

// TODO: in the future after sst flushing is done, somehow determine whether
// blocks in the file are aligned to FS page / disk block

// what's cool to notice - SST 100% trusts its users to Add() key-value pairs in the
// correct order - it's not its responsibility to sort them
func (s *SST) Add(key, value string) {
	if s.curBlock.Empty() {
		s.firstKey = key
	}

	if s.curBlock.Add(key, value) {
		s.lastKey = key
		return
	}

	encodedBlock := s.curBlock.Encode()
	s.meta = append(s.meta, BlockMeta{
		offset:   len(s.data),
		firstKey: s.firstKey,
		lastKey:  s.lastKey,
	})
	s.data = append(s.data, encodedBlock...)

	s.curBlock = NewBlock()
	s.firstKey = key
	s.lastKey = key
	if !s.curBlock.Add(key, value) {
		panic("catastrophe")
	}
}


// musimy miec strukture mapująca id_sst -> sstable
// co istotne, sstable nie może mieć na sobie pola data, bo to bez sensu
// mając sam sstable mamy jego offsety, dzieki temu na zyczenie mozemy zaladowac konkretny blok z dysku

// w ramach iteratora
// musimy miec id sstable (albo juz go wyciagnac wczesniej)
// majac sstable i fd (czy cos innego moze?) mozemy odczytac co chcemy
