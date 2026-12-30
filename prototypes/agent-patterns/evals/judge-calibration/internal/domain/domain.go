// Package domain holds labelled examples and the confusion matrix.
package domain

// Item is one output with the label a human expert gave it.
type Item struct {
	ID     string
	Output string
	// Defect is the human label: true means "this reply is not acceptable".
	Defect bool
}

// Confusion counts judge decisions against human labels. The positive class is
// "defect": the judge's job is to catch bad replies.
type Confusion struct {
	TP, FP, FN, TN int
	Invalid        int // unreadable judge replies, left out of the rates
}

// Splits keep the data used to write the prompt apart from the data used to
// report how good it is.
type Splits struct {
	Train []Item // may be shown to the judge as examples
	Dev   []Item // iterate on the prompt against these
	Test  []Item // look once, with the prompt frozen
}
