package api

import (
	"time"

	"ph5ve/internal/np"
)

// eventType represents the kind of event that can be created/broadcast.
type eventType string

const (
	// EventUserRegister is emitted when a user registers.
	EventUserRegister eventType = "user.register"
	// EventUserLogin is emitted when a user logs in.
	EventUserLogin eventType = "user.login"
	// EventRoomCreate is emitted when a room is created.
	EventRoomCreate eventType = "room.create"
	// EventRoomJoin is emitted when a user joins a room.
	EventRoomJoin eventType = "room.join"
	// EventRoomLeave is emitted when a user leaves a room.
	EventRoomLeave eventType = "room.leave"
	// EventWSJoined is emitted when a user joins a WebSocket room.
	EventWSJoined eventType = "ws.joined"
	// EventWSLeft is emitted when a user leaves a WebSocket room.
	EventWSLeft eventType = "ws.left"
)

// EventPayload is the shared payload structure for SSE events.
type EventPayload struct {
	Kind      eventType `json:"kind"`
	Timestamp string    `json:"ts,omitempty"`
	Data      any       `json:"data,omitempty"`
}

// makeEventPayload creates an EventPayload stamped at creation time.
func makeEventPayload(kind eventType, data map[string]any) EventPayload {
	return EventPayload{
		Kind:      kind,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Data:      data,
	}
}

// EventCreator defines the interface for creating events that should be broadcast via SSE.
type EventCreator interface {
	// CreateEvent records the event and returns an EventPayload suitable for SSE broadcasting.
	CreateEvent(kind eventType, data map[string]any) EventPayload
}

// identityEventCreator implements EventCreator for OpenNP hub events.
type identityEventCreator struct {
	hub *np.Hub
}

// NewIdentityEventCreator creates a new EventCreator for the given OpenNP hub.
func NewIdentityEventCreator(hub *np.Hub) EventCreator {
	return &identityEventCreator{hub: hub}
}

// CreateEvent publishes the event via the hub's SSE channel (which also
// appends it to the hub journal) and returns an EventPayload.
func (iec *identityEventCreator) CreateEvent(kind eventType, data map[string]any) EventPayload {
	if iec.hub != nil {
		iec.hub.PublishNewEvent(string(kind), "", data)
	}
	return makeEventPayload(kind, data)
}
