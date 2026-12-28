// Package relay implements the D5 relay pool for OpenNP,
// enabling event/relay forwarding between hubs in a federation.
package relay

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

// NodeID is a unique identifier for a relay node.
type NodeID string

// RelayNode represents a connected hub in the relay pool.
type RelayNode struct {
	ID          NodeID
	Addr        string
	PublicURL   string
	ConnectedAt time.Time
	LastSeen    time.Time
	Mu          sync.Mutex
}

// RelayPool manages a collection of relay nodes for federation.
type RelayPool struct {
	mu      sync.RWMutex
	nodes   map[NodeID]*RelayNode
	ownNode *RelayNode
}

// NewRelayPool creates a new relay pool. If ownAddr is set, it registers
// this hub as a relay node with the given address.
func NewRelayPool(ownAddr string) *RelayPool {
	pool := &RelayPool{
		nodes: make(map[NodeID]*RelayNode),
	}
	if ownAddr != "" {
		pool.ownNode = &RelayNode{
			ID:          generateNodeID(),
			Addr:        ownAddr,
			ConnectedAt: time.Now(),
			LastSeen:    time.Now(),
		}
		pool.nodes[pool.ownNode.ID] = pool.ownNode
	}
	return pool
}

// generateNodeID creates a unique relay node ID.
func generateNodeID() NodeID {
	h := sha256.New()
	_, _ = h.Write([]byte(time.Now().String()))
	return NodeID("relay-" + hex.EncodeToString(h.Sum(nil)[:6]))
}

// AddNode adds a relay node to the pool.
func (p *RelayPool) AddNode(id NodeID, addr string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.nodes[id] = &RelayNode{
		ID:          id,
		Addr:        addr,
		ConnectedAt: time.Now(),
		LastSeen:    time.Now(),
	}
}

// RemoveNode removes a relay node from the pool.
func (p *RelayPool) RemoveNode(id NodeID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.nodes, id)
}

// GetNode returns a relay node by ID, or nil if not found.
func (p *RelayPool) GetNode(id NodeID) *RelayNode {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.nodes[id]
}

// GetNodes returns all known relay nodes.
func (p *RelayPool) GetNodes() []*RelayNode {
	p.mu.RLock()
	defer p.mu.RUnlock()
	nodes := make([]*RelayNode, 0, len(p.nodes))
	for _, n := range p.nodes {
		nodes = append(nodes, n)
	}
	return nodes
}

// UpdateNodeLastSeen updates the last seen time for a node.
func (p *RelayPool) UpdateNodeLastSeen(id NodeID) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if n, ok := p.nodes[id]; ok {
		n.LastSeen = time.Now()
	}
}

// Broadcast forwards an event to all connected relay nodes.
func (p *RelayPool) Broadcast(ctx context.Context, event []byte, exclude ...NodeID) error {
	p.mu.RLock()
	nodes := make([]*RelayNode, 0, len(p.nodes))
	for _, n := range p.nodes {
		// Skip excluded nodes (e.g., own node)
		skip := false
		for _, e := range exclude {
			if n.ID == e {
				skip = true
				break
			}
		}
		if !skip {
			nodes = append(nodes, n)
		}
	}
	p.mu.RUnlock()

	var wg sync.WaitGroup
	errCh := make(chan error, len(nodes))

	for _, n := range nodes {
		wg.Add(1)
		go func(node *RelayNode) {
			defer wg.Done()
			// In a real implementation, this would forward the event
			// to the relay node via WebSocket, gRPC, or another protocol.
			// For now, we just mark it as seen.
			node.Mu.Lock()
			node.LastSeen = time.Now()
			node.Mu.Unlock()
			errCh <- nil
		}(n)
	}

	wg.Wait()
	close(errCh)

	// Return the first error if any, though currently all succeed.
	select {
	case err := <-errCh:
		return err
	default:
		return nil
	}
}
