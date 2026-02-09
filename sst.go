package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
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
		file:       file,
		metaOffset: uint16(len(s.data)),
		meta:       s.meta,
	}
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

func DecodeMeta(buf []byte) []BlockMeta {
	meta := []BlockMeta{}

	idx := 0
	for idx < len(buf) {
		offset := binary.BigEndian.Uint16(buf[idx : idx+2])
		idx += 2

		firstLen := binary.BigEndian.Uint16(buf[idx : idx+2])
		idx += 2

		firstKey := buf[idx : idx+int(firstLen)]
		idx += int(firstLen)

		lastLen := binary.BigEndian.Uint16(buf[idx : idx+2])
		idx += 2

		lastKey := buf[idx : idx+int(lastLen)]
		idx += int(lastLen)

		meta = append(meta, BlockMeta{
			offset:   int(offset),
			firstKey: string(firstKey),
			lastKey:  string(lastKey),
		})
	}

	return meta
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
	metaBuf := make([]byte, int(stat.Size())-int(metaOffset)-2)
	_, err = file.ReadAt(metaBuf, int64(metaOffset))
	if err != nil {
		panic("reading file meta")
	}

	meta := DecodeMeta(metaBuf)

	return &SST{
		metaOffset: metaOffset,
		file:       file,
		meta:       meta,
	}
}

func (s *SST) ReadBlockAtIdx(idx int) []byte {
	if idx >= len(s.meta) {
		panic("read outside block")
	}

	var endOffset int
	if idx+1 < len(s.meta) {
		endOffset = s.meta[idx+1].offset
	} else {
		endOffset = int(s.metaOffset)
	}

	buf := make([]byte, endOffset-s.meta[idx].offset)
	_, err := s.file.ReadAt(buf, int64(s.meta[idx].offset))

	if err != nil {
		panic("reading at offset: " + err.Error())
	}

	return buf
}

type SSTIterator struct {
	sst              *SST
	curIdx           int
	curBlockIterator *BlockIterator
}

func (si *SSTIterator) CreateAndSeekToFirst(sst *SST) {
	block := NewBlock()
	block.Decode(sst.ReadBlockAtIdx(0))
	blockIter := &BlockIterator{}
	blockIter.CreateAndSeekToFirst(block)

	si.curIdx = 0
	si.curBlockIterator = blockIter
	si.sst = sst
}

func (si *SSTIterator) CreateAndSeekToKey(sst *SST, key string) {
	// last block whose first key is smaller than `key`
	// key: 'j'
	// [a - b] [c - e] [f - g] [h - k] [l - o]
	//	 						  ^
	lo := 0
	hi := len(sst.meta) - 1
	for lo <= hi {
		mid := (lo + hi) / 2
		if strings.Compare(sst.meta[mid].firstKey, key) < 0 {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	blkIdx := lo - 1

	// If no block may contain our key, we create an invalid iterator
	if blkIdx == -1 {
		fmt.Println("not found")

		invalidBlockIter := &BlockIterator{}
		invalidBlockIter.CreateAndSeekToFirst(NewBlock())
		si.curBlockIterator = invalidBlockIter
		si.sst = sst
		return
	}

	block := NewBlock()
	block.Decode(sst.ReadBlockAtIdx(blkIdx))
	blockIter := &BlockIterator{}
	blockIter.CreateAndSeekToKey(block, key)
	si.curBlockIterator = blockIter
	si.sst = sst
}

func (si *SSTIterator) Next() {
	si.curBlockIterator.Next()

	if !si.curBlockIterator.IsValid() {
		si.curIdx++
		if len(si.sst.meta) <= si.curIdx {
			return
		}

		block := NewBlock()
		block.Decode(si.sst.ReadBlockAtIdx(si.curIdx))

		blockIter := &BlockIterator{}
		blockIter.CreateAndSeekToFirst(block)
		si.curBlockIterator = blockIter
	}
}

func (si *SSTIterator) Key() string {
	return si.curBlockIterator.Key()
}

func (si *SSTIterator) Value() string {
	return si.curBlockIterator.Value()
}

func (si *SSTIterator) IsValid() bool {
	return si.curBlockIterator.IsValid()
}

// musimy miec strukture mapująca id_sst -> sstable
// co istotne, sstable nie może mieć na sobie pola data, bo to bez sensu
// mając sam sstable mamy jego offsety, dzieki temu na zyczenie mozemy zaladowac konkretny blok z dysku

// w ramach iteratora
// musimy miec id sstable (albo juz go wyciagnac wczesniej)
// majac sstable i fd (czy cos innego moze?) mozemy odczytac co chcemy
