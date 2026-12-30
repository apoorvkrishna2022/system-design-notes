// Package trie is a prefix tree with the top-k suggestions cached at each node.
//
// Every node stands for a prefix; the path from the root spells it. Without
// caching, answering "tw" means walking the whole subtree below "tw". With the
// best k stored on the node, a lookup costs only the length of the prefix,
// however many queries there are. We pay with memory and with build time, which
// is fine because the trie is built offline and then only read.
//
// A built Trie is immutable, so any number of readers may use it without locks.
package trie

import (
	"prototypes/13-search-autocomplete/internal/domain"
	"prototypes/13-search-autocomplete/internal/topk"
)

const alphabet = 27 // space, then a-z

type node struct {
	children [alphabet]*node
	score    float64 // > 0 if a query ends here
	top      []domain.Suggestion
}

type Trie struct {
	root  *node
	Nodes int
	Terms int
	k     int
}

func index(c byte) int {
	if c == ' ' {
		return 0
	}
	return int(c-'a') + 1
}

func letter(i int) byte {
	if i == 0 {
		return ' '
	}
	return byte('a' + i - 1)
}

// Build creates a trie from already normalised queries and caches k
// suggestions per node.
func Build(items []domain.Suggestion, k int) *Trie {
	t := &Trie{root: &node{}, Nodes: 1, k: k}
	for _, it := range items {
		n := t.root
		for i := 0; i < len(it.Query); i++ {
			c := index(it.Query[i])
			if n.children[c] == nil {
				n.children[c] = &node{}
				t.Nodes++
			}
			n = n.children[c]
		}
		if n.score == 0 {
			t.Terms++
		}
		n.score += it.Score
	}
	t.fill(t.root, nil)
	return t
}

// fill computes caches bottom-up: a node's best k can only come from itself and
// its children's best k, so no subtree is walked twice.
func (t *Trie) fill(n *node, prefix []byte) {
	best := topk.New(t.k)
	if n.score > 0 {
		best.Offer(domain.Suggestion{Query: string(prefix), Score: n.score})
	}
	for i, child := range n.children {
		if child == nil {
			continue
		}
		t.fill(child, append(prefix, letter(i)))
		for _, s := range child.top {
			best.Offer(s)
		}
	}
	n.top = best.Sorted()
}

func (t *Trie) find(prefix string) *node {
	n := t.root
	for i := 0; i < len(prefix) && n != nil; i++ {
		n = n.children[index(prefix[i])]
	}
	return n
}

// Top returns up to k suggestions from the node's cache. The caller must not
// modify the returned slice.
func (t *Trie) Top(prefix string, k int) []domain.Suggestion {
	n := t.find(prefix)
	if n == nil {
		return nil
	}
	return n.top[:min(k, len(n.top))]
}

// TopByTraversal is the slow way, kept for comparison: visit every node below
// the prefix. It also reports how many nodes it touched.
func (t *Trie) TopByTraversal(prefix string, k int) ([]domain.Suggestion, int) {
	best, visited := topk.New(k), 0
	var walk func(n *node, word []byte)
	walk = func(n *node, word []byte) {
		visited++
		if n.score > 0 {
			best.Offer(domain.Suggestion{Query: string(word), Score: n.score})
		}
		for i, child := range n.children {
			if child != nil {
				walk(child, append(word, letter(i)))
			}
		}
	}
	if n := t.find(prefix); n != nil {
		walk(n, []byte(prefix))
	}
	return best.Sorted(), visited
}

// Walk calls visit for every node with its prefix, score and cached list.
func (t *Trie) Walk(visit func(prefix string, score float64, top []domain.Suggestion)) {
	var walk func(n *node, word []byte)
	walk = func(n *node, word []byte) {
		visit(string(word), n.score, n.top)
		for i, child := range n.children {
			if child != nil {
				walk(child, append(word, letter(i)))
			}
		}
	}
	walk(t.root, nil)
}
