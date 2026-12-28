package api

import (
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// SSEClient represents a connected SSE client.
type SSEClient struct {
	conn *websocket.Conn
}

// SSEHub maintains a set of active SSE clients and broadcasts events to them.
type SSEHub struct {
	clients map[*SSEClient]bool
	mu      sync.Mutex
}

// newSSEHub creates a new SSE hub.
func newSSEHub() *SSEHub {
	return &SSEHub{
		clients: make(map[*SSEClient]bool),
	}
}

// registerClient adds a new SSE client to the hub.
func (h *SSEHub) registerClient(c *SSEClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = true
}

// unregisterClient removes an SSE client from the hub.
func (h *SSEHub) unregisterClient(c *SSEClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, c)
}

// broadcastEvent sends an event to all connected SSE clients.
func (h *SSEHub) broadcastEvent(event []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		if err := c.conn.WriteMessage(websocket.TextMessage, event); err != nil {
			_ = c.conn.Close()
			delete(h.clients, c)
		}
	}
}

// SSEHandler handles SSE connections at /api/v1/events/sse.
func SSEHandler(hub *SSEHub, w http.ResponseWriter, r *http.Request) {
	upgrader := &websocket.Upgrader{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		CheckOrigin:     func(r *http.Request) bool { return true },
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "Failed to upgrade connection", http.StatusInternalServerError)
		return
	}

	client := &SSEClient{conn: conn}
	hub.registerClient(client)
	defer hub.unregisterClient(client)

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}
		// Ignore incoming messages; SSE is client-push only.
		_ = msg
	}
}

// publishNewEvent broadcasts a new event to all connected SSE clients.
func publishNewEvent(hub *SSEHub, event []byte) {
	hub.broadcastEvent(event)
}

// Ensure SSEHub satisfies the necessary interface constraints.
var _ = (&SSEHub{}).registerClient //nolint:staticcheck
