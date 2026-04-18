package components

import "github.com/lightbattle/engine/server/ecs"

// Transform holds position and rotation.
type Transform struct {
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Rotation float64 `json:"rotation"` // radians
	Width    float64 `json:"width"`
	Height   float64 `json:"height"`
}

func (t *Transform) Type() ecs.ComponentType { return ecs.CTransform }

func NewTransform(x, y, w, h float64) *Transform {
	return &Transform{X: x, Y: y, Width: w, Height: h}
}
