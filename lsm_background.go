package main

import (
	"context"
	"time"
)

func (l *LSM) runFlusherThread(ctx context.Context) {
	go func() {
		timer := time.NewTicker(50 * time.Millisecond)
		defer timer.Stop()

		for {
			select {
			case <-timer.C:
				l.TryFlushOldestMemtable()
			case <-ctx.Done():
				return
			}
		}

	}()
}

func (l *LSM) runCompactThread(ctx context.Context) {
	go func() {
		timer := time.NewTicker(6000 * time.Millisecond)
		defer timer.Stop()

		for {
			select {
			case <-timer.C:
				l.TryCompact()
			case <-ctx.Done():
				return
			}
		}
	}()
}
