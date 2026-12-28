// Package reputation implements reputation tracking for connected clients/peers
// in the OpenNP network. Peers are scored based on connection quality and
// signal delivery success rate.
package reputation

import (
	"sync"
	"time"
)

// Score represents a peer's reputation score, ranging from 0.0 (worst) to 1.0 (best).
type Score float64

// PeerProfile holds per-peer metadata used for reputation calculation.
type PeerProfile struct {
	PeerID      string
	Nick        string
	ConnQuality Score // 0.0 to 1.0, based on connection stability
	SignalRate  Score // 0.0 to 1.0, ratio of successful signals
	RelayCount  int   // number of relay hops participated in
	FirstSeen   time.Time
	LastSeen    time.Time
}

// ReputationTracker tracks reputation for all known peers in the network.
type ReputationTracker struct {
	mu      sync.RWMutex
	scores  map[string]*ScoreEntry
	profile map[string]*PeerProfile
}

// ScoreEntry wraps a reputation score with metadata.
type ScoreEntry struct {
	Score    Score
	LastSeen time.Time
}

// NewReputationTracker creates a new reputation tracker.
func NewReputationTracker() *ReputationTracker {
	return &ReputationTracker{
		scores:  make(map[string]*ScoreEntry),
		profile: make(map[string]*PeerProfile),
	}
}

// UpdatePeer updates the profile and recalculates the score for a peer.
func (rt *ReputationTracker) UpdatePeer(peerID, nick string, connQuality, signalRate float64) {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	profile, ok := rt.profile[peerID]
	if !ok {
		profile = &PeerProfile{
			PeerID:      peerID,
			Nick:        nick,
			FirstSeen:   time.Now(),
			LastSeen:    time.Now(),
			ConnQuality: Score(connQuality),
			SignalRate:  Score(signalRate),
		}
		rt.profile[peerID] = profile
	} else {
		profile.Nick = nick
		// Simple moving average for reputation components
		profile.ConnQuality = (profile.ConnQuality + Score(connQuality)) / 2
		profile.SignalRate = (profile.SignalRate + Score(signalRate)) / 2
		profile.LastSeen = time.Now()
	}

	// Recalculate the composite score
	rt.recalculateScore(peerID)
}

// recalculateScore computes the composite reputation score.
// Score = 0.6 * ConnQuality + 0.4 * SignalRate
func (rt *ReputationTracker) recalculateScore(peerID string) {
	profile, ok := rt.profile[peerID]
	if !ok {
		return
	}

	score := (profile.ConnQuality*0.6 + profile.SignalRate*0.4)
	if score > 1.0 {
		score = 1.0
	}

	rt.scores[peerID] = &ScoreEntry{
		Score:    score,
		LastSeen: time.Now(),
	}
}

// GetScore returns the reputation score for a peer, or 0 if unknown.
func (rt *ReputationTracker) GetScore(peerID string) Score {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	if entry, ok := rt.scores[peerID]; ok {
		return entry.Score
	}
	return 0
}

// GetProfile returns the peer profile for a peer.
func (rt *ReputationTracker) GetProfile(peerID string) (*PeerProfile, bool) {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	profile, ok := rt.profile[peerID]
	return profile, ok
}

// GetAllScores returns all known peer reputation scores.
func (rt *ReputationTracker) GetAllScores() map[string]Score {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	result := make(map[string]Score, len(rt.scores))
	for id, entry := range rt.scores {
		result[id] = entry.Score
	}
	return result
}

// GetAllProfiles returns all known peer profiles.
func (rt *ReputationTracker) GetAllProfiles() map[string]*PeerProfile {
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	result := make(map[string]*PeerProfile, len(rt.profile))
	for id, p := range rt.profile {
		result[id] = p
	}
	return result
}

// InvalidateOldScores removes scores for peers that haven't been seen
// within the given duration.
func (rt *ReputationTracker) InvalidateOldScores(maxAge time.Duration) {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	now := time.Now()
	for id, entry := range rt.scores {
		if now.Sub(entry.LastSeen) > maxAge {
			delete(rt.scores, id)
			delete(rt.profile, id)
		}
	}
}
