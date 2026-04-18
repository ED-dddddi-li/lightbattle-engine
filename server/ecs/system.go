package ecs

// System defines game logic that operates on entities with specific components.
type System interface {
	// Name returns the system identifier for debugging.
	Name() string

	// Priority determines execution order (lower = earlier).
	Priority() int

	// Update is called once per game tick.
	Update(world *World, dt float64)
}

// SystemList is an ordered collection of systems.
type SystemList []System

func (s SystemList) Len() int           { return len(s) }
func (s SystemList) Less(i, j int) bool { return s[i].Priority() < s[j].Priority() }
func (s SystemList) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }
