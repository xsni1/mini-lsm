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

type SST struct {
	id         int64
	file       *os.File
	metaOffset uint16
	meta       []BlockMeta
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
