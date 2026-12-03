package protocol

// Cluster aggregator protocol — metadata only.
// Node → Aggregator: EventNotice
// Aggregator → Operator: LocalizedEvent
// Aggregator ↔ Aggregator: optional relay of LocalizedEvent

type MsgType uint8

const (
	MsgEventNotice    MsgType = 1
	MsgLocalizedEvent MsgType = 2
	MsgHeartbeat      MsgType = 3
	MsgSyncOffer      MsgType = 4
)

// EventNotice is the only message a sensor node emits in normal operation.
type EventNotice struct {
	NodeID     string  `json:"node_id"`
	Timestamp  int64   `json:"timestamp_ms"`
	Synced     bool    `json:"synced"`
	Class      string  `json:"class"`
	Confidence float32 `json:"confidence"`
	Features   []float32 `json:"features,omitempty"`
}

// LocalizedEvent is produced by a cluster aggregator after localization.
type LocalizedEvent struct {
	EventID       string  `json:"event_id"`
	Class         string  `json:"class"`
	Confidence    float32 `json:"confidence"`
	Timestamp     int64   `json:"timestamp_ms"`
	Lat           float64 `json:"lat"`
	Lon           float64 `json:"lon"`
	UncertaintyM  float64 `json:"uncertainty_m"` // required
	NodeCount     int     `json:"node_count"`
	AggregatorID  string  `json:"aggregator_id"`
}

// Heartbeat carries minimal node health — no audio, no raw features required.
type Heartbeat struct {
	NodeID       string `json:"node_id"`
	UptimeS      uint32 `json:"uptime_s"`
	BatteryMV    uint16 `json:"battery_mv,omitempty"`
	NoticesSent  uint32 `json:"notices_sent"`
}
