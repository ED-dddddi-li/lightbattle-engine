package components

import "github.com/lightbattle/engine/server/ecs"

// PlayerInput stores the latest input commands from a client.
type PlayerInput struct {
	MoveX    float64 `json:"move_x"`    // -1 (left), 0, 1 (right)
	MoveY    float64 `json:"move_y"`    // -1 (up), 0, 1 (down)
	AimAngle float64 `json:"aim_angle"` // radians, mouse aim direction
	Shooting bool    `json:"shooting"`
	Seq      uint32  `json:"seq"` // input sequence number for reconciliation
}

func (p *PlayerInput) Type() ecs.ComponentType { return ecs.CPlayerInput }

func NewPlayerInput() *PlayerInput {
	return &PlayerInput{}
}
