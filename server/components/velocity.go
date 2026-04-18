package components

import "github.com/lightbattle/engine/server/ecs"

// Velocity holds linear and angular velocity.
type Velocity struct {
	VX       float64 `json:"vx"`
	VY       float64 `json:"vy"`
	MaxSpeed float64 `json:"max_speed"`
}

func (v *Velocity) Type() ecs.ComponentType { return ecs.CVelocity }

func NewVelocity(maxSpeed float64) *Velocity {
	return &Velocity{MaxSpeed: maxSpeed}
}
