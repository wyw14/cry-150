package permit

import (
	"fmt"
	"sort"
	"sync"
)

type Builder struct {
	mu        sync.RWMutex
	templates map[string][]string
}

func NewBuilder() *Builder {
	return &Builder{templates: make(map[string][]string)}
}

func (b *Builder) Register(zoneID string, prerequisites []string) error {
	if zoneID == "" || len(prerequisites) == 0 {
		return fmt.Errorf("permit template identity is incomplete")
	}
	copyPrerequisites := make([]string, len(prerequisites))
	copy(copyPrerequisites, prerequisites)
	b.mu.Lock()
	b.templates[zoneID] = copyPrerequisites
	b.mu.Unlock()
	return nil
}

func (b *Builder) Build(zoneID string, dynamic ...string) ([]string, error) {
	b.mu.RLock()
	template, ok := b.templates[zoneID]
	b.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("zone %s has no permit template", zoneID)
	}
	conditions := make([]string, len(template), len(template)+len(dynamic))
	copy(conditions, template)
	conditions = append(conditions, dynamic...)
	sort.Strings(conditions)
	return conditions, nil
}

func (b *Builder) Template(zoneID string) []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	template := b.templates[zoneID]
	result := make([]string, len(template))
	copy(result, template)
	return result
}

func (b *Builder) Zones() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	result := make([]string, 0, len(b.templates))
	for zoneID := range b.templates {
		result = append(result, zoneID)
	}
	sort.Strings(result)
	return result
}
