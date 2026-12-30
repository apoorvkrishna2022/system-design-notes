// Package domain holds the extraction task types.
package domain

// Kind picks how two values are compared.
type Kind int

// Field kinds.
const (
	Text  Kind = iota // case/space-insensitive; partial if one contains the other's words
	Money             // numeric, ignores currency signs and commas
	Date              // calendar day, several input layouts
	ID                // exact after trimming
)

// Doc is a gold record and the raw model reply for it.
type Doc struct {
	ID    string
	Gold  map[string]string
	Reply string
}
