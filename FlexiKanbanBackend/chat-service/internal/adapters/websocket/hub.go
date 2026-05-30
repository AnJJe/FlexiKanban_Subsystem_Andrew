package websocket

import (
	"encoding/json"
	"sync"
)

// Hub - центр управления вебсокет клиентами по комнатам.
type Hub struct {
	// mu - защита карты комнат.
	mu sync.RWMutex
	// rooms - карта: комната -> список клиентов.
	rooms map[string]map[*Client]struct{}
	// roomInfo - метаданные активных chat-комнат.
	roomInfo map[string]RoomInfo
}

// RoomInfo describes an active websocket room bound to a specific chat.
type RoomInfo struct {
	Room     string
	ChatID   string
	ChatType string
}

// NewHub - создает новый хаб.
func NewHub() *Hub {
	return &Hub{
		rooms:    make(map[string]map[*Client]struct{}),
		roomInfo: make(map[string]RoomInfo),
	}
}

// ChatRoom - формирует ключ комнаты для чата.
func ChatRoom(chatID string) string {
	return "chat:" + chatID
}

// Join - регистрирует клиента в комнате.
func (h *Hub) Join(room string, c *Client) {
	if h == nil || c == nil || room == "" {
		return
	}
	// Добавляем клиента в нужную комнату.
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[room] == nil {
		h.rooms[room] = make(map[*Client]struct{})
	}
	h.rooms[room][c] = struct{}{}
}

// SetRoomInfo stores chat metadata for a room.
func (h *Hub) SetRoomInfo(room string, info RoomInfo) {
	if h == nil || room == "" {
		return
	}
	info.Room = room
	h.mu.Lock()
	defer h.mu.Unlock()
	h.roomInfo[room] = info
}

// Leave - удаляет клиента из комнаты.
func (h *Hub) Leave(room string, c *Client) {
	if h == nil || c == nil || room == "" {
		return
	}
	// Удаляем клиента и очищаем пустую комнату.
	h.mu.Lock()
	defer h.mu.Unlock()
	clients, ok := h.rooms[room]
	if !ok {
		return
	}
	delete(clients, c)
	if len(clients) == 0 {
		delete(h.rooms, room)
		delete(h.roomInfo, room)
	}
}

// Broadcast - отправляет сырой пейлоад всем клиентам комнаты.
func (h *Hub) Broadcast(room string, payload []byte) {
	if h == nil || room == "" || len(payload) == 0 {
		return
	}
	// Снимаем снимок клиентов, чтобы не держать блокировку при отправке.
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
			// Если клиент не принимает, удаляем его.
			h.Leave(room, c)
			c.Close()
		}
	}
}

// BroadcastJSON - маршалит пейлоад в JSON и отправляет в комнату.
func (h *Hub) BroadcastJSON(room string, payload any) {
	if h == nil || room == "" || payload == nil {
		return
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.Broadcast(room, encoded)
}

// Snapshot returns a copy of current room clients for personalized fan-out.
func (h *Hub) Snapshot(room string) []*Client {
	if h == nil || room == "" {
		return nil
	}
	h.mu.RLock()
	clients := h.rooms[room]
	if len(clients) == 0 {
		h.mu.RUnlock()
		return nil
	}
	snapshot := make([]*Client, 0, len(clients))
	for c := range clients {
		snapshot = append(snapshot, c)
	}
	h.mu.RUnlock()
	return snapshot
}

// Rooms returns a snapshot of active rooms with chat metadata.
func (h *Hub) Rooms() []RoomInfo {
	if h == nil {
		return nil
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	if len(h.roomInfo) == 0 {
		return nil
	}
	out := make([]RoomInfo, 0, len(h.roomInfo))
	for room, info := range h.roomInfo {
		if len(h.rooms[room]) == 0 {
			continue
		}
		info.Room = room
		out = append(out, info)
	}
	return out
}
