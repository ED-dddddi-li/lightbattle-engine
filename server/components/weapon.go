package components

import "github.com/lightbattle/engine/server/ecs"

// Weapon holds firing state.
type Weapon struct {
	Damage     int     `json:"damage"`
	Cooldown   float64 `json:"cooldown"`    // seconds between shots
	CooldownAt float64 `json:"cooldown_at"` // remaining cooldown
	BulletSpeed float64 `json:"bullet_speed"`
}

func (w *Weapon) Type() ecs.ComponentType { return ecs.CWeapon }

func NewWeapon(damage int, cooldown, bulletSpeed float64) *Weapon {
	return &Weapon{
		Damage:      damage,
		Cooldown:    cooldown,
		BulletSpeed: bulletSpeed,
	}
}

// CanFire returns true if the weapon is ready.
func (w *Weapon) CanFire() bool {
	return w.CooldownAt <= 0
}

// Fire starts the cooldown timer.
func (w *Weapon) Fire() {
	w.CooldownAt = w.Cooldown
}

// Tick reduces the cooldown by dt seconds.
func (w *Weapon) Tick(dt float64) {
	if w.CooldownAt > 0 {
		w.CooldownAt -= dt
		if w.CooldownAt < 0 {
			w.CooldownAt = 0
		}
	}
}
