package main

import (
	"context"
	"time"
)

// ownerProbe reports whether pid exists and when that process started.
type ownerProbe func(pid int) (start time.Time, ok bool)

// watchOwner ends the daemon when the app process that launched it is gone.
// The app normally terminates its child on quit, but a killed or crashed app
// (or a dead WindowServer session) skips that path and leaves the daemon
// holding the database lock, so the next app launch cannot start its own.
// A reused PID has a different start time and is not treated as the owner.
func watchOwner(ctx context.Context, pid int, probe ownerProbe, interval time.Duration, gone func()) {
	if pid <= 0 || probe == nil || gone == nil {
		return
	}
	start, ok := probe(pid)
	if !ok {
		gone()
		return
	}
	if interval <= 0 {
		interval = time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now, ok := probe(pid)
			if !ok || !now.Equal(start) {
				gone()
				return
			}
		}
	}
}
