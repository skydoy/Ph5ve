package np

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// HandleSSEEvents handles SSE connections for /events/sse.
// The query string should include ?user_id=<id> to subscribe to events for that account.
//
// The connection registry, event loop, event type and JSON helpers live in
// np.go (sseConnection, npEvent, Hub.sseEventLoop, stringifyMap); this file
// only holds the HTTP handler and registration helpers.
func HandleSSEEvents(hub *Hub, w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id query parameter is required", http.StatusBadRequest)
		return
	}

	// Create SSE connection
	conn := &sseConnection{
		id: hex.EncodeToString([]byte(time.Now().UTC().String()[:16])),
	}
	// Set headers for SSE
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	conn.writer = bufio.NewWriterSize(w, 32768)

	hub.sseMu.Lock()
	if hub.sseConns[userID] == nil {
		hub.sseConns[userID] = make(map[*sseConnection]bool)
	}
	hub.sseConns[userID][conn] = true
	hub.sseMu.Unlock()

	// Write initial comment to keep connection alive
	_, _ = fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	// Keep the connection alive until client disconnects
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-r.Context().Done():
				return
			default:
				flusher.Flush()
				time.Sleep(15 * time.Second)
			}
		}
	}()

	// Read loop to keep connection alive (prevent timeout)
	_, _ = io.Copy(io.Discard, r.Body)

	// On disconnect, remove from connections
	hub.sseMu.Lock()
	delete(hub.sseConns[userID], conn)
	if len(hub.sseConns[userID]) == 0 {
		delete(hub.sseConns, userID)
	}
	hub.sseMu.Unlock()

	_ = <-done
}

// PublishNewEvent publishes an event to all SSE connections for the given account.
func PublishNewEvent(hub *Hub, kind string, accountID string, data map[string]any) {
	if hub == nil {
		return
	}
	hub.PublishNewEvent(kind, accountID, data)
}

// subscribeNewEvents is a helper that registers an SSE connection for a user.
// It returns the sseConnection that can be used to manage the connection.
func subscribeNewEvents(hub *Hub, userID string) *sseConnection {
	hub.sseMu.Lock()
	if hub.sseConns[userID] == nil {
		hub.sseConns[userID] = make(map[*sseConnection]bool)
	}
	conn := &sseConnection{
		id: hex.EncodeToString([]byte(time.Now().UTC().String()[:16])),
	}
	hub.sseConns[userID][conn] = true
	hub.sseMu.Unlock()
	return conn
}

// removeSSEConnection removes an SSE connection from the hub.
func removeSSEConnection(hub *Hub, userID string, conn *sseConnection) {
	hub.sseMu.Lock()
	delete(hub.sseConns[userID], conn)
	if len(hub.sseConns[userID]) == 0 {
		delete(hub.sseConns, userID)
	}
	hub.sseMu.Unlock()
}

// addRoutesSSE adds SSE and event polling routes to the mux.
func addRoutesSSE(mux *http.ServeMux, prefix string, hub *Hub) {
	p := strings.TrimSuffix(prefix, "/") + "/"
	mux.HandleFunc(p+"events", hub.handleEventsPolling)
	mux.HandleFunc(p+"events/sse", func(w http.ResponseWriter, r *http.Request) {
		HandleSSEEvents(hub, w, r)
	})
}
