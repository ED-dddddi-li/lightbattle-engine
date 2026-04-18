package systems

import (
	"github.com/lightbattle/engine/server/components"
	"github.com/lightbattle/engine/server/ecs"
)

// BulletSystem manages bullet lifetime — removes bullets that go off-screen.
type BulletSystem struct{}

func (s *BulletSystem) Name() string  { return "bullet" }
func (s *BulletSystem) Priority() int { return 30 }

func (s *BulletSystem) Update(world *ecs.World, dt float64) {
	bullets := world.EntitiesByTag("bullet")
	for _, b := range bullets {
		t := world.GetComponent(b.ID, ecs.CTransform)
		if t == nil {
			continue
		}
		transform := t.(*components.Transform)

		// Kill bullets that are out of bounds.
		margin := 50.0
		if transform.X < -margin || transform.X > MapWidth+margin ||
			transform.Y < -margin || transform.Y > MapHeight+margin {
			b.Alive = false
		}
	}
}
