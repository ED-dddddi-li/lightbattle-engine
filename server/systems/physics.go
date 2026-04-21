package systems

import (
	"math"

	"github.com/lightbattle/engine/server/components"
	"github.com/lightbattle/engine/server/ecs"
)

// PhysicsSystem resolves solid-body overlaps after collision detection.
// It pushes dynamic entities (tanks) out of static (walls) and other
// dynamic entities so that nothing clips through geometry.
//
// Priority 21 — runs right after CollisionSystem (20) and before
// CombatSystem (25).
type PhysicsSystem struct{}

func (s *PhysicsSystem) Name() string  { return "physics" }
func (s *PhysicsSystem) Priority() int { return 21 }

func (s *PhysicsSystem) Update(world *ecs.World, dt float64) {
	for _, evt := range world.Events {
		if evt.Type != "collision" {
			continue
		}

		idA := evt.Payload["entity_a"].(ecs.EntityID)
		idB := evt.Payload["entity_b"].(ecs.EntityID)
		layerA := evt.Payload["layer_a"].(string)
		layerB := evt.Payload["layer_b"].(string)

		// --- Tank vs Wall ---
		if layerA == "tank" && layerB == "wall" {
			resolveTankWall(world, idA, idB)
		} else if layerA == "wall" && layerB == "tank" {
			resolveTankWall(world, idB, idA)
		}

		// --- Tank vs Tank ---
		if layerA == "tank" && layerB == "tank" {
			resolveTankTank(world, idA, idB)
		}
	}
}

// resolveTankWall pushes the tank out of the wall along the axis of
// minimum penetration (shortest escape vector).
func resolveTankWall(world *ecs.World, tankID, wallID ecs.EntityID) {
	tTank := world.GetComponent(tankID, ecs.CTransform)
	cTank := world.GetComponent(tankID, ecs.CCollider)
	tWall := world.GetComponent(wallID, ecs.CTransform)
	cWall := world.GetComponent(wallID, ecs.CCollider)
	if tTank == nil || cTank == nil || tWall == nil || cWall == nil {
		return
	}

	tt := tTank.(*components.Transform)
	ct := cTank.(*components.Collider)
	tw := tWall.(*components.Transform)
	cw := cWall.(*components.Collider)

	minAX, minAY, maxAX, maxAY := ct.AABB(tt.X, tt.Y)
	minBX, minBY, maxBX, maxBY := cw.AABB(tw.X, tw.Y)

	// AABB overlap test (should be true since collision was reported).
	if minAX >= maxBX || maxAX <= minBX || minAY >= maxBY || maxAY <= minBY {
		return
	}

	// Compute penetration depth on each axis.
	overlapLeft := maxAX - minBX
	overlapRight := maxBX - minAX
	overlapTop := maxAY - minBY
	overlapBottom := maxBY - minAY

	// Find smallest overlap → push direction.
	minOverlap := overlapLeft
	pushX, pushY := -overlapLeft, 0.0

	if overlapRight < minOverlap {
		minOverlap = overlapRight
		pushX, pushY = overlapRight, 0.0
	}
	if overlapTop < minOverlap {
		minOverlap = overlapTop
		pushX, pushY = 0.0, -overlapTop
	}
	if overlapBottom < minOverlap {
		pushX, pushY = 0.0, overlapBottom
	}

	tt.X += pushX
	tt.Y += pushY
}

// resolveTankTank pushes both tanks apart equally.
func resolveTankTank(world *ecs.World, idA, idB ecs.EntityID) {
	tA := world.GetComponent(idA, ecs.CTransform)
	cA := world.GetComponent(idA, ecs.CCollider)
	tB := world.GetComponent(idB, ecs.CTransform)
	cB := world.GetComponent(idB, ecs.CCollider)
	if tA == nil || cA == nil || tB == nil || cB == nil {
		return
	}

	ttA := tA.(*components.Transform)
	ctA := cA.(*components.Collider)
	ttB := tB.(*components.Transform)
	ctB := cB.(*components.Collider)

	minAX, minAY, maxAX, maxAY := ctA.AABB(ttA.X, ttA.Y)
	minBX, minBY, maxBX, maxBY := ctB.AABB(ttB.X, ttB.Y)

	if minAX >= maxBX || maxAX <= minBX || minAY >= maxBY || maxAY <= minBY {
		return
	}

	overlapLeft := maxAX - minBX
	overlapRight := maxBX - minAX
	overlapTop := maxAY - minBY
	overlapBottom := maxBY - minAY

	minOverlap := overlapLeft
	pushX, pushY := -overlapLeft, 0.0

	if overlapRight < minOverlap {
		minOverlap = overlapRight
		pushX, pushY = overlapRight, 0.0
	}
	if overlapTop < minOverlap {
		minOverlap = overlapTop
		pushX, pushY = 0.0, -overlapTop
	}
	if overlapBottom < minOverlap {
		pushX, pushY = 0.0, overlapBottom
	}

	// Push both apart equally (half each).
	half := 0.5
	ttA.X += pushX * half
	ttA.Y += pushY * half
	ttB.X -= pushX * half
	ttB.Y -= pushY * half

	// Clamp to map bounds.
	clampToMap(ttA)
	clampToMap(ttB)
}

func clampToMap(t *components.Transform) {
	hw, hh := t.Width/2, t.Height/2
	t.X = math.Max(hw, math.Min(MapWidth-hw, t.X))
	t.Y = math.Max(hh, math.Min(MapHeight-hh, t.Y))
}
