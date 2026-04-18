package ecs

import "sync/atomic"

// EntityID is a unique identifier for an entity.
type EntityID uint64

var entityCounter uint64

// NewEntityID generates a globally unique EntityID.
func NewEntityID() EntityID {
	return EntityID(atomic.AddUint64(&entityCounter, 1))
}

// Entity is a lightweight game object — just an ID with a tag.
type Entity struct {
	ID    EntityID
	Tag   string // e.g. "tank", "bullet", "wall"
	Alive bool
}

// NewEntity creates a new entity with a unique ID.
func NewEntity(tag string) *Entity {
	return &Entity{
		ID:    NewEntityID(),
		Tag:   tag,
		Alive: true,
	}
}
