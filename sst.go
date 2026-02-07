package main

import (
	"encoding/binary"
	"os"
)

type BlockMeta struct {
	offset   int
	firstKey string
	lastKey  string
}

type SSTBuilder struct {
	data     []byte
	meta     []BlockMeta
	curBlock *Block
	firstKey string
	lastKey  string
}

type SST struct {
	file       *os.File
	metaOffset uint16
	meta       []BlockMeta
}

func NewSSTBuilder() *SSTBuilder {
	return &SSTBuilder{
		curBlock: NewBlock(),
	}
}

// TODO: in the future after sst flushing is done, somehow determine whether
// blocks in the file are aligned to FS page / disk block

// what's cool to notice - SST 100% trusts its users to Add() key-value pairs in the
// correct order - it's not its responsibility to sort them
func (s *SSTBuilder) Add(key, value string) {
	if s.curBlock.Empty() {
		s.firstKey = key
	}

	if s.curBlock.Add(key, value) {
		s.lastKey = key
		return
	}

	s.FinishCurrentBlock()

	s.firstKey = key
	s.lastKey = key
	if !s.curBlock.Add(key, value) {
		panic("catastrophe")
	}
}

func (s *SSTBuilder) FinishCurrentBlock() {
	encodedBlock := s.curBlock.Encode()
	s.meta = append(s.meta, BlockMeta{
		offset:   len(s.data),
		firstKey: s.firstKey,
		lastKey:  s.lastKey,
	})
	s.data = append(s.data, encodedBlock...)

	s.curBlock = NewBlock()
}

/*
	SSTable file structure
	 ____________________________________________________________________
	|					  |						  |						|
	| 	  Data Blocks     |	 Index (Blocks Meta)  |  Index Offset (u16) |
	|_____________________|_______________________|_____________________|
*/

func (s *SSTBuilder) Build(path, id string) *SST {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		panic("could not open sst file: " + err.Error())
	}

	buf := s.data
	buf = append(buf, s.EncodeMeta()...)
	buf = binary.BigEndian.AppendUint16(buf, uint16(len(s.data)))

	file.Write(buf)

	return &SST{
		file: file,
	}
}

func (s *SSTBuilder) EncodeMeta() []byte {
	buf := []byte{}

	for _, meta := range s.meta {
		buf = binary.BigEndian.AppendUint16(buf, uint16(meta.offset))
		buf = append(buf, []byte(meta.firstKey)...)
		buf = append(buf, []byte(meta.lastKey)...)
	}

	return buf
}

func OpenSST(path string) *SST {
	file, err := os.OpenFile(path, os.O_RDONLY, 0644)
	if err != nil {
		panic("could not load sst file")
	}

	stat, err := file.Stat()
	if err != nil {
		panic("could not get file stat")
	}

	rawMetaOffset := make([]byte, 2)
	_, err = file.ReadAt(rawMetaOffset, stat.Size()-2)
	if err != nil {
		panic("reading file")
	}

	metaOffset := binary.BigEndian.Uint16(rawMetaOffset)

	return &SST{
		metaOffset: metaOffset,
		file:       file,
	}
}

type SSTIterator struct {
	// curBlockIterator
	// curIdx
}

func (si *SSTIterator) CreateAndSeekToFirst(sst *SST) {
}

// musimy miec strukture mapująca id_sst -> sstable
// co istotne, sstable nie może mieć na sobie pola data, bo to bez sensu
// mając sam sstable mamy jego offsety, dzieki temu na zyczenie mozemy zaladowac konkretny blok z dysku

// w ramach iteratora
// musimy miec id sstable (albo juz go wyciagnac wczesniej)
// majac sstable i fd (czy cos innego moze?) mozemy odczytac co chcemy
