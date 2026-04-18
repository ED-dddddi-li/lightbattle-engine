package components

import "github.com/lightbattle/engine/server/ecs"

// ColliderType determines collision behavior.
type ColliderType int

const (
	ColliderStatic  ColliderType = iota // walls, obstacles
	ColliderDynamic                     // tanks
	ColliderTrigger                     // bullets (triggers events, no physics push)
)

// Collider is an AABB (axis-aligned bounding box) collider.
type Collider struct {
	CType  ColliderType `json:"ctype"`
	Layer  string       `json:"layer"`  // collision layer: "tank", "bullet", "wall"
	Width  float64      `json:"width"`
	Height float64      `json:"height"`
}

func (c *Collider) Type() ecs.ComponentType { return ecs.CCollider }

func NewCollider(ct ColliderType, layer string, w, h float64) *Collider {
	return &Collider{CType: ct, Layer: layer, Width: w, Height: h}
}

// AABB returns min/max coordinates given a center position.
func (c *Collider) AABB(cx, cy float64) (minX, minY, maxX, maxY float64) {
	hw, hh := c.Width/2, c.Height/2
	return cx - hw, cy - hh, cx + hw, cy + hh
}
