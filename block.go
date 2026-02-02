package main

import "encoding/binary"

// TODO: experiment with torn writes?
// https://transactional.blog/blog/2025-torn-writes
const BlockSize = 4096

type Block struct {
	size    int
	data    []byte
	offsets []int
}

func NewBlock() *Block {
	return &Block{
		// Initialize with num_of_elements in mind - which takes 2B
		size: 2,
	}
}

func (b *Block) Add(key, value string) bool {
	entrySize := len(key) + len(value) + 4 + 2
	// Each entry contains key-length (2B) and value-length (2B) + 2B of offset
	if (b.size + entrySize) > BlockSize {
		return false
	}

	b.offsets = append(b.offsets, len(b.data))

	b.data = binary.BigEndian.AppendUint16(b.data, uint16(len(key)))
	b.data = append(b.data, []byte(key)...)
	b.data = binary.BigEndian.AppendUint16(b.data, uint16(len(value)))
	b.data = append(b.data, []byte(value)...)

	b.size += entrySize

	return true
}

func (b *Block) Encode() [BlockSize]byte {
	buf := [BlockSize]byte{}

	numOfElements := []byte{}
	numOfElements = binary.BigEndian.AppendUint16(numOfElements, uint16(len(b.offsets)))
	copy(buf[len(buf)-2:], numOfElements)

	copy(buf[:len(b.data)], b.data)

	offsetsBuf := []byte{}
	for _, offset := range b.offsets {
		offsetsBuf = binary.BigEndian.AppendUint16(offsetsBuf, uint16(offset))
	}

	copy(buf[len(b.data)+1:len(b.offsets)+len(b.data)], offsetsBuf)

	return buf
}
