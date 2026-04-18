package network

import (
	"fmt"
	"time"
)

// SyncManager handles periodic state broadcast to all room clients.
type SyncManager struct {
	server   *Server
	tickRate time.Duration
}

// NewSyncManager creates a sync manager with a given tick rate.
func NewSyncManager(server *Server, tickRate time.Duration) *SyncManager {
	return &SyncManager{
		server:   server,
		tickRate: tickRate,
	}
}

// Start begins the sync loop — broadcasts snapshots at the tick rate.
func (sm *SyncManager) Start() {
	ticker := time.NewTicker(sm.tickRate)
	defer ticker.Stop()

	fmt.Printf("[Sync] Broadcasting at %v intervals\n", sm.tickRate)

	for range ticker.C {
		rooms := sm.server.GetRooms()
		for _, room := range rooms {
			if room.IsEmpty() {
				continue
			}
			snapshot := room.BuildSnapshot()
			room.Broadcast(Message{
				Type:    MsgSnapshot,
				Payload: snapshot,
			})
		}
	}
}
