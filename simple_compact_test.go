package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSimpleLeveledCompact_Prepare_L0Triggered(t *testing.T) {
	slc := &SimpleLeveledCompact{level0Trigger: 4, sizeRatioTrigger: 200, maxLevels: 4}

	l0 := []int64{10, 11, 12, 13}
	levels := make([][]int64, slc.maxLevels)
	levels[0] = []int64{1, 2}

	taskAny := slc.Prepare(l0, levels)
	task, ok := taskAny.(SimpleLeveledCompactTask)
	require.True(t, ok)

	assert.True(t, task.l0triggered)
	assert.Equal(t, 0, task.destLevel)
	assert.Equal(t, l0, task.upperSsts)
	assert.Equal(t, levels[0], task.lowerSsts)
}

func TestSimpleLeveledCompact_Prepare_PrefersL0OverSizeRatio(t *testing.T) {
	slc := &SimpleLeveledCompact{level0Trigger: 2, sizeRatioTrigger: 200, maxLevels: 4}

	l0 := []int64{10, 11}
	levels := make([][]int64, slc.maxLevels)
	levels[0] = []int64{1, 2, 3, 4}
	levels[1] = []int64{5} // ratio=1/4=0.25 would trigger size-ratio if L0 didn't win

	taskAny := slc.Prepare(l0, levels)
	task := taskAny.(SimpleLeveledCompactTask)

	assert.True(t, task.l0triggered)
	assert.Equal(t, 0, task.destLevel)
	assert.Equal(t, l0, task.upperSsts)
	assert.Equal(t, levels[0], task.lowerSsts)
}

func TestSimpleLeveledCompact_Prepare_SizeRatioTriggered_Level1(t *testing.T) {
	slc := &SimpleLeveledCompact{level0Trigger: 10, sizeRatioTrigger: 200, maxLevels: 4}

	l0 := []int64{10} // below trigger
	levels := make([][]int64, slc.maxLevels)
	levels[0] = []int64{1, 2, 3, 4}
	levels[1] = []int64{5} // ratio=1/4=0.25 < 2.0
	levels[2] = []int64{6, 7, 8, 9, 10, 11, 12}

	taskAny := slc.Prepare(l0, levels)
	task := taskAny.(SimpleLeveledCompactTask)

	assert.False(t, task.l0triggered)
	assert.Equal(t, 1, task.destLevel)
	assert.Equal(t, levels[1], task.upperSsts)
	assert.Equal(t, levels[0], task.lowerSsts)
}

func TestSimpleLeveledCompact_Prepare_SizeRatioTriggered_FirstEligibleLevelWins(t *testing.T) {
	slc := &SimpleLeveledCompact{level0Trigger: 10, sizeRatioTrigger: 200, maxLevels: 4}

	levels := make([][]int64, slc.maxLevels)
	levels[0] = []int64{1}
	levels[1] = []int64{2, 3}       // ratio=2/1=2.0 (not < 2.0)
	levels[2] = []int64{4}          // ratio=1/2=0.5 (triggers)
	levels[3] = []int64{5, 6, 7, 8} // would not be reached

	taskAny := slc.Prepare(nil, levels)
	task := taskAny.(SimpleLeveledCompactTask)

	assert.False(t, task.l0triggered)
	assert.Equal(t, 2, task.destLevel)
	assert.Equal(t, levels[2], task.upperSsts)
	assert.Equal(t, levels[1], task.lowerSsts)
}

func TestSimpleLeveledCompact_Prepare_NoOpWhenNoTriggers(t *testing.T) {
	slc := &SimpleLeveledCompact{level0Trigger: 4, sizeRatioTrigger: 200, maxLevels: 4}

	l0 := []int64{10, 11, 12} // below trigger
	levels := make([][]int64, slc.maxLevels)
	levels[0] = []int64{1}
	levels[1] = []int64{2, 3, 4}                                                // ratio=3/1=3.0
	levels[2] = []int64{5, 6, 7, 8, 9, 10, 11}                                  // ratio=7/3=2.33
	levels[3] = []int64{12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25} // ratio=14/7=2.0

	taskAny := slc.Prepare(l0, levels)
	task, ok := taskAny.(SimpleLeveledCompactTask)
	require.True(t, ok)

	assert.False(t, task.l0triggered)
	assert.Equal(t, 0, task.destLevel)
	assert.Nil(t, task.upperSsts)
	assert.Nil(t, task.lowerSsts)
}
