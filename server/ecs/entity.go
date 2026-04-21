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
	meta  map[string]interface{}
}

// NewEntity creates a new entity with a unique ID.
func NewEntity(tag string) *Entity {
	return &Entity{
		ID:    NewEntityID(),
		Tag:   tag,
		Alive: true,
	}
}

// SetMeta stores an arbitrary key-value pair on the entity.
func (e *Entity) SetMeta(key string, value interface{}) {
	if e.meta == nil {
		e.meta = make(map[string]interface{})
	}
	e.meta[key] = value
}

// GetMeta retrieves a metadata value by key.
func (e *Entity) GetMeta(key string) (interface{}, bool) {
	if e.meta == nil {
		return nil, false
	}
	v, ok := e.meta[key]
	return v, ok
}
