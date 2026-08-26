package sensor

import (
	"context"
	"fmt"
	"io"
	"time"
)

type Connection interface {
	Read(context.Context) error
	Close() error
}

type Connector interface {
	Connect(context.Context) (Connection, error)
}

type Coordinator struct {
	connector Connector
	now       func() time.Time
	backoff   time.Duration
}

func NewCoordinator(connector Connector, backoff time.Duration, now func() time.Time) (*Coordinator, error) {
	if connector == nil {
		return nil, fmt.Errorf("sensor connector is required")
	}
	if backoff < 0 {
		return nil, fmt.Errorf("sensor reconnect backoff is invalid")
	}
	if now == nil {
		now = time.Now
	}
	return &Coordinator{connector: connector, backoff: backoff, now: now}, nil
}

func (c *Coordinator) RunAttempts(ctx context.Context, attempts int) error {
	if attempts < 1 {
		return fmt.Errorf("sensor attempts must be positive")
	}
	var last error
	for attempt := 0; attempt < attempts; attempt++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		// Run each attempt in its own scope so the connection is closed as
		// soon as the attempt ends, not deferred until the whole reconnect
		// loop returns. Otherwise every dropped/reconnected connection
		// leaks its file descriptor, eventually causing "too many open
		// files" across the gateway receive loop.
		last = c.runAttempt(ctx)

		if last == nil {
			return nil
		}
		if attempt+1 < attempts && c.backoff > 0 {
			timer := time.NewTimer(c.backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	return fmt.Errorf("sensor receiver exhausted %d attempts: %w", attempts, last)
}

// runAttempt performs a single connect/read cycle and guarantees the
// connection is released before returning, independent of how RunAttempts
// iterates. A nil error signals a successful read and a non-nil error
// carries the connect, read, or EOF result for the caller to report.
func (c *Coordinator) runAttempt(ctx context.Context) error {
	connection, err := c.connector.Connect(ctx)
	if err != nil {
		return fmt.Errorf("connect sensor gateway: %w", err)
	}
	// Close runs the moment this attempt ends; it cannot be deferred to
	// RunAttempts because a defer there only fires once the whole loop
	// returns, leaking one fd per reconnect until exhaustion.
	defer connection.Close()

	readErr := connection.Read(ctx)
	if readErr == nil {
		return nil
	}
	if readErr != io.EOF {
		return fmt.Errorf("read sensor gateway: %w", readErr)
	}
	return readErr
}

func (c *Coordinator) ObservedAt() time.Time {
	return c.now().UTC()
}
