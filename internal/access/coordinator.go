package access

import (
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-150/internal/model"
)

type PermitChecker interface {
	AllowAccess(string, uint64) error
}

type Coordinator struct {
	mu      sync.Mutex
	permits PermitChecker
	results map[string]model.AccessResult
	now     func() time.Time
}

func NewCoordinator(permits PermitChecker, now func() time.Time) *Coordinator {
	if now == nil {
		now = time.Now
	}
	return &Coordinator{permits: permits, results: make(map[string]model.AccessResult), now: now}
}

func (c *Coordinator) Lookup(zoneID string, generation uint64, requestKey string) (model.AccessResult, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	result, ok := c.results[c.cacheKey(zoneID, generation, requestKey)]
	return result, ok
}

func (c *Coordinator) Authorize(zoneID string, generation uint64, requestKey string) error {
	if zoneID == "" || requestKey == "" || generation == 0 {
		return fmt.Errorf("access request identity is incomplete")
	}
	if c.permits == nil {
		return fmt.Errorf("access permit evaluator is unavailable")
	}
	return c.permits.AllowAccess(zoneID, generation)
}

func (c *Coordinator) Store(result model.AccessResult, requestKey string) error {
	if result.ZoneID == "" || result.Generation == 0 || requestKey == "" {
		return fmt.Errorf("access result identity is incomplete")
	}
	if result.Completed.IsZero() {
		result.Completed = c.now().UTC()
	}
	c.mu.Lock()
	c.results[c.cacheKey(result.ZoneID, result.Generation, requestKey)] = result
	c.mu.Unlock()
	return nil
}

func (c *Coordinator) Invalidate(zoneID string, generation uint64) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	removed := 0
	prefix := fmt.Sprintf("%s:%d:", zoneID, generation)
	for key := range c.results {
		if len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			delete(c.results, key)
			removed++
		}
	}
	return removed
}

func (c *Coordinator) cacheKey(zoneID string, generation uint64, requestKey string) string {
	return fmt.Sprintf("%s:%d:%s", zoneID, generation, requestKey)
}
