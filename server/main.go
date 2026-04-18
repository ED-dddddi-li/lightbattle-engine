package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/lightbattle/engine/server/gameloop"
	"github.com/lightbattle/engine/server/network"
)

func main() {
	fmt.Println("===========================================")
	fmt.Println("   LightBattle Engine v1.0")
	fmt.Println("   Multiplayer Tank Battle Server")
	fmt.Println("===========================================")

	server := network.NewServer()

	// Start the game loop (20 ticks/sec).
	gl := gameloop.NewGameLoop(server)
	go gl.Run()

	// Start the state sync broadcaster (20Hz, same as tick).
	sync := network.NewSyncManager(server, 50*time.Millisecond)
	go sync.Start()

	// Serve static frontend files.
	fs := http.FileServer(http.Dir("../client"))
	http.Handle("/", fs)

	// WebSocket endpoint.
	http.HandleFunc("/ws", server.HandleWebSocket)

	addr := ":8080"
	fmt.Printf("\n[Server] Listening on http://localhost%s\n", addr)
	fmt.Println("[Server] WebSocket endpoint: ws://localhost:8080/ws")
	fmt.Println("[Server] Open the client in your browser to play!")
	fmt.Println()

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
