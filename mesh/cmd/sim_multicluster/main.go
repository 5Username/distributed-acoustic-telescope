package main

import (
	"fmt"
	"log"
	"time"

	"github.com/5Username/distributed-acoustic-telescope/mesh/internal/aggregator"
	"github.com/5Username/distributed-acoustic-telescope/mesh/internal/protocol"
)

// Multi-cluster simulation with duplicate suppression.
// Demonstrates scale behavior without claiming real-world performance.

func main() {
	log.Println("DAT multi-cluster simulation (metadata only)")

	clusters := []*aggregator.Cluster{
		aggregator.NewCluster("agg-A", 2*time.Second),
		aggregator.NewCluster("agg-B", 2*time.Second),
	}

	// Shared geometry (meters) for both clusters in this structural demo
	for _, c := range clusters {
		c.OriginLat = 0.50
		c.OriginLon = 35.25
		c.SetNodePosition("n1", 0, 0)
		c.SetNodePosition("n2", 120, 0)
		c.SetNodePosition("n3", 0, 100)
		c.SetNodePosition("n4", 90, 80)
	}

	now := time.Now().UnixMilli()
	notices := []protocol.EventNotice{
		{NodeID: "n1", Timestamp: now, Synced: true, Class: "GunshotLike", Confidence: 0.92},
		{NodeID: "n2", Timestamp: now + 8, Synced: true, Class: "GunshotLike", Confidence: 0.89},
		{NodeID: "n3", Timestamp: now + 15, Synced: true, Class: "GunshotLike", Confidence: 0.90},
		// Duplicate-like notice (same node/time bucket/class)
		{NodeID: "n1", Timestamp: now + 2, Synced: true, Class: "GunshotLike", Confidence: 0.91},
		{NodeID: "n4", Timestamp: now + 20, Synced: true, Class: "GunshotLike", Confidence: 0.88},
	}

	var accepted, rejected int
	for _, n := range notices {
		// Round-robin ingest to simulate multi-cluster visibility
		for i, c := range clusters {
			ok := c.Ingest(n)
			if ok {
				accepted++
				fmt.Printf("cluster %s accepted %s\n", clusters[i].ID, n.NodeID)
			} else {
				rejected++
				fmt.Printf("cluster %s rejected duplicate %s\n", clusters[i].ID, n.NodeID)
			}
		}
	}

	for _, c := range clusters {
		if ev := c.TryLocalize(); ev != nil {
			fmt.Printf("EMIT %s from %s nodes=%d unc=%.1fm loc=(%.5f,%.5f)\n",
				ev.EventID, ev.AggregatorID, ev.NodeCount, ev.UncertaintyM, ev.Lat, ev.Lon)
		}
	}

	fmt.Printf("summary: accepted=%d duplicate_rejected=%d\n", accepted, rejected)
}
