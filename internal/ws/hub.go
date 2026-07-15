package ws

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/google/uuid"
)

type Broadcaster interface {
	Broadcast(roomID uuid.UUID, event Event)
}

type Hub struct {
	mu      sync.RWMutex
	clients map[uuid.UUID]map[*Client]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: make(map[uuid.UUID]map[*Client]struct{})}
}

func (h *Hub) Register(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	roomClients := h.clients[client.RoomID]
	if roomClients == nil {
		roomClients = make(map[*Client]struct{})
		h.clients[client.RoomID] = roomClients
	}
	roomClients[client] = struct{}{}
}

func (h *Hub) Unregister(client *Client) {
	removed := false
	h.mu.Lock()
	if roomClients, exists := h.clients[client.RoomID]; exists {
		if _, exists := roomClients[client]; exists {
			delete(roomClients, client)
			close(client.send)
			removed = true
		}
		if len(roomClients) == 0 {
			delete(h.clients, client.RoomID)
		}
	}
	h.mu.Unlock()

	if removed && client.conn != nil {
		_ = client.conn.Close()
	}
}

func (h *Hub) Broadcast(roomID uuid.UUID, event Event) {
	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf("marshal websocket event %q: %v", event.Type, err)
		return
	}

	stale := make([]*Client, 0)
	h.mu.RLock()
	for client := range h.clients[roomID] {
		select {
		case client.send <- payload:
		default:
			stale = append(stale, client)
		}
	}
	h.mu.RUnlock()

	for _, client := range stale {
		h.Unregister(client)
	}
}

func (h *Hub) ConnectionCount(roomID uuid.UUID) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[roomID])
}
