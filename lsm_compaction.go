package main

import (
	"fmt"
	"os"
)

func (l *LSM) TryCompact() {
	l.memtablesMu.Lock()
	defer l.memtablesMu.Unlock()

	task := l.compactionStrategy.Prepare(l.l0sstables, l.levels)

	// locks
	// TODO: new iterator for l1 (and beyond) sstables, as they are already sorted and not overlapping
	iter, ok := l.compactionIterator(task)
	if !ok || !iter.IsValid() {
		return
	}

	newSsts, newSstIDs := l.buildSSTsFromIterator(iter)
	l.syncDir()

	// =======
	// after having ssts we have to apply them
	// check if correct order is kept

	l.stateMu.Lock()
	defer l.stateMu.Unlock()

	switch task := task.(type) {
	case FullCompactTask:
		l.applyFullCompaction(newSsts, newSstIDs)
	case SimpleLeveledCompactTask:
		l.applySimpleLeveledCompaction(task, newSsts, newSstIDs)
	}
}

func (l *LSM) compactionIterator(task CompactTask) (Iterator, bool) {
	switch task := task.(type) {
	case SimpleLeveledCompactTask:
		// ulgy check but whatever
		if task.destLevel == 0 && len(task.lowerSsts) == 0 && len(task.upperSsts) == 0 {
			fmt.Println("nothing to compact")
			return nil, false
		}

		lowerSstsIter := l.sstIterators(task.lowerSsts)
		upperSstsIter := l.sstIterators(task.upperSsts)

		if task.l0triggered {
			return NewTwoMergeIterator(
				NewMergeIterator(upperSstsIter...),
				NewMergeIterator(lowerSstsIter...),
			), true
		}

		return NewTwoMergeIterator(
			NewMergeIterator(lowerSstsIter...),
			NewMergeIterator(upperSstsIter...),
		), true

	case FullCompactTask:
		if len(task.l0) == 0 {
			fmt.Println("nothing to compact")
			return nil, false
		}

		return NewTwoMergeIterator(
			NewMergeIterator(l.sstIterators(task.l0)...),
			NewMergeIterator(l.sstIterators(task.l1)...),
		), true
	}

	return nil, false
}

func (l *LSM) sstIterators(sstIDs []int64) []Iterator {
	iters := []Iterator{}
	for i := len(sstIDs) - 1; i >= 0; i-- {
		iter := &SSTIterator{}
		iter.CreateAndSeekToFirst(l.sstables[sstIDs[i]])
		iters = append(iters, iter)
	}
	return iters
}

func (l *LSM) buildSSTsFromIterator(iter Iterator) ([]*SST, []int64) {
	newSsts := []*SST{}
	newSstIDs := []int64{}
	builder := NewSSTBuilder()

	flushBuilder := func() {
		sstID := l.memtableId.Add(1)
		builder.FinishCurrentBlock()
		sst := builder.Build(fmt.Sprintf(l.memtablesPath, sstID), sstID)
		newSsts = append(newSsts, sst)
		newSstIDs = append(newSstIDs, sst.id)
	}

	for iter.IsValid() {
		builder.Add(iter.Key(), iter.Value())
		if builder.Size() > l.memtableSizeLimit {
			flushBuilder()
			builder = NewSSTBuilder()
		}

		iter.Next()
	}

	if !builder.curBlock.Empty() {
		flushBuilder()
	}

	return newSsts, newSstIDs
}

func (l *LSM) applyFullCompaction(newSsts []*SST, newSstIDs []int64) {
	removedSstIDs := []int64{}
	removedSstPaths := []string{}
	for _, v := range l.sstables {
		removedSstIDs = append(removedSstIDs, v.id)
		removedSstPaths = append(removedSstPaths, v.file.Name())
	}

	// TODO check if it is okay to clean map and slices this way
	l.sstables = map[int64]*SST{}
	l1 := l.registerNewSSTs(newSsts)

	l.l0sstables = []int64{}
	l.levels = [][]int64{}

	l.levels = append(l.levels, l1)
	l.addManifestRecord(ManifestCompactionEvent, ManifestCompaction{
		NewSSTs:     newSstIDs,
		RemovedSSTs: removedSstIDs,
		L0:          cloneSSTIDs(l.l0sstables),
		Levels:      cloneLevels(l.levels),
	})
	l.removeSSTFiles(removedSstPaths)
}

func (l *LSM) applySimpleLeveledCompaction(task SimpleLeveledCompactTask, newSsts []*SST, newSstIDs []int64) {
	removedSstIDs := []int64{}
	removedSstPaths := []string{}

	l.removeSSTs(task.lowerSsts, &removedSstIDs, &removedSstPaths)
	l.removeSSTs(task.upperSsts, &removedSstIDs, &removedSstPaths)

	if task.l0triggered {
		l.l0sstables = []int64{}
		l.levels[task.destLevel] = []int64{}
	} else {
		l.levels[task.destLevel-1] = []int64{}
		l.levels[task.destLevel] = []int64{}
	}

	l.levels[task.destLevel] = l.registerNewSSTs(newSsts)
	l.addManifestRecord(ManifestCompactionEvent, ManifestCompaction{
		NewSSTs:     newSstIDs,
		RemovedSSTs: removedSstIDs,
		L0:          cloneSSTIDs(l.l0sstables),
		Levels:      cloneLevels(l.levels),
	})
	l.removeSSTFiles(removedSstPaths)
}

func (l *LSM) registerNewSSTs(ssts []*SST) []int64 {
	ids := []int64{}
	for _, sst := range ssts {
		ids = append(ids, sst.id)
		l.sstables[sst.id] = sst
	}
	return ids
}

func (l *LSM) removeSSTs(sstIDs []int64, removedSstIDs *[]int64, removedSstPaths *[]string) {
	for _, id := range sstIDs {
		*removedSstIDs = append(*removedSstIDs, id)
		*removedSstPaths = append(*removedSstPaths, l.sstables[id].file.Name())
		delete(l.sstables, id)
	}
}

func (l *LSM) removeSSTFiles(paths []string) {
	for _, path := range paths {
		// unlink syscall is called underneath, linux does not remove the file until
		// no handles are being held to it.
		if err := os.Remove(path); err != nil {
			panic("failed to remove old sst file: " + err.Error())
		}
	}
	if len(paths) > 0 {
		l.syncDir()
	}
}
