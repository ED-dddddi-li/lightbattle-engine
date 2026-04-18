package gameloop

import (
	"fmt"
	"time"

	"github.com/lightbattle/engine/server/network"
)

const (
	TickRate    = 20                                        // ticks per second
	TickPeriod  = time.Second / TickRate                    // 50ms per tick
	DeltaTime   = 1.0 / float64(TickRate)                  // dt in seconds
)

// GameLoop drives the server-side simulation.
type GameLoop struct {
	server *network.Server
}

// NewGameLoop creates a game loop bound to the server.
func NewGameLoop(server *network.Server) *GameLoop {
	return &GameLoop{server: server}
}

// Run starts the fixed-timestep game loop.
func (gl *GameLoop) Run() {
	ticker := time.NewTicker(TickPeriod)
	defer ticker.Stop()

	fmt.Printf("[GameLoop] Running at %d ticks/second (dt=%.4fs)\n", TickRate, DeltaTime)

	for range ticker.C {
		rooms := gl.server.GetRooms()
		for _, room := range rooms {
			if room.IsEmpty() {
				continue
			}
			room.Update(DeltaTime)
		}
	}
}
