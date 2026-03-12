package main

type CompactTask interface{}

type FullCompactTask struct {
	l0 []int64
	l1 []int64
}

// Full compact simply

type CompactStrategy interface {
	Prepare(l0 []int64, levels [][]int64) CompactTask
}

type FullCompact struct {
}

func (fc *FullCompact) Prepare(l0sstables []int64, levels [][]int64) CompactTask {
	if len(levels) > 0 {
		return FullCompactTask{
			l0: l0sstables,
			l1: levels[0],
		}
	}

	return FullCompactTask{
		l0: l0sstables,
		l1: make([]int64, 0),
	}
}

