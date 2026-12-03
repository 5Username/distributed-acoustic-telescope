package dtn

// EventNotice is the only node → cluster message type in normal operation.
type EventNotice struct {
	NodeID     string
	Timestamp  int64
	Class      string
	Confidence float32
	Features   []float32
}

// LocalizedEvent is what leaves a cluster toward the operator.
type LocalizedEvent struct {
	EventID    string
	Class      string
	Confidence float32
	Timestamp  int64
	Lat        float64
	Lon        float64
	UncertaintyM float64 // must be present
	NodeCount  int
}
