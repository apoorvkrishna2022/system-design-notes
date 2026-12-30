// Package domain holds cases, prompts and runs.
package domain

// Case is one test. Critical cases may never regress.
type Case struct {
	ID, Input, Want string
	Critical        bool
}

// Run is the stored record of one evaluation. The hashes identify exactly what
// was tested, so two runs can be checked for comparability.
type Run struct {
	Name        string         `json:"name"`
	PromptHash  string         `json:"prompt_hash"`
	DatasetHash string         `json:"dataset_hash"`
	Trials      int            `json:"trials"`
	Passes      map[string]int `json:"passes"` // case id -> passing trials
}
