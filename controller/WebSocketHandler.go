package controller

import (
	"encoding/json"
	"net/http"

	"cciicc/service"
	"cciicc/types"

	"github.com/gorilla/websocket"
)

func WebSocketHandler(h *types.Ws_Hub, w http.ResponseWriter, r *http.Request) {
	user, ok := RequireSession(r)
	if !ok {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	spaceSnapshot, exists := service.GetSpaceSnapshot(user.User_related_spaceid)
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin:     AllowedOrigin,
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		service.ErrHandler(err, "websocket upgrader")
		return
	}

	ws_client := &types.Ws_Client{
		Conn:    conn,
		Send:    make(chan []byte, 256),
		SpaceID: user.User_related_spaceid,
		IsHost:  user.User_isHost,
	}

	ws_space, onlineCount, registered := h.RegisterClient(user.User_related_spaceid, ws_client)
	if !registered {
		_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseTryAgainLater, "space is full"))
		_ = conn.Close()
		return
	}

	// Queue initial full space snapshot through WritePump (single writer goroutine prevents concurrent writes)
	initPayload := types.New_Sp_ws_type_init(spaceSnapshot, onlineCount)
	if initBytes, err := json.Marshal(initPayload); err == nil {
		select {
		case ws_client.Send <- initBytes:
		default:
		}
	}

	go h.WritePump(ws_client, ws_space)
	go h.ReadPump(ws_client, ws_space)

	// Notify everyone in the space about the updated online participant count
	h.BroadcastPresence(ws_space, onlineCount)
}
