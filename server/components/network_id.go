package components

import "github.com/lightbattle/engine/server/ecs"

// NetworkID links an entity to a connected client.
type NetworkID struct {
	ClientID string `json:"client_id"`
	Name     string `json:"name"`
	Score    int    `json:"score"`
	Kills    int    `json:"kills"`
	Deaths   int    `json:"deaths"`
}

func (n *NetworkID) Type() ecs.ComponentType { return ecs.CNetworkID }

func NewNetworkID(clientID, name string) *NetworkID {
	return &NetworkID{ClientID: clientID, Name: name}
}
