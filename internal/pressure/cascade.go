package pressure

import (
	"fmt"
	"sort"
)

type Edge struct {
	From      string  `json:"from"`
	To        string  `json:"to"`
	MinimumPa float64 `json:"minimum_pa"`
}

type Cascade struct {
	rooms map[string]float64
	edges []Edge
}

func NewCascade(targets map[string]float64, edges []Edge) (*Cascade, error) {
	if len(targets) < 2 {
		return nil, fmt.Errorf("pressure cascade needs at least two rooms")
	}
	copyTargets := make(map[string]float64, len(targets))
	for room, target := range targets {
		if room == "" {
			return nil, fmt.Errorf("pressure cascade contains an unnamed room")
		}
		copyTargets[room] = target
	}
	copyEdges := make([]Edge, len(edges))
	copy(copyEdges, edges)
	cascade := &Cascade{rooms: copyTargets, edges: copyEdges}
	if err := cascade.Validate(); err != nil {
		return nil, err
	}
	return cascade, nil
}

func (c *Cascade) Validate() error {
	for _, edge := range c.edges {
		from, fromOK := c.rooms[edge.From]
		to, toOK := c.rooms[edge.To]
		if !fromOK || !toOK {
			return fmt.Errorf("cascade edge %s to %s references unknown room", edge.From, edge.To)
		}
		if edge.MinimumPa <= 0 {
			return fmt.Errorf("cascade edge %s to %s has invalid minimum", edge.From, edge.To)
		}
		if from-to < edge.MinimumPa {
			return fmt.Errorf("cascade target %s to %s violates minimum gradient", edge.From, edge.To)
		}
	}
	return nil
}

func (c *Cascade) Violations(actual map[string]float64) []string {
	violations := make([]string, 0)
	for _, edge := range c.edges {
		from, fromOK := actual[edge.From]
		to, toOK := actual[edge.To]
		if !fromOK || !toOK {
			violations = append(violations, fmt.Sprintf("missing pressure for %s->%s", edge.From, edge.To))
			continue
		}
		if from-to < edge.MinimumPa {
			violations = append(violations, fmt.Sprintf("gradient %s->%s is %.2fPa", edge.From, edge.To, from-to))
		}
	}
	sort.Strings(violations)
	return violations
}

func (c *Cascade) Targets() map[string]float64 {
	result := make(map[string]float64, len(c.rooms))
	for room, target := range c.rooms {
		result[room] = target
	}
	return result
}

func (c *Cascade) Edges() []Edge {
	result := make([]Edge, len(c.edges))
	copy(result, c.edges)
	return result
}
