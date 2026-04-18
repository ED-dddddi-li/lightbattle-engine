package ecs

// Component is the base interface for all data components.
// Components are pure data — no logic.
type Component interface {
	Type() ComponentType
}

// ComponentType identifies the kind of component.
type ComponentType string

const (
	CTransform   ComponentType = "transform"
	CVelocity    ComponentType = "velocity"
	CCollider    ComponentType = "collider"
	CHealth      ComponentType = "health"
	CWeapon      ComponentType = "weapon"
	CPlayerInput ComponentType = "player_input"
	CNetworkID   ComponentType = "network_id"
)

// ComponentStore maps EntityID -> Component for a specific ComponentType.
type ComponentStore struct {
	ctype      ComponentType
	components map[EntityID]Component
}

// NewComponentStore creates a store for a specific component type.
func NewComponentStore(ctype ComponentType) *ComponentStore {
	return &ComponentStore{
		ctype:      ctype,
		components: make(map[EntityID]Component),
	}
}

// Set attaches a component to an entity.
func (s *ComponentStore) Set(id EntityID, c Component) {
	s.components[id] = c
}

// Get retrieves a component for an entity. Returns nil if not found.
func (s *ComponentStore) Get(id EntityID) Component {
	return s.components[id]
}

// Remove detaches a component from an entity.
func (s *ComponentStore) Remove(id EntityID) {
	delete(s.components, id)
}

// Has checks if an entity has this component.
func (s *ComponentStore) Has(id EntityID) bool {
	_, ok := s.components[id]
	return ok
}

// All returns all entity-component pairs.
func (s *ComponentStore) All() map[EntityID]Component {
	return s.components
}
