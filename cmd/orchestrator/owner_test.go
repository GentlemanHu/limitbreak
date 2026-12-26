package main

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestWatchOwnerStopsWhenOwnerExits(t *testing.T) {
	start := time.Unix(1000, 0)
	var alive atomic.Bool
	alive.Store(true)
	probe := func(pid int) (time.Time, bool) {
		if pid != 42 || !alive.Load() {
			return time.Time{}, false
		}
		return start, true
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		watchOwner(ctx, 42, probe, 10*time.Millisecond, func() { cancel() })
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("watcher stopped while the owner was alive")
	case <-time.After(50 * time.Millisecond):
	}
	alive.Store(false)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("watcher did not notice the owner exit")
	}
	if ctx.Err() == nil {
		t.Fatal("owner exit did not cancel the daemon context")
	}
}

func TestWatchOwnerTreatsReusedPIDAsGone(t *testing.T) {
	first := time.Unix(1000, 0)
	var current atomic.Value
	current.Store(first)
	seen := make(chan struct{}, 1)
	probe := func(int) (time.Time, bool) {
		select {
		case seen <- struct{}{}:
		default:
		}
		return current.Load().(time.Time), true
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		watchOwner(ctx, 42, probe, 10*time.Millisecond, cancel)
		close(done)
	}()
	<-seen
	current.Store(time.Unix(2000, 0))
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("watcher kept a reused PID as owner")
	}
}

func TestWatchOwnerAlreadyGoneAndDisabled(t *testing.T) {
	called := 0
	watchOwner(context.Background(), 42, func(int) (time.Time, bool) { return time.Time{}, false }, time.Second, func() { called++ })
	if called != 1 {
		t.Fatalf("already-gone owner: calls=%d", called)
	}
	watchOwner(context.Background(), 0, func(int) (time.Time, bool) { called++; return time.Time{}, false }, time.Second, func() { called++ })
	if called != 1 {
		t.Fatalf("owner 0 must disable the watcher: calls=%d", called)
	}
}
