// Package domain holds the crawler's entities. It imports no other layer.
package domain

// Task is one URL waiting to be crawled.
type Task struct {
	URL      string `json:"url"`
	Host     string `json:"host"`
	Depth    int    `json:"depth"`    // links followed from a seed
	Priority int    `json:"priority"` // 0 is the most important
}

// Response is what a download returns.
type Response struct {
	Status      int
	ContentType string
	Location    string // redirect target
	Body        []byte
}

// Page is a downloaded resource on its way through the processing modules.
type Page struct {
	URL         string
	ContentType string
	Body        []byte
	Links       []string // filled for HTML
	Images      []string
	Text        string // visible text
	Duplicate   bool
}

// Stats summarises a crawl.
type Stats struct {
	Fetched        int            `json:"fetched"`
	Unique         int            `json:"unique"`
	ExactDup       int            `json:"exact_duplicates"`
	NearDup        int            `json:"near_duplicates"`
	Errors         int            `json:"errors"`
	Timeouts       int            `json:"timeouts"`
	RobotsBlocked  int            `json:"robots_blocked"`
	Rejected       map[string]int `json:"rejected_by_rule"`
	CheckpointsCut int            `json:"checkpoints"`
}

// Snapshot is everything needed to resume a crawl after a crash.
type Snapshot struct {
	Pending   []Task         `json:"pending"`
	Seen      []byte         `json:"seen"`
	HostCount map[string]int `json:"host_count"`
	Prints    []uint64       `json:"simhashes"`
	Sums      [][32]byte     `json:"sha256"`
}
