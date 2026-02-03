package main

import (
	"encoding/binary"
)

// TODO: experiment with torn writes?
// https://transactional.blog/blog/2025-torn-writes
const (
	BlockSize         = 4096
	OffsetSize        = 2
	NumOfElementsSize = 2
)

type Block struct {
	data    []byte
	offsets []int
}

func NewBlock() *Block {
	return &Block{}
}

func (b *Block) Add(key, value string) bool {
	entrySize := len(key) + len(value) + 4 + OffsetSize
	// Each entry contains key-length (2B) and value-length (2B) + 2B of offset
	if (b.Size() + entrySize) > BlockSize {
		return false
	}

	b.offsets = append(b.offsets, len(b.data))

	b.data = binary.BigEndian.AppendUint16(b.data, uint16(len(key)))
	b.data = append(b.data, []byte(key)...)
	b.data = binary.BigEndian.AppendUint16(b.data, uint16(len(value)))
	b.data = append(b.data, []byte(value)...)

	return true
}

func (b *Block) Encode() [BlockSize]byte {
	buf := [BlockSize]byte{}

	numOfElements := []byte{}
	numOfElements = binary.BigEndian.AppendUint16(numOfElements, uint16(len(b.offsets)))
	copy(buf[len(buf)-NumOfElementsSize:], numOfElements)

	copy(buf[:len(b.data)], b.data)

	offsetsBuf := []byte{}
	for _, offset := range b.offsets {
		offsetsBuf = binary.BigEndian.AppendUint16(offsetsBuf, uint16(offset))
	}

	copy(buf[len(b.data):len(b.data)+len(offsetsBuf)], offsetsBuf)

	return buf
}

func (b *Block) Decode(buf [BlockSize]byte) {
	numElements := binary.BigEndian.Uint16(buf[len(buf)-NumOfElementsSize:])
	offsetsStart := len(buf) - NumOfElementsSize - (NumOfElementsSize * int(numElements))

	b.data = buf[:offsetsStart]

	offsetsBuf := buf[offsetsStart : offsetsStart+int(numElements)*NumOfElementsSize]
	for i := 0; i < len(offsetsBuf); i += 2 {
		b.offsets = append(b.offsets, int(binary.BigEndian.Uint16(offsetsBuf[i:i+2])))
	}
}

func (b *Block) Size() int {
	//                                                        size in bytes of u16
	return NumOfElementsSize + len(b.data) + len(b.offsets) * 2
}
