package network

import (
	"fmt"
	"log"
	"sync"

	"github.com/lightbattle/engine/server/components"
	"github.com/lightbattle/engine/server/ecs"
	"github.com/lightbattle/engine/server/systems"
)

const MaxPlayersPerRoom = 4

// Room is an isolated game instance with its own ECS world.
type Room struct {
	ID      string
	mu      sync.RWMutex
	World   *ecs.World
	Clients map[string]*Client // clientID -> Client
	Tick    uint64

	// Map: entity -> clientID for quick lookup
	entityClient map[ecs.EntityID]string
}

// NewRoom creates a room with a fully initialized ECS world.
func NewRoom(id string) *Room {
	world := ecs.NewWorld()

	// Register systems in priority order.
	world.AddSystem(&systems.MovementSystem{})
	world.AddSystem(systems.NewCollisionSystem())
	world.AddSystem(&systems.CombatSystem{})
	world.AddSystem(&systems.BulletSystem{})
	world.AddSystem(&systems.CleanupSystem{})

	room := &Room{
		ID:           id,
		World:        world,
		Clients:      make(map[string]*Client),
		entityClient: make(map[ecs.EntityID]string),
	}

	// Spawn map walls/obstacles.
	room.spawnWalls()

	return room
}

// spawnWalls creates static obstacle entities.
func (r *Room) spawnWalls() {
	wallDefs := []struct{ x, y, w, h float64 }{
		{600, 200, 40, 200},  // center-top pillar
		{600, 550, 40, 200},  // center-bottom pillar
		{300, 400, 200, 30},  // left horizontal wall
		{900, 400, 200, 30},  // right horizontal wall
		{450, 150, 30, 150},  // upper-left block
		{750, 600, 30, 150},  // lower-right block
	}

	for _, wd := range wallDefs {
		wall := ecs.NewEntity("wall")
		r.World.AddEntity(wall)
		r.World.Attach(wall.ID, &components.Transform{
			X: wd.x, Y: wd.y, Width: wd.w, Height: wd.h,
		})
		r.World.Attach(wall.ID, components.NewCollider(
			components.ColliderStatic, "wall", wd.w, wd.h,
		))
	}
}

// AddClient adds a player to the room and spawns their tank.
func (r *Room) AddClient(client *Client, name string) (*ecs.Entity, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.Clients) >= MaxPlayersPerRoom {
		return nil, fmt.Errorf("room is full")
	}

	// Create tank entity.
	tank := ecs.NewEntity("tank")
	r.World.AddEntity(tank)

	// Spawn position based on player count.
	spawnPoints := [][2]float64{{150, 150}, {1050, 150}, {150, 650}, {1050, 650}}
	sp := spawnPoints[len(r.Clients)%len(spawnPoints)]

	r.World.Attach(tank.ID, components.NewTransform(sp[0], sp[1], 40, 40))
	r.World.Attach(tank.ID, components.NewVelocity(systems.TankSpeed))
	r.World.Attach(tank.ID, components.NewCollider(components.ColliderDynamic, "tank", 40, 40))
	r.World.Attach(tank.ID, components.NewHealth(100))
	r.World.Attach(tank.ID, components.NewWeapon(10, 0.3, 500))
	r.World.Attach(tank.ID, components.NewPlayerInput())
	r.World.Attach(tank.ID, components.NewNetworkID(client.ID, name))

	client.EntityID = tank.ID
	client.Name = name
	r.Clients[client.ID] = client
	r.entityClient[tank.ID] = client.ID

	log.Printf("[Room %s] Player '%s' joined (entity %d)", r.ID, name, tank.ID)
	return tank, nil
}

// RemoveClient removes a player and their tank.
func (r *Room) RemoveClient(clientID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	client, ok := r.Clients[clientID]
	if !ok {
		return
	}

	// Remove tank entity.
	r.World.RemoveEntity(client.EntityID)
	delete(r.entityClient, client.EntityID)
	delete(r.Clients, clientID)

	log.Printf("[Room %s] Player '%s' left", r.ID, client.Name)
}

// ApplyInput updates a player's input component.
func (r *Room) ApplyInput(clientID string, input InputPayload) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	client, ok := r.Clients[clientID]
	if !ok {
		return
	}

	comp := r.World.GetComponent(client.EntityID, ecs.CPlayerInput)
	if comp == nil {
		return
	}
	pi := comp.(*components.PlayerInput)
	pi.MoveX = input.MoveX
	pi.MoveY = input.MoveY
	pi.AimAngle = input.AimAngle
	pi.Shooting = input.Shooting
	pi.Seq = input.Seq
}

// Update ticks the room's ECS world.
func (r *Room) Update(dt float64) {
	r.mu.Lock()
	r.Tick++
	r.World.Update(dt)

	// Process kill events for scoreboard.
	for _, evt := range r.World.Events {
		if evt.Type == "kill" {
			targetID := evt.Payload["target"].(ecs.EntityID)
			// Find killer — for now, just increment victim deaths.
			if victimClientID, ok := r.entityClient[targetID]; ok {
				if vc, exists := r.Clients[victimClientID]; exists {
					nid := r.World.GetComponent(vc.EntityID, ecs.CNetworkID)
					if nid != nil {
						nid.(*components.NetworkID).Deaths++
					}
				}
			}
		}
	}
	r.mu.Unlock()
}

// BuildSnapshot creates a full game state snapshot for clients.
func (r *Room) BuildSnapshot() SnapshotPayload {
	r.mu.RLock()
	defer r.mu.RUnlock()

	snap := SnapshotPayload{Tick: r.Tick}

	// Players
	for _, client := range r.Clients {
		tc := r.World.GetComponent(client.EntityID, ecs.CTransform)
		hc := r.World.GetComponent(client.EntityID, ecs.CHealth)
		nc := r.World.GetComponent(client.EntityID, ecs.CNetworkID)
		if tc == nil || hc == nil || nc == nil {
			continue
		}
		t := tc.(*components.Transform)
		h := hc.(*components.Health)
		n := nc.(*components.NetworkID)

		snap.Players = append(snap.Players, PlayerState{
			EntityID: uint64(client.EntityID),
			ClientID: client.ID,
			Name:     n.Name,
			X:        t.X,
			Y:        t.Y,
			Rotation: t.Rotation,
			HP:       h.HP,
			MaxHP:    h.MaxHP,
			Dead:     h.Dead,
			Score:    n.Score,
			Kills:    n.Kills,
			Deaths:   n.Deaths,
		})
	}

	// Bullets
	bullets := r.World.EntitiesByTag("bullet")
	for _, b := range bullets {
		tc := r.World.GetComponent(b.ID, ecs.CTransform)
		if tc == nil {
			continue
		}
		t := tc.(*components.Transform)
		snap.Bullets = append(snap.Bullets, BulletState{
			EntityID: uint64(b.ID),
			X:        t.X,
			Y:        t.Y,
			Rotation: t.Rotation,
		})
	}

	// Walls
	walls := r.World.EntitiesByTag("wall")
	for _, w := range walls {
		tc := r.World.GetComponent(w.ID, ecs.CTransform)
		if tc == nil {
			continue
		}
		t := tc.(*components.Transform)
		snap.Walls = append(snap.Walls, WallState{
			X: t.X, Y: t.Y, Width: t.Width, Height: t.Height,
		})
	}

	return snap
}

// IsFull returns true if the room has maximum players.
func (r *Room) IsFull() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.Clients) >= MaxPlayersPerRoom
}

// IsEmpty returns true if the room has no players.
func (r *Room) IsEmpty() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.Clients) == 0
}

// Broadcast sends a message to all clients in the room.
func (r *Room) Broadcast(msg Message) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, client := range r.Clients {
		client.Send(msg)
	}
}
