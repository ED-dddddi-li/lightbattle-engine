package ecs

import (
	"sort"
	"sync"
)

// World is the top-level ECS container.
// It manages all entities, component stores, and systems.
type World struct {
	mu       sync.RWMutex
	entities map[EntityID]*Entity
	stores   map[ComponentType]*ComponentStore
	systems  SystemList

	// Events buffer for cross-system communication.
	Events []Event
}

// Event is a lightweight message for inter-system communication.
type Event struct {
	Type    string
	Payload map[string]interface{}
}

// NewWorld creates an empty world.
func NewWorld() *World {
	return &World{
		entities: make(map[EntityID]*Entity),
		stores:   make(map[ComponentType]*ComponentStore),
		Events:   make([]Event, 0),
	}
}

// AddEntity registers an entity in the world.
func (w *World) AddEntity(e *Entity) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.entities[e.ID] = e
}

// RemoveEntity removes an entity and all its components.
func (w *World) RemoveEntity(id EntityID) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.entities, id)
	for _, store := range w.stores {
		store.Remove(id)
	}
}

// GetEntity returns an entity by ID.
func (w *World) GetEntity(id EntityID) *Entity {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.entities[id]
}

// Entities returns all living entities.
func (w *World) Entities() []*Entity {
	w.mu.RLock()
	defer w.mu.RUnlock()
	result := make([]*Entity, 0, len(w.entities))
	for _, e := range w.entities {
		if e.Alive {
			result = append(result, e)
		}
	}
	return result
}

// EntitiesByTag returns all living entities with a given tag.
func (w *World) EntitiesByTag(tag string) []*Entity {
	w.mu.RLock()
	defer w.mu.RUnlock()
	var result []*Entity
	for _, e := range w.entities {
		if e.Alive && e.Tag == tag {
			result = append(result, e)
		}
	}
	return result
}

// GetStore returns (or creates) the component store for a type.
func (w *World) GetStore(ct ComponentType) *ComponentStore {
	w.mu.Lock()
	defer w.mu.Unlock()
	if s, ok := w.stores[ct]; ok {
		return s
	}
	s := NewComponentStore(ct)
	w.stores[ct] = s
	return s
}

// Attach adds a component to an entity.
func (w *World) Attach(id EntityID, c Component) {
	store := w.GetStore(c.Type())
	store.Set(id, c)
}

// GetComponent retrieves a specific component from an entity.
func (w *World) GetComponent(id EntityID, ct ComponentType) Component {
	store := w.GetStore(ct)
	return store.Get(id)
}

// AddSystem registers a system in the world.
func (w *World) AddSystem(s System) {
	w.systems = append(w.systems, s)
	sort.Sort(w.systems)
}

// Update ticks all systems in priority order.
func (w *World) Update(dt float64) {
	// Clear events from last tick.
	w.Events = w.Events[:0]

	for _, sys := range w.systems {
		sys.Update(w, dt)
	}
}

// EmitEvent pushes an event for other systems to read this tick.
func (w *World) EmitEvent(etype string, payload map[string]interface{}) {
	w.Events = append(w.Events, Event{Type: etype, Payload: payload})
}

// Query returns entity IDs that have ALL of the specified component types.
func (w *World) Query(types ...ComponentType) []EntityID {
	w.mu.RLock()
	defer w.mu.RUnlock()

	var result []EntityID
	for id, e := range w.entities {
		if !e.Alive {
			continue
		}
		hasAll := true
		for _, ct := range types {
			store, ok := w.stores[ct]
			if !ok || !store.Has(id) {
				hasAll = false
				break
			}
		}
		if hasAll {
			result = append(result, id)
		}
	}
	return result
}
