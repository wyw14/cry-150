package sensor

import (
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"
)

// countingConnector hands out distinct connections and tracks how many are
// open at any instant. If the old `defer connection.Close()`-in-a-loop bug
// returns, every connection stays open until RunAttempts returns and openMax
// climbs to `attempts`.
type countingConnector struct {
	mu       sync.Mutex
	openNow  int
	openMax  int
	created  int
	readFunc func() error
}

func (c *countingConnector) Connect(context.Context) (Connection, error) {
	c.mu.Lock()
	c.created++
	c.openNow++
	if c.openNow > c.openMax {
		c.openMax = c.openNow
	}
	c.mu.Unlock()
	return &trackedConn{parent: c}, nil
}

type trackedConn struct {
	parent *countingConnector

	closeMu sync.Mutex
	closed  bool
}

func (t *trackedConn) Read(context.Context) error {
	// Simulate the pressure gateway dropping mid-receive so the coordinator
	// moves on to the next reconnect attempt.
	t.parent.mu.Lock()
	f := t.parent.readFunc
	t.parent.mu.Unlock()
	if f != nil {
		return f()
	}
	return io.EOF
}

func (t *trackedConn) Close() error {
	t.closeMu.Lock()
	defer t.closeMu.Unlock()
	if t.closed {
		return nil
	}
	t.closed = true
	t.parent.mu.Lock()
	t.parent.openNow--
	t.parent.mu.Unlock()
	return nil
}

// TestRunAttemptsReleasesConnectionPerAttempt is the regression test for the
// "too many open files" leak: the gateway drops every attempt, forcing many
// reconnects. Each old connection must be closed before the next is opened,
// so openMax must stay at 1 regardless of how many attempts run.
func TestRunAttemptsReleasesConnectionPerAttempt(t *testing.T) {
	const attempts = 50
	conn := &countingConnector{}
	coord, err := NewCoordinator(conn, 0, time.Now)
	if err != nil {
		t.Fatalf("new coordinator: %v", err)
	}

	err = coord.RunAttempts(context.Background(), attempts)
	if err == nil {
		t.Fatalf("expected exhaustion error, got nil")
	}

	conn.mu.Lock()
	openMax := conn.openMax
	openNow := conn.openNow
	created := conn.created
	conn.mu.Unlock()

	if created != attempts {
		t.Fatalf("created connections = %d, want %d", created, attempts)
	}
	if openMax != 1 {
		t.Fatalf("peak open connections = %d, want 1 (one fd leaked per reconnect)", openMax)
	}
	if openNow != 0 {
		t.Fatalf("open connections after RunAttempts = %d, want 0 (all fds released)", openNow)
	}
}

// TestRunAttemptsClosesConnectionOnReadError ensures a non-EOF read error
// still releases the fd before the next attempt.
func TestRunAttemptsClosesConnectionOnReadError(t *testing.T) {
	sentinel := errors.New("gateway read failure")
	conn := &countingConnector{
		readFunc: func() error { return sentinel },
	}
	coord, err := NewCoordinator(conn, 0, time.Now)
	if err != nil {
		t.Fatalf("new coordinator: %v", err)
	}

	_ = coord.RunAttempts(context.Background(), 3)

	conn.mu.Lock()
	openNow := conn.openNow
	openMax := conn.openMax
	conn.mu.Unlock()

	if openNow != 0 {
		t.Fatalf("open connections after RunAttempts = %d, want 0", openNow)
	}
	if openMax != 1 {
		t.Fatalf("peak open connections = %d, want 1", openMax)
	}
}

// TestRunAttemptsClosesConnectionOnContextCancel ensures the context-cancel
// path does not strand an open connection either.
func TestRunAttemptsClosesConnectionOnContextCancel(t *testing.T) {
	conn := &countingConnector{}
	coord, err := NewCoordinator(conn, 0, time.Now)
	if err != nil {
		t.Fatalf("new coordinator: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel up front so the attempt path bails immediately

	_ = coord.RunAttempts(ctx, 5)

	conn.mu.Lock()
	openNow := conn.openNow
	conn.mu.Unlock()

	if openNow != 0 {
		t.Fatalf("open connections after cancelled RunAttempts = %d, want 0", openNow)
	}
}
