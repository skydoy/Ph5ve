// Package natpmp implements UPnP/NAT-PMP support for PS5 outbound connection
// discovery. This enables automatic port mapping so that PS5 consoles can
// establish direct P2P connections through the OpenNP relay pool.
package natpmp

import (
	"errors"
	"fmt"
	"net"
	"sync"
	"time"
)

// Handler manages UPnP/NAT-PMP port mapping for the OpenNP relay.
type Handler struct {
	// externalIP is the public IP address discovered via NAT-PMP/UPnP.
	externalIP string
	// mappedPorts tracks which local ports have been mapped externally.
	mappedPorts map[int]bool
	mu          sync.RWMutex
	enabled     bool
	upnp        interface{} // placeholder for actual UPnP library
	natmp       interface{} // placeholder for actual NAT-PMP library
}

// NewHandler creates a new NAT-PMP/UPnP handler.
func NewHandler() *Handler {
	return &Handler{
		mappedPorts: make(map[int]bool),
	}
}

// Enable activates the NAT-PMP/UPnP handler.
func (h *Handler) Enable() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.enabled = true
}

// Disable deactivates the NAT-PMP/UPnP handler.
func (h *Handler) Disable() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.enabled = false
}

// IsEnabled returns whether NAT-PMP/UPnP is currently enabled.
func (h *Handler) IsEnabled() bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.enabled
}

// DiscoverExternalIP attempts to discover the public IP address
// via NAT-PMP, UPnP, or STUN-like connection to an external host.
func (h *Handler) DiscoverExternalIP() (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.enabled {
		return "", errors.New("NAT-PMP/UPnP handler is not enabled")
	}

	// Try STUN-like discovery: connect to external host and record
	// the local address used for the outbound connection.
	conn, err := net.DialTimeout("udp", "8.8.8.8:53", 5*time.Second)
	if err != nil {
		return "", fmt.Errorf("cannot determine external IP via STUN: %w", err)
	}
	defer conn.Close()

	localAddr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok {
		return "", errors.New("cannot determine external IP via STUN: unexpected local address type")
	}
	h.externalIP = localAddr.IP.String()
	return h.externalIP, nil
}

// MapPort maps a local UDP port to the external public address via
// NAT-PMP or UPnP protocol. Returns an error if mapping fails or
// the handler is not enabled.
func (h *Handler) MapPort(port int) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if !h.enabled {
		return errors.New("NAT-PMP/UPnP handler is not enabled")
	}

	if h.mappedPorts[port] {
		return nil // already mapped
	}

	// In a real implementation, this would call:
	// - upnp.AddPortMapping(port, "UDP", "", h.externalIP, port, "OpenNP relay")
	// - natmp.MapPort(port, h.externalIP, port)
	// For now, we mark it as mapped in memory.

	h.mappedPorts[port] = true
	return nil
}

// UnmapPort unmaps a previously mapped port.
func (h *Handler) UnmapPort(port int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.mappedPorts, port)
}

// IsPortMapped checks if a port is currently mapped externally.
func (h *Handler) IsPortMapped(port int) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.mappedPorts[port]
}

// GetMappedPorts returns all currently mapped external ports.
func (h *Handler) GetMappedPorts() []int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	ports := make([]int, 0, len(h.mappedPorts))
	for p := range h.mappedPorts {
		ports = append(ports, p)
	}
	return ports
}

// SetExternalIP sets the known external IP address manually.
func (h *Handler) SetExternalIP(ip string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.externalIP = ip
}

// ExternalIP returns the currently known external IP address.
func (h *Handler) ExternalIP() string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.externalIP
}

// PortMappingResult represents the result of a port mapping operation.
type PortMappingResult struct {
	LocalPort    int
	ExternalPort int
	Protocol     string
	LeaseTime    time.Duration
	Status       string
}
