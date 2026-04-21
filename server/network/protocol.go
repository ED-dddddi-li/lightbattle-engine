package network

import "github.com/lightbattle/engine/server/ecs"

type MessageType string

const (
	// Client -> Server
	MsgJoin  MessageType = "join"
	MsgInput MessageType = "input"
	MsgLeave MessageType = "leave"

	// Server -> Client
	MsgWelcome     MessageType = "welcome"
	MsgSnapshot    MessageType = "snapshot"
	MsgPlayerJoin  MessageType = "player_join"
	MsgPlayerLeave MessageType = "player_leave"
	MsgKillFeed    MessageType = "kill_feed"
	MsgGameConfig  MessageType = "game_config" // sent before welcome: maps + tank types
)

type Message struct {
	Type    MessageType `json:"type"`
	Payload interface{} `json:"payload"`
}

// --- Client -> Server ---

type JoinPayload struct {
	Name     string `json:"name"`
	MapID    string `json:"map_id"`
	TankType string `json:"tank_type"`
}

type InputPayload struct {
	MoveX    float64 `json:"move_x"`
	MoveY    float64 `json:"move_y"`
	AimAngle float64 `json:"aim_angle"`
	Shooting bool    `json:"shooting"`
	Seq      uint32  `json:"seq"`
}

// --- Server -> Client ---

type GameConfigPayload struct {
	Maps      []map[string]string `json:"maps"`
	TankTypes []TankTypeDef       `json:"tank_types"`
}

type WelcomePayload struct {
	ClientID string  `json:"client_id"`
	EntityID uint64  `json:"entity_id"`
	MapW     float64 `json:"map_w"`
	MapH     float64 `json:"map_h"`
	MapID    string  `json:"map_id"`
	TankType string  `json:"tank_type"`
}

type SnapshotPayload struct {
	Tick    uint64        `json:"tick"`
	Players []PlayerState `json:"players"`
	Bullets []BulletState `json:"bullets"`
	Walls   []WallState   `json:"walls"`
}

type PlayerState struct {
	EntityID uint64  `json:"entity_id"`
	ClientID string  `json:"client_id"`
	Name     string  `json:"name"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Rotation float64 `json:"rotation"`
	HP       int     `json:"hp"`
	MaxHP    int     `json:"max_hp"`
	Dead     bool    `json:"dead"`
	Score    int     `json:"score"`
	Kills    int     `json:"kills"`
	Deaths   int     `json:"deaths"`
	TankType string  `json:"tank_type"`
	Size     float64 `json:"size"`
}

type BulletState struct {
	EntityID uint64  `json:"entity_id"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Rotation float64 `json:"rotation"`
}

type WallState struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type KillFeedPayload struct {
	KillerName string       `json:"killer_name"`
	VictimName string       `json:"victim_name"`
	KillerID   ecs.EntityID `json:"killer_id"`
	VictimID   ecs.EntityID `json:"victim_id"`
}
