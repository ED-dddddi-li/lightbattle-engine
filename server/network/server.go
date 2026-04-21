package network

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/lightbattle/engine/server/ecs"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

type Client struct {
	ID       string
	Name     string
	TankType string
	Conn     *websocket.Conn
	EntityID ecs.EntityID
	Room     *Room
	send     chan Message
	mu       sync.Mutex
}

func NewClient(id string, conn *websocket.Conn) *Client {
	return &Client{
		ID:   id,
		Conn: conn,
		send: make(chan Message, 64),
	}
}

func (c *Client) Send(msg Message) {
	select {
	case c.send <- msg:
	default:
		log.Printf("[Client %s] send buffer full, dropping message", c.ID)
	}
}

func (c *Client) WritePump() {
	defer c.Conn.Close()
	for msg := range c.send {
		c.mu.Lock()
		data, err := json.Marshal(msg)
		if err != nil {
			c.mu.Unlock()
			log.Printf("[Client %s] marshal error: %v", c.ID, err)
			continue
		}
		err = c.Conn.WriteMessage(websocket.TextMessage, data)
		c.mu.Unlock()
		if err != nil {
			log.Printf("[Client %s] write error: %v", c.ID, err)
			return
		}
	}
}

func (c *Client) Close() {
	close(c.send)
}

type Server struct {
	mu       sync.RWMutex
	rooms    map[string]*Room
	clientID uint64
}

func NewServer() *Server {
	return &Server{
		rooms: make(map[string]*Room),
	}
}

// FindOrCreateRoom finds a room with the requested map, or creates one.
func (s *Server) FindOrCreateRoom(mapID string) *Room {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Try to find a non-full room with the same map.
	for _, room := range s.rooms {
		if room.MapID == mapID && !room.IsFull() {
			return room
		}
	}

	// Create new room with requested map.
	id := fmt.Sprintf("room_%d", len(s.rooms)+1)
	room := NewRoom(id, mapID)
	s.rooms[id] = room
	log.Printf("[Server] Created room: %s (map=%s)", id, mapID)
	return room
}

func (s *Server) GetRooms() []*Room {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*Room, 0, len(s.rooms))
	for _, r := range s.rooms {
		result = append(result, r)
	}
	return result
}

func (s *Server) RemoveEmptyRooms() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, room := range s.rooms {
		if room.IsEmpty() {
			delete(s.rooms, id)
			log.Printf("[Server] Removed empty room: %s", id)
		}
	}
}

func (s *Server) NextClientID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.clientID++
	return fmt.Sprintf("client_%d", s.clientID)
}

func (s *Server) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[Server] upgrade error: %v", err)
		return
	}

	clientID := s.NextClientID()
	client := NewClient(clientID, conn)

	go client.WritePump()

	// Send game config (available maps and tank types) immediately on connect.
	client.Send(Message{
		Type: MsgGameConfig,
		Payload: GameConfigPayload{
			Maps:      MapList(),
			TankTypes: TankTypeList(),
		},
	})

	defer func() {
		if client.Room != nil {
			client.Room.RemoveClient(client.ID)
			client.Room.Broadcast(Message{
				Type:    MsgPlayerLeave,
				Payload: map[string]string{"client_id": client.ID, "name": client.Name},
			})
		}
		client.Close()
		s.RemoveEmptyRooms()
	}()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("[Client %s] read error: %v", clientID, err)
			}
			return
		}

		var msg Message
		if err := json.Unmarshal(data, &msg); err != nil {
			log.Printf("[Client %s] bad message: %v", clientID, err)
			continue
		}

		switch msg.Type {
		case MsgJoin:
			s.handleJoin(client, msg)
		case MsgInput:
			s.handleInput(client, msg)
		}
	}
}

func (s *Server) handleJoin(client *Client, msg Message) {
	payloadBytes, _ := json.Marshal(msg.Payload)
	var join JoinPayload
	json.Unmarshal(payloadBytes, &join)

	if join.Name == "" {
		join.Name = "Player"
	}
	if join.MapID == "" {
		join.MapID = "classic"
	}
	if join.TankType == "" {
		join.TankType = "standard"
	}

	room := s.FindOrCreateRoom(join.MapID)
	tank, err := room.AddClient(client, join.Name, join.TankType)
	if err != nil {
		log.Printf("[Server] join error: %v", err)
		return
	}
	client.Room = room

	client.Send(Message{
		Type: MsgWelcome,
		Payload: WelcomePayload{
			ClientID: client.ID,
			EntityID: uint64(tank.ID),
			MapW:     1200,
			MapH:     800,
			MapID:    room.MapID,
			TankType: join.TankType,
		},
	})

	room.Broadcast(Message{
		Type:    MsgPlayerJoin,
		Payload: map[string]string{"client_id": client.ID, "name": join.Name},
	})
}

func (s *Server) handleInput(client *Client, msg Message) {
	if client.Room == nil {
		return
	}
	payloadBytes, _ := json.Marshal(msg.Payload)
	var input InputPayload
	json.Unmarshal(payloadBytes, &input)
	client.Room.ApplyInput(client.ID, input)
}
