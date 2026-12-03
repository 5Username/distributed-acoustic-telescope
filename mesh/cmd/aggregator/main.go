package main

import (
	"log"
	"time"

	"github.com/5Username/distributed-acoustic-telescope/mesh/internal/aggregator"
	"github.com/5Username/distributed-acoustic-telescope/mesh/internal/protocol"
)

func main() {
	log.Println("DAT cluster aggregator — metadata only")
	c := aggregator.NewCluster("agg-01", 2*time.Second)

	// Structural demo: three notices → one localized event
	now := time.Now().UnixMilli()
	for i, id := range []string{"n1", "n2", "n3"} {
		c.Ingest(protocol.EventNotice{
			NodeID:     id,
			Timestamp:  now + int64(i*5),
			Synced:     true,
			Class:      "GunshotLike",
			Confidence: 0.9,
		})
	}
	if ev := c.TryLocalize(); ev != nil {
		log.Printf("localized event %s nodes=%d unc=%.0fm", ev.EventID, ev.NodeCount, ev.UncertaintyM)
	} else {
		log.Println("not enough notices")
	}
}
