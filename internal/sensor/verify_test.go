package sensor

import (
	"context"
	"io"
	"sync"
	"sync/atomic"
	"testing"
)

type observedConnection struct {
	closed atomic.Bool
}

func (c *observedConnection) Read(ctx context.Context) error {
	return io.ErrUnexpectedEOF
}

func (c *observedConnection) Close() error {
	c.closed.Store(true)
	return nil
}

type observedConnector struct {
	mu                sync.Mutex
	connections       []*observedConnection
	previousStillOpen bool
}

func (c *observedConnector) Connect(ctx context.Context) (Connection, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.connections) > 0 && !c.connections[len(c.connections)-1].closed.Load() {
		c.previousStillOpen = true
	}
	connection := &observedConnection{}
	c.connections = append(c.connections, connection)
	return connection, nil
}

func TestSensorReconnectClosesEachPreviousConnection(t *testing.T) {
	connector := &observedConnector{}
	coordinator, err := NewCoordinator(connector, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := coordinator.RunAttempts(context.Background(), 3); err == nil {
		t.Fatal("expected reconnect attempts to exhaust")
	}
	connector.mu.Lock()
	defer connector.mu.Unlock()
	if connector.previousStillOpen {
		t.Fatal("a replacement connection started before the previous connection closed")
	}
}
