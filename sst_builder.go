package main

import (
	"encoding/binary"
	"os"
)

type SSTBuilder struct {
	data     []byte
	meta     []BlockMeta
	curBlock *Block
	firstKey string
	lastKey  string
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
	// TODO check if block empty?
	if s.curBlock.Empty() {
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
}

/*
	SSTable file structure
	 ____________________________________________________________________
	|                     |                         |                     |
	|     Data Blocks     |  Index (Blocks Meta)  |  Index Offset (u16) |
	|_____________________|_______________________|_____________________|
*/

func (s *SSTBuilder) Build(path string, id int64) *SST {
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		panic("could not open sst file: " + err.Error())
	}

	buf := s.data
	buf = append(buf, s.EncodeMeta()...)
	buf = binary.BigEndian.AppendUint16(buf, uint16(len(s.data)))

	if _, err := file.Write(buf); err != nil {
		panic("could not write sst file: " + err.Error())
	}
	if err := file.Sync(); err != nil {
		panic("could not sync sst file: " + err.Error())
	}

	return &SST{
		id:         id,
		file:       file,
		metaOffset: uint16(len(s.data)),
		meta:       s.meta,
	}
}

func (s *SSTBuilder) Size() int {
	return len(s.data)
}

func (s *SSTBuilder) EncodeMeta() []byte {
	buf := []byte{}

	for _, meta := range s.meta {
		buf = binary.BigEndian.AppendUint16(buf, uint16(meta.offset))

		buf = binary.BigEndian.AppendUint16(buf, uint16(len(meta.firstKey)))
		buf = append(buf, []byte(meta.firstKey)...)

		buf = binary.BigEndian.AppendUint16(buf, uint16(len(meta.lastKey)))
		buf = append(buf, []byte(meta.lastKey)...)
	}

	return buf
}
