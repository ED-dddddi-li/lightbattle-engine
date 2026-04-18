package systems

import (
	"math"

	"github.com/lightbattle/engine/server/components"
	"github.com/lightbattle/engine/server/ecs"
)

const (
	MapWidth  = 1200.0
	MapHeight = 800.0
	TankSpeed = 200.0 // pixels per second
)

// MovementSystem applies velocity to transform based on player input.
type MovementSystem struct{}

func (s *MovementSystem) Name() string  { return "movement" }
func (s *MovementSystem) Priority() int { return 10 }

func (s *MovementSystem) Update(world *ecs.World, dt float64) {
	// Process player-controlled entities.
	ids := world.Query(ecs.CTransform, ecs.CVelocity, ecs.CPlayerInput)
	for _, id := range ids {
		transform := world.GetComponent(id, ecs.CTransform).(*components.Transform)
		vel := world.GetComponent(id, ecs.CVelocity).(*components.Velocity)
		input := world.GetComponent(id, ecs.CPlayerInput).(*components.PlayerInput)

		// Check if player is dead.
		if hc := world.GetComponent(id, ecs.CHealth); hc != nil {
			h := hc.(*components.Health)
			if h.Dead {
				vel.VX = 0
				vel.VY = 0
				continue
			}
		}

		// Apply input to velocity.
		vel.VX = input.MoveX * vel.MaxSpeed
		vel.VY = input.MoveY * vel.MaxSpeed

		// Normalize diagonal movement.
		if vel.VX != 0 && vel.VY != 0 {
			factor := vel.MaxSpeed / math.Sqrt(vel.VX*vel.VX+vel.VY*vel.VY)
			vel.VX *= factor
			vel.VY *= factor
		}

		// Update rotation to aim direction.
		transform.Rotation = input.AimAngle

		// Apply velocity to position.
		transform.X += vel.VX * dt
		transform.Y += vel.VY * dt

		// Clamp to map bounds.
		hw, hh := transform.Width/2, transform.Height/2
		transform.X = math.Max(hw, math.Min(MapWidth-hw, transform.X))
		transform.Y = math.Max(hh, math.Min(MapHeight-hh, transform.Y))
	}

	// Process non-player entities (bullets, etc.) — they have velocity but no input.
	bulletIDs := world.Query(ecs.CTransform, ecs.CVelocity)
	for _, id := range bulletIDs {
		// Skip entities that have player input (handled above).
		if world.GetComponent(id, ecs.CPlayerInput) != nil {
			continue
		}
		transform := world.GetComponent(id, ecs.CTransform).(*components.Transform)
		vel := world.GetComponent(id, ecs.CVelocity).(*components.Velocity)

		transform.X += vel.VX * dt
		transform.Y += vel.VY * dt
	}
}
