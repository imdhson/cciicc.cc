package types

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var (
	ws_hub     *Ws_Hub
	ws_hubOnce sync.Once
)

// Ws_Client represents an individual WebSocket connection.
type Ws_Client struct {
	Conn      *websocket.Conn
	Send      chan []byte
	SpaceID   string
	IsHost    bool
	closeOnce sync.Once
}

// CloseSend safely closes the Send channel at most once.
func (c *Ws_Client) CloseSend() {
	c.closeOnce.Do(func() {
		close(c.Send)
	})
}

// Ws_Space manages WebSocket clients belonging to one space.
type Ws_Space struct {
	Space_id   string
	Ws_clients map[*Ws_Client]bool
	Mu         sync.Mutex
}

// Ws_Hub manages WebSocket connections for all spaces.
// Lock ordering rule: always acquire h.Mu before ws_space.Mu.
type Ws_Hub struct {
	Ws_spaces map[string]*Ws_Space
	Mu        sync.Mutex
}

func GetInstance_ws_hub() *Ws_Hub {
	ws_hubOnce.Do(func() {
		ws_hub = &Ws_Hub{
			Ws_spaces: make(map[string]*Ws_Space),
		}
	})
	return ws_hub
}

// Ws_GetOrCreateSpace returns an existing ws_space or creates a new one.
func (h *Ws_Hub) Ws_GetOrCreateSpace(space_id string) *Ws_Space {
	h.Mu.Lock()
	defer h.Mu.Unlock()

	if ws_space, exists := h.Ws_spaces[space_id]; exists {
		return ws_space
	}

	ws_space := &Ws_Space{
		Space_id:   space_id,
		Ws_clients: make(map[*Ws_Client]bool),
	}
	h.Ws_spaces[space_id] = ws_space
	return ws_space
}

// RegisterClient adds a client to a space if below MAX_WS_CLIENTS_PER_SPACE.
func (h *Ws_Hub) RegisterClient(space_id string, ws_client *Ws_Client) (*Ws_Space, int, bool) {
	ws_space := h.Ws_GetOrCreateSpace(space_id)
	ws_space.Mu.Lock()
	defer ws_space.Mu.Unlock()

	if len(ws_space.Ws_clients) >= MAX_WS_CLIENTS_PER_SPACE {
		return ws_space, len(ws_space.Ws_clients), false
	}

	ws_space.Ws_clients[ws_client] = true
	return ws_space, len(ws_space.Ws_clients), true
}

// UnregisterClient removes a client from ws_space and returns the remaining online count.
func (h *Ws_Hub) UnregisterClient(ws_space *Ws_Space, ws_client *Ws_Client) int {
	ws_space.Mu.Lock()
	if _, ok := ws_space.Ws_clients[ws_client]; ok {
		delete(ws_space.Ws_clients, ws_client)
		ws_client.CloseSend()
	}
	count := len(ws_space.Ws_clients)
	ws_space.Mu.Unlock()
	return count
}

// GetOnlineCount returns the current number of active WebSocket clients in a space.
func (h *Ws_Hub) GetOnlineCount(space_id string) int {
	h.Mu.Lock()
	ws_space, exists := h.Ws_spaces[space_id]
	h.Mu.Unlock()
	if !exists {
		return 0
	}
	ws_space.Mu.Lock()
	count := len(ws_space.Ws_clients)
	ws_space.Mu.Unlock()
	return count
}

// BroadcastPresence broadcasts the latest online participant count to everyone in the space.
func (h *Ws_Hub) BroadcastPresence(ws_space *Ws_Space, count int) {
	payload := New_Sp_ws_type_presence(count)
	encoded, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.Broadcast(encoded, ws_space)
}

// BroadcastJSON marshals payload and broadcasts it to all clients in space_id.
func (h *Ws_Hub) BroadcastJSON(space_id string, payload interface{}) error {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	ws_space := h.Ws_GetOrCreateSpace(space_id)
	h.Broadcast(encoded, ws_space)
	return nil
}

// Ws_RemoveSpace removes a ws_space and closes all connected clients.
func (h *Ws_Hub) Ws_RemoveSpace(space_id string) {
	h.Mu.Lock()
	ws_space, exists := h.Ws_spaces[space_id]
	if !exists {
		h.Mu.Unlock()
		return
	}
	delete(h.Ws_spaces, space_id)
	h.Mu.Unlock()

	ws_space.Mu.Lock()
	for ws_client := range ws_space.Ws_clients {
		delete(ws_space.Ws_clients, ws_client)
		ws_client.CloseSend()
		_ = ws_client.Conn.Close()
	}
	ws_space.Mu.Unlock()

	log.Printf("웹소켓 spaceid: %s가 삭제되었습니다.", space_id)
}

// Ws_NotifyAndRemoveSpace broadcasts a space_closed event before disconnecting all clients.
func (h *Ws_Hub) Ws_NotifyAndRemoveSpace(space_id string, reason string) {
	h.Mu.Lock()
	ws_space, exists := h.Ws_spaces[space_id]
	if !exists {
		h.Mu.Unlock()
		return
	}
	delete(h.Ws_spaces, space_id)
	h.Mu.Unlock()

	closedPayload, _ := json.Marshal(New_Sp_ws_type_space_closed(reason))

	ws_space.Mu.Lock()
	for ws_client := range ws_space.Ws_clients {
		if len(closedPayload) > 0 {
			select {
			case ws_client.Send <- closedPayload:
			default:
			}
		}
		delete(ws_space.Ws_clients, ws_client)
		ws_client.CloseSend()
	}
	ws_space.Mu.Unlock()

	log.Printf("웹소켓 spaceid: %s가 종료 통지 후 삭제되었습니다.", space_id)
}

// ReadPump consumes control/pong frames and detects client disconnects cleanly.
func (h *Ws_Hub) ReadPump(ws_client *Ws_Client, ws_space *Ws_Space) {
	defer func() {
		remaining := h.UnregisterClient(ws_space, ws_client)
		_ = ws_client.Conn.Close()
		if remaining > 0 {
			h.BroadcastPresence(ws_space, remaining)
		}
	}()

	ws_client.Conn.SetReadLimit(WS_MAX_MESSAGE_BYTES)
	_ = ws_client.Conn.SetReadDeadline(time.Now().Add(WS_PONG_WAIT_SECONDS * time.Second))
	ws_client.Conn.SetPongHandler(func(string) error {
		_ = ws_client.Conn.SetReadDeadline(time.Now().Add(WS_PONG_WAIT_SECONDS * time.Second))
		return nil
	})

	for {
		if _, _, err := ws_client.Conn.ReadMessage(); err != nil {
			break
		}
		_ = ws_client.Conn.SetReadDeadline(time.Now().Add(WS_PONG_WAIT_SECONDS * time.Second))
	}
}

// WritePump sends queued messages and periodic keepalive pings to the client.
func (h *Ws_Hub) WritePump(ws_client *Ws_Client, ws_space *Ws_Space) {
	ticker := time.NewTicker(WS_PING_INTERVAL_SECONDS * time.Second)
	defer func() {
		ticker.Stop()
		remaining := h.UnregisterClient(ws_space, ws_client)
		_ = ws_client.Conn.Close()
		if remaining > 0 {
			h.BroadcastPresence(ws_space, remaining)
		}
	}()

	for {
		select {
		case message, ok := <-ws_client.Send:
			_ = ws_client.Conn.SetWriteDeadline(time.Now().Add(WS_WRITE_WAIT_SECONDS * time.Second))
			if !ok {
				_ = ws_client.Conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
				return
			}

			w, err := ws_client.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			if _, err := w.Write(message); err != nil {
				_ = w.Close()
				return
			}
			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			_ = ws_client.Conn.SetWriteDeadline(time.Now().Add(WS_WRITE_WAIT_SECONDS * time.Second))
			if err := ws_client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Broadcast sends a message to all connected clients in ws_space.
func (h *Ws_Hub) Broadcast(message []byte, ws_space *Ws_Space) {
	ws_space.Mu.Lock()
	defer ws_space.Mu.Unlock()
	for ws_client := range ws_space.Ws_clients {
		select {
		case ws_client.Send <- message:
		default:
			log.Println("ws client slow/closed, disconnecting")
			delete(ws_space.Ws_clients, ws_client)
			ws_client.CloseSend()
		}
	}
}
