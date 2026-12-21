package api

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestLockTimedCommandWaitsForRunningCommand(t *testing.T) {
	var mu sync.Mutex
	mu.Lock()
	go func() { time.Sleep(200 * time.Millisecond); mu.Unlock() }()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := lockTimedCommand(ctx, &mu); err != nil {
		t.Fatalf("expected to acquire the lock after the running command, got %v", err)
	}
	mu.Unlock()
}

func TestLockTimedCommandGivesUpOnDeadline(t *testing.T) {
	var mu sync.Mutex
	mu.Lock()
	defer mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	if err := lockTimedCommand(ctx, &mu); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline error, got %v", err)
	}
}
