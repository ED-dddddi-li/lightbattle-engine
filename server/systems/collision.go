package systems

import (
	"github.com/lightbattle/engine/server/components"
	"github.com/lightbattle/engine/server/ecs"
)

// SpatialGrid is a simple grid-based broad phase for collision detection.
type SpatialGrid struct {
	CellSize float64
	Cols     int
	Rows     int
	Cells    map[int][]ecs.EntityID
}

func NewSpatialGrid(mapW, mapH, cellSize float64) *SpatialGrid {
	cols := int(mapW/cellSize) + 1
	rows := int(mapH/cellSize) + 1
	return &SpatialGrid{
		CellSize: cellSize,
		Cols:     cols,
		Rows:     rows,
		Cells:    make(map[int][]ecs.EntityID),
	}
}

func (g *SpatialGrid) Clear() {
	for k := range g.Cells {
		delete(g.Cells, k)
	}
}

func (g *SpatialGrid) Insert(id ecs.EntityID, minX, minY, maxX, maxY float64) {
	x0 := int(minX / g.CellSize)
	y0 := int(minY / g.CellSize)
	x1 := int(maxX / g.CellSize)
	y1 := int(maxY / g.CellSize)

	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			key := y*g.Cols + x
			g.Cells[key] = append(g.Cells[key], id)
		}
	}
}

func (g *SpatialGrid) Query(minX, minY, maxX, maxY float64) []ecs.EntityID {
	seen := make(map[ecs.EntityID]bool)
	var result []ecs.EntityID

	x0 := int(minX / g.CellSize)
	y0 := int(minY / g.CellSize)
	x1 := int(maxX / g.CellSize)
	y1 := int(maxY / g.CellSize)

	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			key := y*g.Cols + x
			for _, id := range g.Cells[key] {
				if !seen[id] {
					seen[id] = true
					result = append(result, id)
				}
			}
		}
	}
	return result
}

// CollisionSystem detects AABB overlaps and emits collision events.
type CollisionSystem struct {
	Grid *SpatialGrid
}

func NewCollisionSystem() *CollisionSystem {
	return &CollisionSystem{
		Grid: NewSpatialGrid(MapWidth, MapHeight, 100),
	}
}

func (s *CollisionSystem) Name() string  { return "collision" }
func (s *CollisionSystem) Priority() int { return 20 }

func (s *CollisionSystem) Update(world *ecs.World, dt float64) {
	s.Grid.Clear()

	// Insert all collidable entities into the spatial grid.
	ids := world.Query(ecs.CTransform, ecs.CCollider)
	for _, id := range ids {
		t := world.GetComponent(id, ecs.CTransform).(*components.Transform)
		c := world.GetComponent(id, ecs.CCollider).(*components.Collider)
		minX, minY, maxX, maxY := c.AABB(t.X, t.Y)
		s.Grid.Insert(id, minX, minY, maxX, maxY)
	}

	// Check collisions.
	checked := make(map[[2]ecs.EntityID]bool)

	for _, idA := range ids {
		tA := world.GetComponent(idA, ecs.CTransform).(*components.Transform)
		cA := world.GetComponent(idA, ecs.CCollider).(*components.Collider)
		minAX, minAY, maxAX, maxAY := cA.AABB(tA.X, tA.Y)

		candidates := s.Grid.Query(minAX, minAY, maxAX, maxAY)
		for _, idB := range candidates {
			if idA == idB {
				continue
			}
			pair := [2]ecs.EntityID{idA, idB}
			if idA > idB {
				pair = [2]ecs.EntityID{idB, idA}
			}
			if checked[pair] {
				continue
			}
			checked[pair] = true

			tB := world.GetComponent(idB, ecs.CTransform).(*components.Transform)
			cB := world.GetComponent(idB, ecs.CCollider).(*components.Collider)
			minBX, minBY, maxBX, maxBY := cB.AABB(tB.X, tB.Y)

			// AABB overlap test.
			if minAX < maxBX && maxAX > minBX && minAY < maxBY && maxAY > minBY {
				world.EmitEvent("collision", map[string]interface{}{
					"entity_a": idA,
					"entity_b": idB,
					"layer_a":  cA.Layer,
					"layer_b":  cB.Layer,
				})
			}
		}
	}
}
