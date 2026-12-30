// Package domain holds the values the other layers exchange.
package domain

// Spread summarises how evenly load is shared between nodes.
type Spread struct {
	Min, Max, Mean, StdDevPct, PeakToMean float64
}

// ClusterStats is a snapshot of the cache cluster.
type ClusterStats struct {
	Hits   int            `json:"hits"`
	Misses int            `json:"misses"`
	Items  map[string]int `json:"itemsPerNode"`
}

// Read is the outcome of one lookup through the cluster.
type Read struct {
	Key          string `json:"key"`
	Value        string `json:"value"`
	Node         string `json:"node"`
	Hit          bool   `json:"hit"`
	RingPosition uint32 `json:"ringPosition"`
}

// VNode is one virtual node on the ring.
type VNode struct {
	Position uint32
	Node     string
}

// RingView describes the ring for display.
type RingView struct {
	Nodes     []string           `json:"nodes"`
	Ownership map[string]float64 `json:"ownership"`
	VNodes    int                `json:"vnodes"`
	Points    []VNode            `json:"-"`
}

// SimResult is what one routing strategy did with a request stream.
type SimResult struct {
	Spread  Spread
	HitRate float64
}
