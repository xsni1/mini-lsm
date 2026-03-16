package main

import "strings"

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
	// last block whose first key is smaller or equal than `key`
	// key: 'j'
	// [a - b] [c - e] [f - g] [h - k] [l - o]
	//	 	 	 	 	 	  ^
	lo := 0
	hi := len(sst.meta)
	for lo < hi {
		mid := (lo + hi) / 2
		if strings.Compare(sst.meta[mid].firstKey, key) <= 0 {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	blkIdx := max(lo-1, 0)

	block := NewBlock()
	block.Decode(sst.ReadBlockAtIdx(blkIdx))
	blockIter := &BlockIterator{}
	// If the key that we are looking for is greater than each block,
	// last blkIdx is going to be returned, however blockIter will be immediately incorrect
	blockIter.CreateAndSeekToKey(block, key)
	si.curBlockIterator = blockIter
	si.sst = sst
	si.curIdx = blkIdx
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
