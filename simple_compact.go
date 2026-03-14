package main

type SimpleLeveledCompact struct {
	level0Trigger    int
	sizeRatioTrigger int
	maxLevels        int
}

type SimpleLeveledCompactTask struct {
	// Not sure if we have to work on IDs rather than simply levels?
	upperSsts   []int64
	lowerSsts   []int64
	destLevel   int
	l0triggered bool
}

func (slc *SimpleLeveledCompact) Prepare(l0sstables []int64, levels [][]int64) CompactTask {
	if len(l0sstables) >= slc.level0Trigger {
		return SimpleLeveledCompactTask{
			upperSsts:   l0sstables,
			lowerSsts:   levels[0],
			destLevel:   0,
			l0triggered: true,
		}
	}

	for i := 1; i < slc.maxLevels; i++ {
		sizeRatio := float64(len(levels[i])) / float64(len(levels[i-1]))
		if sizeRatio < (float64(slc.sizeRatioTrigger) / 100) {
			return SimpleLeveledCompactTask{
				upperSsts:   levels[i],
				lowerSsts:   levels[i-1],
				destLevel:   i,
				l0triggered: false,
			}
		}
	}

	return SimpleLeveledCompactTask{}
}

// Prepare musi zwrocic levele ktore chcmemy zmergowac

//
// Potem po Prepare() robimy iteratory ze zwroconych poziomow
// Powinnismy tez teoretycznie inaczej obsluzyc l0 - mergeiteratorem (ale u mnie nie ma concatiteratora i tak)

// a potem z iteratora robimy nowe sst
