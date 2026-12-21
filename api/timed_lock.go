package api

import (
	"context"
	"sync"
	"time"
)

// timedCommandTimeout bounds one timed-mode request, including the wait for
// a command already in progress. It stays below the HA client timeout (45 s).
const timedCommandTimeout = 40 * time.Second

// lockTimedCommand waits for the timed-mode lock instead of rejecting a
// concurrent request. A second tap on a slow switch then runs after the first
// command and sees the already-changed state (a verified no-op).
func lockTimedCommand(ctx context.Context, mu *sync.Mutex) error {
	for {
		if mu.TryLock() {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}
