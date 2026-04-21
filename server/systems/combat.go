package systems

import (
	"math"

	"github.com/lightbattle/engine/server/components"
	"github.com/lightbattle/engine/server/ecs"
)

// CombatSystem handles shooting and damage from collision events.
type CombatSystem struct{}

func (s *CombatSystem) Name() string  { return "combat" }
func (s *CombatSystem) Priority() int { return 25 }

func (s *CombatSystem) Update(world *ecs.World, dt float64) {
	// Handle weapon cooldowns and shooting.
	ids := world.Query(ecs.CWeapon, ecs.CPlayerInput, ecs.CTransform)
	for _, id := range ids {
		weapon := world.GetComponent(id, ecs.CWeapon).(*components.Weapon)
		input := world.GetComponent(id, ecs.CPlayerInput).(*components.PlayerInput)
		transform := world.GetComponent(id, ecs.CTransform).(*components.Transform)

		weapon.Tick(dt)

		// Check if dead.
		if hc := world.GetComponent(id, ecs.CHealth); hc != nil {
			if hc.(*components.Health).Dead {
				continue
			}
		}

		if input.Shooting && weapon.CanFire() {
			weapon.Fire()
			spawnBullet(world, id, transform, input.AimAngle, weapon)
		}
	}

	// Process collision events — bullet hits.
	for _, evt := range world.Events {
		if evt.Type != "collision" {
			continue
		}

		idA := evt.Payload["entity_a"].(ecs.EntityID)
		idB := evt.Payload["entity_b"].(ecs.EntityID)
		layerA := evt.Payload["layer_a"].(string)
		layerB := evt.Payload["layer_b"].(string)

		var bulletID, targetID ecs.EntityID
		if layerA == "bullet" && layerB == "tank" {
			bulletID, targetID = idA, idB
		} else if layerA == "tank" && layerB == "bullet" {
			bulletID, targetID = idB, idA
		} else if layerA == "bullet" && layerB == "wall" {
			// Bullet hits wall — destroy bullet.
			if e := world.GetEntity(idA); e != nil {
				e.Alive = false
			}
			continue
		} else if layerA == "wall" && layerB == "bullet" {
			if e := world.GetEntity(idB); e != nil {
				e.Alive = false
			}
			continue
		} else {
			continue
		}

		// Get bullet entity to find owner.
		bulletEntity := world.GetEntity(bulletID)
		if bulletEntity == nil || !bulletEntity.Alive {
			continue
		}

		// Check target health.
		hc := world.GetComponent(targetID, ecs.CHealth)
		if hc == nil {
			continue
		}
		health := hc.(*components.Health)
		if health.Dead {
			continue
		}

		// Apply damage from bullet's weapon stats.
		dmg := 10
		if d, ok := bulletEntity.GetMeta("damage"); ok {
			dmg = d.(int)
		}
		health.TakeDamage(dmg)

		// Destroy the bullet.
		bulletEntity.Alive = false

		// If target died, emit kill event with owner info.
		if health.Dead {
			ownerID := ecs.EntityID(0)
			if oid, ok := bulletEntity.GetMeta("owner_id"); ok {
				ownerID = oid.(ecs.EntityID)
			}
			world.EmitEvent("kill", map[string]interface{}{
				"bullet":  bulletID,
				"target":  targetID,
				"killer":  ownerID,
			})
		}
	}

	// Handle respawn timers.
	healthIDs := world.Query(ecs.CHealth, ecs.CTransform)
	for _, id := range healthIDs {
		health := world.GetComponent(id, ecs.CHealth).(*components.Health)
		if health.Dead {
			health.RespawnIn -= dt
			if health.RespawnIn <= 0 {
				health.Respawn()
				// Reset position to a spawn point.
				transform := world.GetComponent(id, ecs.CTransform).(*components.Transform)
				transform.X = 100 + float64(int(id)%4)*300
				transform.Y = 100 + float64(int(id)%3)*250
			}
		}
	}
}

// spawnBullet creates a bullet entity heading in the aim direction.
func spawnBullet(world *ecs.World, ownerID ecs.EntityID, ownerT *components.Transform, angle float64, weapon *components.Weapon) {
	bullet := ecs.NewEntity("bullet")
	world.AddEntity(bullet)

	// Spawn at tank's front edge.
	offsetDist := ownerT.Width/2 + 8
	spawnX := ownerT.X + math.Cos(angle)*offsetDist
	spawnY := ownerT.Y + math.Sin(angle)*offsetDist

	world.Attach(bullet.ID, &components.Transform{
		X: spawnX, Y: spawnY,
		Rotation: angle,
		Width:    8, Height: 8,
	})
	world.Attach(bullet.ID, &components.Velocity{
		VX:       math.Cos(angle) * weapon.BulletSpeed,
		VY:       math.Sin(angle) * weapon.BulletSpeed,
		MaxSpeed: weapon.BulletSpeed,
	})
	world.Attach(bullet.ID, components.NewCollider(
		components.ColliderTrigger, "bullet", 8, 8,
	))

	// Tag bullet with owner and damage so kill events can attribute correctly.
	bullet.SetMeta("owner_id", ownerID)
	bullet.SetMeta("damage", weapon.Damage)
}
