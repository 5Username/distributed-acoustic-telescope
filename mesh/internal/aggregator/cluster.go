package aggregator

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/5Username/distributed-acoustic-telescope/mesh/internal/protocol"
)

// Cluster collects EventNotices in a short time window and emits LocalizedEvents.
// Localization itself is delegated (e.g. call out to the Python solver or a Go port).
// This type focuses on the protocol state machine.

type Cluster struct {
	ID           string
	Window       time.Duration
	mu           sync.Mutex
	pending      []protocol.EventNotice
	lastEmit     time.Time
}

func NewCluster(id string, window time.Duration) *Cluster {
	return &Cluster{
		ID:      id,
		Window:  window,
		pending: make([]protocol.EventNotice, 0, 32),
	}
}

func (c *Cluster) Ingest(n protocol.EventNotice) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pending = append(c.pending, n)
}

// TryLocalize returns a LocalizedEvent if enough compatible notices exist.
// The actual multilateration is left to an external solver; here we only
// demonstrate grouping, ID generation, and required uncertainty field.
func (c *Cluster) TryLocalize() *protocol.LocalizedEvent {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.pending) < 3 {
		return nil
	}

	// Group by coarse time and class (structural)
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

	// Drain used notices
	c.pending = c.pending[len(group):]

	h := sha1.Sum([]byte(fmt.Sprintf("%s-%d-%s", c.ID, base.Timestamp, base.Class)))
	eid := hex.EncodeToString(h[:8])

	// Placeholder location — real system calls the TDOA solver here.
	return &protocol.LocalizedEvent{
		EventID:      eid,
		Class:        base.Class,
		Confidence:   base.Confidence,
		Timestamp:    base.Timestamp,
		Lat:          0,
		Lon:          0,
		UncertaintyM: 50, // must be populated by real solver
		NodeCount:    len(group),
		AggregatorID: c.ID,
	}
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}
