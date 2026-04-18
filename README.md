# LightBattle Engine

<div align="center">

**A lightweight multiplayer online game engine with a built-in tank battle demo.**

[![Go](https://img.shields.io/badge/Go-1.21-00ADD8?logo=go)](https://golang.org)
[![WebSocket](https://img.shields.io/badge/WebSocket-RFC6455-blue)](https://developer.mozilla.org/en-US/docs/Web/API/WebSockets_API)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

</div>

---

## Overview

LightBattle Engine is a real-time multiplayer game framework built with **Go** (server) and **Canvas API** (client). It features an **Entity-Component-System (ECS)** architecture, **WebSocket** networking, **spatial-partitioned collision detection**, and **client-side interpolation** — all the building blocks needed for fast-paced online games.

The repo ships with a complete **multiplayer tank battle** demo: 2–4 players per room, WASD movement, mouse aiming, and projectile combat with a live scoreboard.

## Architecture

```
┌─────────────────────────────────────────────┐
│              Client (Browser)                │
│   Canvas Renderer  ·  Input Manager          │
│   Interpolation    ·  Particle FX            │
│              ↕ WebSocket ↕                   │
├─────────────────────────────────────────────┤
│              Server (Go)                     │
│   ECS World ─→ Systems Pipeline              │
│     Movement → Collision → Combat → Cleanup  │
│   Room Manager · Game Loop (20 Hz)           │
│   State Snapshot Broadcaster                 │
└─────────────────────────────────────────────┘
```

## Features

### Engine Core
- **ECS Architecture** — Entities are pure IDs; Components are data-only structs; Systems run in priority order
- **Fixed-Timestep Game Loop** — 20 ticks/sec server simulation with deterministic physics
- **Spatial Grid Collision** — AABB collision detection with grid-based broad phase for O(n) average performance
- **Event System** — Decoupled cross-system communication (collision events, kill events)
- **Component Query** — Query entities by component mask for efficient system iteration

### Networking
- **WebSocket Server** — Low-latency bidirectional communication via `gorilla/websocket`
- **Server-Authoritative Model** — Server owns game state; clients send inputs, receive snapshots
- **Room System** — Auto-matchmaking with up to 4 players per room, isolated ECS worlds
- **State Synchronization** — Full snapshot broadcast at 20 Hz with client-side interpolation
- **Client Prediction** — Input sequence numbering for future reconciliation support

### Client
- **Canvas 2D Renderer** — Hardware-accelerated rendering with glow effects and gradients
- **Entity Interpolation** — 100ms render delay with linear interpolation for smooth remote movement
- **Particle System** — Explosion effects on bullet impacts
- **Full HUD** — Health bars, minimap, scoreboard, kill feed, control hints

### Tank Battle Demo
- 2–4 player real-time combat
- WASD movement + mouse aim + click to shoot
- Destructible health with 3-second respawn
- Map with strategic wall cover
- Live scoreboard with kill/death tracking

## Quick Start

### Prerequisites
- Go 1.21+
- A modern web browser

### Run Locally

```bash
# Clone the repo
git clone https://github.com/yourusername/lightbattle-engine.git
cd lightbattle-engine

# Start the server
make run
# or: cd server && go run main.go

# Open in browser
# http://localhost:8080
```

Open multiple browser tabs to test multiplayer!

### Run with Docker

```bash
docker-compose up --build
# Open http://localhost:8080
```

## Project Structure

```
lightbattle-engine/
├── server/                     # Go backend
│   ├── main.go                 # Entry point
│   ├── ecs/                    # ECS core engine
│   │   ├── world.go            # World container
│   │   ├── entity.go           # Entity (pure ID)
│   │   ├── component.go        # Component interface + store
│   │   └── system.go           # System interface
│   ├── components/             # Game components
│   │   ├── transform.go        # Position, rotation, size
│   │   ├── velocity.go         # Movement speed
│   │   ├── collider.go         # AABB collider
│   │   ├── health.go           # HP + respawn
│   │   ├── weapon.go           # Firing state
│   │   ├── player_input.go     # Client input buffer
│   │   └── network_id.go       # Client-entity link
│   ├── systems/                # Game systems
│   │   ├── movement.go         # Physics movement
│   │   ├── collision.go        # Spatial grid + AABB
│   │   ├── combat.go           # Shooting + damage
│   │   ├── bullet.go           # Bullet lifecycle
│   │   └── cleanup.go          # Dead entity removal
│   ├── network/                # Networking layer
│   │   ├── server.go           # WebSocket server
│   │   ├── protocol.go         # Wire protocol
│   │   ├── room.go             # Room management
│   │   └── sync.go             # State broadcaster
│   └── gameloop/
│       └── loop.go             # Fixed-timestep loop
├── client/                     # Browser client
│   ├── index.html              # Game UI + bundled JS
│   └── src/                    # TypeScript sources (reference)
│       ├── main.ts
│       ├── game.ts
│       ├── network/
│       ├── renderer/
│       ├── input/
│       └── interpolation/
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── LICENSE
```

## Technical Details

### ECS Pipeline (per tick)

| Priority | System     | Description                              |
|----------|-----------|------------------------------------------|
| 10       | Movement  | Apply input → velocity → position        |
| 20       | Collision | Spatial grid broad phase → AABB narrow   |
| 25       | Combat    | Weapon cooldown, bullet spawn, damage    |
| 30       | Bullet    | Remove off-screen bullets                |
| 100      | Cleanup   | Remove dead non-player entities          |

### Network Protocol

All messages are JSON over WebSocket:

```json
// Client → Server: Player input
{ "type": "input", "payload": { "move_x": 1, "move_y": 0, "aim_angle": 1.57, "shooting": true, "seq": 42 } }

// Server → Client: Game snapshot
{ "type": "snapshot", "payload": { "tick": 1234, "players": [...], "bullets": [...], "walls": [...] } }
```

### Performance

- Server: 20 Hz tick rate, O(n) spatial collision, minimal allocations per tick
- Client: 60 fps rendering, interpolation buffer, particle pooling
- Network: ~50 bytes per input, ~500 bytes per snapshot (4 players)

## Extending the Engine

The ECS architecture makes it easy to add new game mechanics:

1. **New Component** — Add a struct in `server/components/` implementing `Component` interface
2. **New System** — Add a file in `server/systems/` implementing `System` interface
3. **Register** — Add to room's world in `server/network/room.go`

Example: Adding a shield power-up would require a `ShieldComponent`, a `ShieldSystem` that checks collision events, and a spawner system.

## License

MIT License - see [LICENSE](LICENSE) for details.
