package aggregator

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/5Username/distributed-acoustic-telescope/mesh/internal/localize"
	"github.com/5Username/distributed-acoustic-telescope/mesh/internal/protocol"
)

// Cluster collects EventNotices and emits LocalizedEvents using the Go TDOA solver.

type Cluster struct {
	ID         string
	Window     time.Duration
	NodePositions map[string]localize.NodePos // known geometry in local meters
	OriginLat  float64
	OriginLon  float64
	MetersPerDeg float64 // rough conversion for demo display
	mu         sync.Mutex
	pending    []protocol.EventNotice
	seen       map[string]time.Time // duplicate suppression
}

func NewCluster(id string, window time.Duration) *Cluster {
	return &Cluster{
		ID:           id,
		Window:       window,
		NodePositions: make(map[string]localize.NodePos),
		MetersPerDeg: 111_320,
		pending:      make([]protocol.EventNotice, 0, 64),
		seen:         make(map[string]time.Time),
	}
}

func (c *Cluster) SetNodePosition(id string, x, y float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.NodePositions[id] = localize.NodePos{ID: id, X: x, Y: y}
}

func noticeKey(n protocol.EventNotice) string {
	return fmt.Sprintf("%s|%d|%s", n.NodeID, n.Timestamp/50, n.Class) // coarse bucket
}

func (c *Cluster) Ingest(n protocol.EventNotice) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	k := noticeKey(n)
	if _, ok := c.seen[k]; ok {
		return false // duplicate
	}
	c.seen[k] = time.Now()
	c.pending = append(c.pending, n)
	return true
}

func (c *Cluster) ForgetOldSeen(maxAge time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cutoff := time.Now().Add(-maxAge)
	for k, t := range c.seen {
		if t.Before(cutoff) {
			delete(c.seen, k)
		}
	}
}

// TryLocalize groups notices and runs the Go TDOA solver when geometry is known.
func (c *Cluster) TryLocalize() *protocol.LocalizedEvent {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.pending) < 3 {
		return nil
	}

	base := c.pending[0]
	var group []protocol.EventNotice
	for _, n := range c.pending {
		if n.Class == base.Class && abs64(n.Timestamp-base.Timestamp) < c.Window.Milliseconds() {
			group = append(group, n)
		}
	}
	if len(group) < 3 {
		return nil
	}

	// Build node list and synthetic TDOA from timestamps (structural)
	nodes := make([]localize.NodePos, 0, len(group))
	tdoa := make([]float64, 0, len(group))
	ref := group[0].Timestamp
	for _, n := range group {
		pos, ok := c.NodePositions[n.NodeID]
		if !ok {
			continue
		}
		nodes = append(nodes, pos)
		doa = append(tdoa, float64(n.Timestamp-ref)/1000.0)
	}
	if len(nodes) < 3 {
		// Drain unmatched
		c.pending = c.pending[len(group):]
		return nil
	}

	res, err := localize.Localize(nodes, tdoa, 343.0)
	c.pending = c.pending[len(group):]
	if err != nil {
		return nil
	}

	h := sha1.Sum([]byte(fmt.Sprintf("%s-%d-%s", c.ID, base.Timestamp, base.Class)))
	eid := hex.EncodeToString(h[:8])

	// Convert local meters to approximate lat/lon for dashboard demo
	lat := c.OriginLat + res.Y/c.MetersPerDeg
	lon := c.OriginLon + res.X/(c.MetersPerDeg*mathCos(c.OriginLat))

	return &protocol.LocalizedEvent{
		EventID:      eid,
		Class:        base.Class,
		Confidence:   base.Confidence,
		Timestamp:    base.Timestamp,
		Lat:          lat,
		Lon:          lon,
		UncertaintyM: res.UncertaintyM,
		NodeCount:    res.NodeCount,
		AggregatorID: c.ID,
	}
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func mathCos(latDeg float64) float64 {
	// crude
	return 0.999 // sufficient for small demo areas near equator
}
