// Package domain holds the values the RAG evaluation passes around.
package domain

// Chunk is one retrievable passage.
type Chunk struct {
	ID   string
	Text string
}

// Case is one golden question. RelevantIDs and ReferenceClaims are written by
// a human; they are the ground truth that retrieval is measured against.
type Case struct {
	ID              string
	Question        string
	RelevantIDs     []string
	ReferenceClaims []string
}

// Scores are the three metrics for one case, each in [0,1].
type Scores struct {
	CaseID           string
	Retrieved        []string
	Answer           string
	ContextPrecision float64
	ContextRecall    float64
	Faithfulness     float64
	// Unsupported lists answer claims the verifier could not ground.
	Unsupported []string
}
