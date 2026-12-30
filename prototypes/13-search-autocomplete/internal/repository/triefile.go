package repository

// TrieFile stores the trie itself in a compact binary form, written by hand.
// Nodes are emitted in preorder (parent before children):
//
//	node = score (varint) , child count (varint) , { letter byte , node }
//
// Shared prefixes are stored once. The cached top-k lists are not stored; they
// are recomputed on load. Scores are kept in thousandths.

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"slices"

	"prototypes/13-search-autocomplete/internal/domain"
)

// TrieFile implements TrieDB.
type TrieFile string

type serialNode struct {
	score    uint64
	children map[byte]*serialNode
}

func writeNode(out []byte, n *serialNode) []byte {
	out = binary.AppendUvarint(out, n.score)
	out = binary.AppendUvarint(out, uint64(len(n.children)))
	keys := make([]byte, 0, len(n.children))
	for c := range n.children {
		keys = append(keys, c)
	}
	slices.Sort(keys)
	for _, c := range keys {
		out = writeNode(append(out, c), n.children[c])
	}
	return out
}

func (p TrieFile) Save(items []domain.Suggestion) (int, error) {
	root := &serialNode{children: map[byte]*serialNode{}}
	for _, it := range items {
		n := root
		for _, c := range []byte(it.Query) {
			if n.children[c] == nil {
				n.children[c] = &serialNode{children: map[byte]*serialNode{}}
			}
			n = n.children[c]
		}
		n.score = uint64(it.Score*1000 + 0.5)
	}
	data := writeNode(nil, root)
	return len(data), replaceFile(string(p), data)
}

func (p TrieFile) Load() ([]domain.Suggestion, error) {
	data, err := os.ReadFile(string(p))
	if err != nil {
		return nil, err
	}
	r := bytes.NewReader(data)
	var out []domain.Suggestion
	var read func(word []byte) error
	read = func(word []byte) error {
		if len(word) > domain.MaxPrefix {
			return errors.New("corrupt trie file")
		}
		score, err := binary.ReadUvarint(r)
		if err != nil {
			return err
		}
		if score > 0 {
			out = append(out, domain.Suggestion{Query: string(word), Score: float64(score) / 1000})
		}
		n, err := binary.ReadUvarint(r)
		for i := uint64(0); err == nil && i < n; i++ {
			var c byte
			if c, err = r.ReadByte(); err == nil {
				err = read(append(word, c))
			}
		}
		return err
	}
	if err := read(nil); err != nil {
		return nil, err
	}
	if _, err := r.ReadByte(); err != io.EOF {
		return nil, errors.New("corrupt trie file: trailing data")
	}
	return out, nil
}

// replaceFile is atomic: readers see the old file or the new one, never half.
func replaceFile(path string, data []byte) error {
	if err := os.WriteFile(path+".tmp", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
