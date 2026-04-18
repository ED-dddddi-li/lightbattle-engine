package components

import "github.com/lightbattle/engine/server/ecs"

// Health tracks entity hit points and respawn state.
type Health struct {
	HP         int     `json:"hp"`
	MaxHP      int     `json:"max_hp"`
	Dead       bool    `json:"dead"`
	RespawnIn  float64 `json:"respawn_in"` // seconds until respawn (0 = alive)
}

func (h *Health) Type() ecs.ComponentType { return ecs.CHealth }

func NewHealth(maxHP int) *Health {
	return &Health{HP: maxHP, MaxHP: maxHP}
}

// TakeDamage reduces HP and marks dead if HP <= 0.
func (h *Health) TakeDamage(dmg int) {
	h.HP -= dmg
	if h.HP <= 0 {
		h.HP = 0
		h.Dead = true
		h.RespawnIn = 3.0 // 3 seconds respawn timer
	}
}

// Respawn restores HP and clears dead state.
func (h *Health) Respawn() {
	h.HP = h.MaxHP
	h.Dead = false
	h.RespawnIn = 0
}
