package systems

import (
	"github.com/lightbattle/engine/server/ecs"
)

// CleanupSystem removes dead entities from the world at the end of each tick.
type CleanupSystem struct{}

func (s *CleanupSystem) Name() string  { return "cleanup" }
func (s *CleanupSystem) Priority() int { return 100 } // always last

func (s *CleanupSystem) Update(world *ecs.World, dt float64) {
	entities := world.Entities()
	for _, e := range entities {
		// Only remove non-player dead entities (bullets, effects).
		// Player entities stay alive for respawn logic.
		if !e.Alive && e.Tag != "tank" {
			world.RemoveEntity(e.ID)
		}
	}

	// Re-mark dead tanks as alive=true (they're managed by respawn in combat system).
	tanks := world.EntitiesByTag("tank")
	_ = tanks // tanks remain in the world even when health.Dead == true
}
