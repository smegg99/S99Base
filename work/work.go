// work/work.go

// Package work runs a service's own goroutines until shutdown and delivers its newest state in order.
package work

import (
	"context"
	"sync"
)

// Group is the goroutines of one service. The zero value is ready to use.
type Group struct {
	// mu guards ctx, cancel and closed.
	mu     sync.Mutex
	ctx    context.Context
	cancel context.CancelFunc
	closed bool
	wg     sync.WaitGroup
}

// Begin ends the work when ctx ends. Work held before Begin keeps running until then.
func (g *Group) Begin(ctx context.Context) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.own()
	context.AfterFunc(ctx, g.cancel)
}

// Hold counts the caller as the service's work until it calls done. ok is false once the service stopped.
func (g *Group) Hold() (ctx context.Context, done func(), ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed {
		return nil, nil, false
	}
	g.own()
	g.wg.Add(1)
	return g.ctx, g.wg.Done, true
}

// The caller holds g.mu.
func (g *Group) own() {
	if g.ctx == nil {
		g.ctx, g.cancel = context.WithCancel(context.Background())
	}
}

// Run starts work on its own goroutine. It returns false, without starting it, once the service stopped.
func (g *Group) Run(work func(context.Context)) bool {
	ctx, done, ok := g.Hold()
	if !ok {
		return false
	}
	go func() {
		defer done()
		work(ctx)
	}()
	return true
}

// End cancels the work, refuses more, and waits for what runs.
func (g *Group) End() {
	g.mu.Lock()
	g.closed = true
	if g.cancel != nil {
		g.cancel()
	}
	g.mu.Unlock()
	g.wg.Wait()
}

// Telling delivers the newest state outside its owner's lock, one delivery at a time. The zero value works.
type Telling struct {
	busy bool
	told uint64
}

// Tell takes mu itself, only while newest runs. A call during another delivery leaves its state to that one.
func (t *Telling) Tell(mu *sync.Mutex, newest func() (uint64, func())) {
	mu.Lock()
	if t.busy {
		mu.Unlock()
		return
	}
	t.busy = true
	for {
		revision, deliver := newest()
		if revision == t.told {
			break
		}
		t.told = revision
		mu.Unlock()
		deliver()
		mu.Lock()
	}
	t.busy = false
	mu.Unlock()
}
