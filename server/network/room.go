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

// ─────────────────────────────────────────────────────────────────────
// Map definitions
// ─────────────────────────────────────────────────────────────────────

type WallDef struct {
	X, Y, W, H float64
}

type MapDef struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Walls       []WallDef `json:"-"`
}

var MapDefs = map[string]MapDef{
	"classic": {
		ID:          "classic",
		Name:        "Classic",
		Description: "经典对称布局，中央柱阵",
		Walls: []WallDef{
			{600, 200, 40, 200},
			{600, 550, 40, 200},
			{300, 400, 200, 30},
			{900, 400, 200, 30},
			{450, 150, 30, 150},
			{750, 600, 30, 150},
		},
	},
	"fortress": {
		ID:          "fortress",
		Name:        "Fortress",
		Description: "中央堡垒，四面掩体",
		Walls: []WallDef{
			// Central fortress
			{550, 350, 200, 30},
			{550, 450, 200, 30},
			{500, 400, 30, 130},
			{700, 400, 30, 130},
			// Four corner covers
			{200, 200, 100, 30},
			{200, 200, 30, 100},
			{1000, 200, 100, 30},
			{1000, 200, 30, 100},
			{200, 600, 100, 30},
			{200, 600, 30, 100},
			{1000, 600, 100, 30},
			{1000, 600, 30, 100},
		},
	},
	"maze": {
		ID:          "maze",
		Name:        "Maze",
		Description: "复杂走廊迷宫，近距离交火",
		Walls: []WallDef{
			// Vertical walls
			{300, 250, 30, 300},
			{500, 150, 30, 250},
			{700, 450, 30, 300},
			{900, 250, 30, 300},
			// Horizontal walls
			{200, 400, 170, 30},
			{450, 300, 170, 30},
			{650, 500, 170, 30},
			{850, 200, 170, 30},
			{400, 600, 250, 30},
			{750, 150, 200, 30},
			// Small pillars
			{600, 400, 40, 40},
			{400, 200, 40, 40},
			{800, 600, 40, 40},
		},
	},
	"arena": {
		ID:          "arena",
		Name:        "Arena",
		Description: "开阔竞技场，少量掩体",
		Walls: []WallDef{
			// Center cross
			{600, 400, 120, 30},
			{600, 400, 30, 120},
			// Tiny pillars scattered
			{300, 250, 40, 40},
			{900, 250, 40, 40},
			{300, 550, 40, 40},
			{900, 550, 40, 40},
		},
	},
}

// MapList returns a serialisable list of available maps.
func MapList() []map[string]string {
	order := []string{"classic", "fortress", "maze", "arena"}
	out := make([]map[string]string, 0, len(order))
	for _, id := range order {
		m := MapDefs[id]
		out = append(out, map[string]string{
			"id": m.ID, "name": m.Name, "description": m.Description,
		})
	}
	return out
}

// ─────────────────────────────────────────────────────────────────────
// Tank type definitions
// ─────────────────────────────────────────────────────────────────────

type TankTypeDef struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Speed       float64 `json:"speed"`
	HP          int     `json:"hp"`
	Damage      int     `json:"damage"`
	Cooldown    float64 `json:"cooldown"`
	BulletSpeed float64 `json:"bullet_speed"`
	Size        float64 `json:"size"` // tank width/height
}

var TankTypes = map[string]TankTypeDef{
	"scout": {
		ID: "scout", Name: "Scout", Description: "高速侦察，灵活走位",
		Speed: 280, HP: 70, Damage: 7, Cooldown: 0.25, BulletSpeed: 550, Size: 34,
	},
	"standard": {
		ID: "standard", Name: "Standard", Description: "均衡全能型",
		Speed: 200, HP: 100, Damage: 10, Cooldown: 0.30, BulletSpeed: 500, Size: 40,
	},
	"heavy": {
		ID: "heavy", Name: "Heavy", Description: "重装甲，强火力，低机动",
		Speed: 130, HP: 160, Damage: 18, Cooldown: 0.50, BulletSpeed: 420, Size: 48,
	},
	"sniper": {
		ID: "sniper", Name: "Sniper", Description: "超远程精准狙击",
		Speed: 160, HP: 80, Damage: 25, Cooldown: 1.00, BulletSpeed: 800, Size: 36,
	},
}

// TankTypeList returns a serialisable list of available tank types.
func TankTypeList() []TankTypeDef {
	order := []string{"scout", "standard", "heavy", "sniper"}
	out := make([]TankTypeDef, 0, len(order))
	for _, id := range order {
		out = append(out, TankTypes[id])
	}
	return out
}

// ─────────────────────────────────────────────────────────────────────
// Room
// ─────────────────────────────────────────────────────────────────────

type Room struct {
	ID      string
	MapID   string
	mu      sync.RWMutex
	World   *ecs.World
	Clients map[string]*Client
	Tick    uint64

	entityClient map[ecs.EntityID]string
}

func NewRoom(id string, mapID string) *Room {
	if _, ok := MapDefs[mapID]; !ok {
		mapID = "classic"
	}

	world := ecs.NewWorld()

	world.AddSystem(&systems.MovementSystem{})
	world.AddSystem(systems.NewCollisionSystem())
	world.AddSystem(&systems.PhysicsSystem{}) // NEW — resolves tank↔wall & tank↔tank
	world.AddSystem(&systems.CombatSystem{})
	world.AddSystem(&systems.BulletSystem{})
	world.AddSystem(&systems.CleanupSystem{})

	room := &Room{
		ID:           id,
		MapID:        mapID,
		World:        world,
		Clients:      make(map[string]*Client),
		entityClient: make(map[ecs.EntityID]string),
	}

	room.spawnWalls()
	return room
}

func (r *Room) spawnWalls() {
	mapDef := MapDefs[r.MapID]
	for _, wd := range mapDef.Walls {
		wall := ecs.NewEntity("wall")
		r.World.AddEntity(wall)
		r.World.Attach(wall.ID, &components.Transform{
			X: wd.X, Y: wd.Y, Width: wd.W, Height: wd.H,
		})
		r.World.Attach(wall.ID, components.NewCollider(
			components.ColliderStatic, "wall", wd.W, wd.H,
		))
	}
}

func (r *Room) AddClient(client *Client, name string, tankTypeID string) (*ecs.Entity, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.Clients) >= MaxPlayersPerRoom {
		return nil, fmt.Errorf("room is full")
	}

	tt, ok := TankTypes[tankTypeID]
	if !ok {
		tt = TankTypes["standard"]
	}

	tank := ecs.NewEntity("tank")
	r.World.AddEntity(tank)

	spawnPoints := [][2]float64{{150, 150}, {1050, 150}, {150, 650}, {1050, 650}}
	sp := spawnPoints[len(r.Clients)%len(spawnPoints)]

	r.World.Attach(tank.ID, components.NewTransform(sp[0], sp[1], tt.Size, tt.Size))
	r.World.Attach(tank.ID, components.NewVelocity(tt.Speed))
	r.World.Attach(tank.ID, components.NewCollider(components.ColliderDynamic, "tank", tt.Size, tt.Size))
	r.World.Attach(tank.ID, components.NewHealth(tt.HP))
	r.World.Attach(tank.ID, components.NewWeapon(tt.Damage, tt.Cooldown, tt.BulletSpeed))
	r.World.Attach(tank.ID, components.NewPlayerInput())
	r.World.Attach(tank.ID, components.NewNetworkID(client.ID, name))

	client.EntityID = tank.ID
	client.Name = name
	client.TankType = tankTypeID
	r.Clients[client.ID] = client
	r.entityClient[tank.ID] = client.ID

	log.Printf("[Room %s] Player '%s' joined (entity %d, tank=%s, map=%s)", r.ID, name, tank.ID, tankTypeID, r.MapID)
	return tank, nil
}

func (r *Room) RemoveClient(clientID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	client, ok := r.Clients[clientID]
	if !ok {
		return
	}

	r.World.RemoveEntity(client.EntityID)
	delete(r.entityClient, client.EntityID)
	delete(r.Clients, clientID)

	log.Printf("[Room %s] Player '%s' left", r.ID, client.Name)
}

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

func (r *Room) Update(dt float64) {
	r.mu.Lock()
	r.Tick++
	r.World.Update(dt)

	// Collect kill feed messages to broadcast after unlocking.
	var killMsgs []Message

	for _, evt := range r.World.Events {
		if evt.Type == "kill" {
			targetID := evt.Payload["target"].(ecs.EntityID)
			killerID := ecs.EntityID(0)
			if kid, ok := evt.Payload["killer"]; ok {
				killerID = kid.(ecs.EntityID)
			}

			var killerName, victimName string

			// Count victim deaths.
			if victimClientID, ok := r.entityClient[targetID]; ok {
				if vc, exists := r.Clients[victimClientID]; exists {
					nid := r.World.GetComponent(vc.EntityID, ecs.CNetworkID)
					if nid != nil {
						nid.(*components.NetworkID).Deaths++
						victimName = nid.(*components.NetworkID).Name
					}
				}
			}

			// Count killer kills and score.
			if killerID != 0 {
				if killerClientID, ok := r.entityClient[killerID]; ok {
					if kc, exists := r.Clients[killerClientID]; exists {
						nid := r.World.GetComponent(kc.EntityID, ecs.CNetworkID)
						if nid != nil {
							nid.(*components.NetworkID).Kills++
							nid.(*components.NetworkID).Score += 100
							killerName = nid.(*components.NetworkID).Name
						}
					}
				}
			}

			killMsgs = append(killMsgs, Message{
				Type: MsgKillFeed,
				Payload: KillFeedPayload{
					KillerName: killerName,
					VictimName: victimName,
					KillerID:   killerID,
					VictimID:   targetID,
				},
			})
		}
	}
	r.mu.Unlock()

	// Broadcast kill feed outside of lock.
	for _, msg := range killMsgs {
		r.Broadcast(msg)
	}
}

func (r *Room) BuildSnapshot() SnapshotPayload {
	r.mu.RLock()
	defer r.mu.RUnlock()

	snap := SnapshotPayload{Tick: r.Tick}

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
			TankType: client.TankType,
			Size:     t.Width,
		})
	}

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

func (r *Room) IsFull() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.Clients) >= MaxPlayersPerRoom
}

func (r *Room) IsEmpty() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.Clients) == 0
}

func (r *Room) Broadcast(msg Message) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, client := range r.Clients {
		client.Send(msg)
	}
}
