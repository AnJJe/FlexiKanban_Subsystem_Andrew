package websocket

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Event is a lightweight message sent to websocket clients.
type Event struct {
	Type      string                 `json:"type"`
	ProjectID string                 `json:"project_id,omitempty"`
	BoardID   string                 `json:"board_id,omitempty"`
	EntityID  string                 `json:"entity_id,omitempty"`
	ActorID   string                 `json:"actor_id,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// NewEvent builds a websocket event with UTC timestamp.
func NewEvent(eventType, projectID, boardID, entityID, actorID string, data map[string]interface{}) Event {
	return Event{
		Type:      eventType,
		ProjectID: projectID,
		BoardID:   boardID,
		EntityID:  entityID,
		ActorID:   actorID,
		Timestamp: time.Now().UTC(),
		Data:      data,
	}
}

func NewModerationEvent(eventType string, projectID, boardID, entityID, actorID uuid.UUID) Event {
	return NewEvent(
		eventType,
		uuidToString(projectID),
		uuidToString(boardID),
		uuidToString(entityID),
		uuidToString(actorID),
		map[string]interface{}{"moderation": true},
	)
}

func uuidToString(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}

// Hub keeps track of websocket clients grouped by room.
type Hub struct {
	mu    sync.RWMutex
	rooms map[string]map[*Client]struct{}
}

// NewHub constructs a websocket hub.
func NewHub() *Hub {
	return &Hub{
		rooms: make(map[string]map[*Client]struct{}),
	}
}

// ProjectRoom returns a room key for a project.
func ProjectRoom(projectID string) string {
	return "project:" + projectID
}

// BoardRoom returns a room key for a board.
func BoardRoom(boardID string) string {
	return "board:" + boardID
}

// UserRoom returns a room key for a specific user websocket audience.
func UserRoom(userID string) string {
	return "user:" + userID
}

// ChatRoom returns a room key for a chat.
func ChatRoom(chatID string) string {
	return "chat:" + chatID
}

// Join registers a client in a room.
func (h *Hub) Join(room string, c *Client) {
	if h == nil || c == nil || room == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[room] == nil {
		h.rooms[room] = make(map[*Client]struct{})
	}
	h.rooms[room][c] = struct{}{}
}

// Leave removes a client from a room.
func (h *Hub) Leave(room string, c *Client) {
	if h == nil || c == nil || room == "" {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	clients, ok := h.rooms[room]
	if !ok {
		return
	}
	delete(clients, c)
	if len(clients) == 0 {
		delete(h.rooms, room)
	}
}

// Broadcast sends a raw payload to all clients in a room.
func (h *Hub) Broadcast(room string, payload []byte) {
	if h == nil || room == "" || len(payload) == 0 {
		return
	}
	h.mu.RLock()
	clients := h.rooms[room]
	if len(clients) == 0 {
		h.mu.RUnlock()
		return
	}
	snapshot := make([]*Client, 0, len(clients))
	for c := range clients {
		snapshot = append(snapshot, c)
	}
	h.mu.RUnlock()

	for _, c := range snapshot {
		if !c.Enqueue(payload) {
			h.Leave(room, c)
			c.Close()
		}
	}
}

// BroadcastJSON marshals the payload and broadcasts it.
func (h *Hub) BroadcastJSON(room string, payload interface{}) {
	if h == nil || room == "" || payload == nil {
		return
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.Broadcast(room, encoded)
}
