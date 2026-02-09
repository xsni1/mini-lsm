package main

import (
	"encoding/binary"
	"strings"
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

	// TODO: research this
	// If block is empty, inserted key-value can exceed its maximum length
	if ((b.Size() + entrySize) > BlockSize) && !b.Empty() {
		return false
	}

	b.offsets = append(b.offsets, len(b.data))

	b.data = binary.BigEndian.AppendUint16(b.data, uint16(len(key)))
	b.data = append(b.data, []byte(key)...)
	b.data = binary.BigEndian.AppendUint16(b.data, uint16(len(value)))
	b.data = append(b.data, []byte(value)...)

	return true
}

func (b *Block) Encode() []byte {
	buf := []byte{}
	numOfElements := []byte{}
	numOfElements = binary.BigEndian.AppendUint16(numOfElements, uint16(len(b.offsets)))

	offsetsBuf := []byte{}
	for _, offset := range b.offsets {
		offsetsBuf = binary.BigEndian.AppendUint16(offsetsBuf, uint16(offset))
	}

	buf = append(buf, b.data...)
	buf = append(buf, offsetsBuf...)
	buf = append(buf, numOfElements...)

	return buf
}

func (b *Block) Decode(buf []byte) {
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
	return NumOfElementsSize + len(b.data) + len(b.offsets)*2
}

func (b *Block) Empty() bool {
	return len(b.data) == 0
}

type BlockIterator struct {
	block *Block
	cur   int
}

func (bi *BlockIterator) CreateAndSeekToFirst(block *Block) {
	bi.block = block
	bi.cur = 0
}

// Returns first element that is greater than the key
func (bi *BlockIterator) CreateAndSeekToKey(block *Block, key string) {
	lo := 0
	hi := len(block.offsets) - 1

	for lo < hi {
		mid := (lo + hi) / 2
		if strings.Compare(block.getKeyFromIdx(mid), key) == -1 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}

	bi.cur = lo
	if lo == len(block.offsets)-1 {
		// we set bi.cur out of bounds, so the iterator is invalid
		bi.cur = len(block.offsets)
	}

	bi.block = block
}

func (bi *BlockIterator) Key() string {
	return bi.block.getKeyFromIdx(bi.cur)
}

func (bi *BlockIterator) Value() string {
	return bi.block.getValueFromIdx(bi.cur)
}

func (bi *BlockIterator) Next() {
	bi.cur++
}

func (bi *BlockIterator) IsValid() bool {
	return bi.cur < len(bi.block.offsets)
}

func (bi *Block) getKeyFromIdx(idx int) string {
	offset := bi.offsets[idx]
	keyLen := int(binary.BigEndian.Uint16(bi.data[offset : offset+2]))

	return string(bi.data[offset+2 : offset+2+keyLen])
}

func (bi *Block) getValueFromIdx(idx int) string {
	offset := bi.offsets[idx]
	keyLen := int(binary.BigEndian.Uint16(bi.data[offset : offset+2]))
	valueLen := int(binary.BigEndian.Uint16(bi.data[offset+2+keyLen : offset+2+keyLen+2]))

	return string(bi.data[offset+2+keyLen+2 : offset+2+keyLen+2+valueLen])
}
