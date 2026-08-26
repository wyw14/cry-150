package pressure

import (
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-150/internal/model"
)

type ControllerConfig struct {
	Proportional float64
	Integral     float64
	Minimum      float64
	Maximum      float64
	IntegralMin  float64
	IntegralMax  float64
}

type Controller struct {
	mu       sync.Mutex
	config   ControllerConfig
	integral float64
	last     model.ControlResult
	now      func() time.Time
}

func NewController(config ControllerConfig, now func() time.Time) (*Controller, error) {
	if config.Proportional <= 0 || config.Integral < 0 {
		return nil, fmt.Errorf("controller gains are invalid")
	}
	if config.Minimum >= config.Maximum {
		return nil, fmt.Errorf("controller output range is invalid")
	}
	if config.IntegralMin >= config.IntegralMax {
		return nil, fmt.Errorf("controller integral range is invalid")
	}
	if now == nil {
		now = time.Now
	}
	return &Controller{config: config, now: now}, nil
}

func (c *Controller) Step(zoneID string, target, actual, currentOutput, dt float64) model.ControlResult {
	c.mu.Lock()
	defer c.mu.Unlock()
	if dt <= 0 {
		dt = 1
	}
	errorValue := target - actual
	candidateIntegral := clamp(c.integral+errorValue*dt, c.config.IntegralMin, c.config.IntegralMax)
	candidate := currentOutput + c.config.Proportional*errorValue + c.config.Integral*candidateIntegral
	output := clamp(candidate, c.config.Minimum, c.config.Maximum)
	saturatedHigh := output >= c.config.Maximum && errorValue > 0
	saturatedLow := output <= c.config.Minimum && errorValue < 0
	if !saturatedHigh && !saturatedLow {
		c.integral = candidateIntegral
	}
	result := model.ControlResult{
		ZoneID:         zoneID,
		Revision:       uuid.NewString(),
		SupplyPercent:  clamp(100-output, 0, 100),
		ExhaustPercent: output,
		PressurePa:     actual,
		Saturated:      output == c.config.Minimum || output == c.config.Maximum,
		AppliedAt:      c.now().UTC(),
	}
	c.last = result
	return result
}

func (c *Controller) Integral() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.integral
}

func (c *Controller) Last() model.ControlResult {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.last
}

func (c *Controller) Reset(actualOutput float64) {
	c.mu.Lock()
	c.integral = 0
	c.last.ExhaustPercent = clamp(actualOutput, c.config.Minimum, c.config.Maximum)
	c.mu.Unlock()
}

func clamp(value, minimum, maximum float64) float64 {
	return math.Max(minimum, math.Min(maximum, value))
}
