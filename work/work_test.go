// work/work_test.go

package work

import (
	"context"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
)

func TestWorkHeldBeforeStartupSurvivesIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var work Group
		early, done, ok := work.Hold()
		if !ok {
			t.Fatal("hold refused before the service started")
		}
		defer done()
		startup, stop := context.WithCancel(t.Context())
		work.Begin(startup)
		synctest.Wait()
		if early.Err() != nil {
			t.Fatal("starting the service cancelled work held before it")
		}
		later, laterDone, ok := work.Hold()
		if !ok {
			t.Fatal("hold refused after the service started")
		}
		defer laterDone()
		stop()
		synctest.Wait()
		if early.Err() == nil || later.Err() == nil {
			t.Error("the end of the startup context left work running")
		}
	})
}

func TestEndCancelsTheWorkWaitsForItAndRefusesMore(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var work Group
		finished := false
		if !work.Run(func(ctx context.Context) {
			<-ctx.Done()
			finished = true
		}) {
			t.Fatal("run refused before the service stopped")
		}
		work.End()
		if !finished {
			t.Error("End returned while work still ran")
		}
		if work.Run(func(context.Context) {}) {
			t.Error("work started after the service stopped")
		}
		work.End()
	})
}

func TestTellDeliversOneAtATimeAndEndsWithTheNewest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var (
			telling  Telling
			mu       sync.Mutex
			revision uint64
			told     []uint64
		)
		first := make(chan struct{})
		newest := func() (uint64, func()) {
			at := revision
			return at, func() {
				told = append(told, at)
				if at == 1 {
					<-first
				}
			}
		}
		change := func() {
			mu.Lock()
			revision++
			mu.Unlock()
			telling.Tell(&mu, newest)
		}
		go change()
		synctest.Wait()
		change()
		change()
		close(first)
		synctest.Wait()
		if want := []uint64{1, 3}; !slices.Equal(told, want) {
			t.Errorf("told %v, want %v: the state from during a delivery once, as its newest", told, want)
		}
	})
}
