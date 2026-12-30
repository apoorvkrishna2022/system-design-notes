package filter

// Virus scanning with the Aho-Corasick automaton: a trie of all signatures plus
// "failure links" to the longest suffix that is still in the trie. The data is
// read once, however many signatures there are.
type acNode struct {
	next  map[byte]*acNode
	fail  *acNode
	match string
}

type Scanner struct{ root *acNode }

// FakeVirus is the harmless marker string this demo treats as malware.
const FakeVirus = "FAKE-VIRUS-TEST-SIGNATURE"

func NewScanner(signatures ...string) *Scanner {
	root := &acNode{next: map[byte]*acNode{}}
	for _, sig := range signatures {
		n := root
		for i := range len(sig) {
			if n.next[sig[i]] == nil {
				n.next[sig[i]] = &acNode{next: map[byte]*acNode{}}
			}
			n = n.next[sig[i]]
		}
		n.match = sig
	}
	queue := []*acNode{root} // breadth first: shorter suffixes are done first
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		for b, child := range n.next {
			f := n.fail
			for f != nil && f.next[b] == nil {
				f = f.fail
			}
			if f == nil {
				child.fail = root
			} else {
				child.fail = f.next[b]
			}
			if child.match == "" {
				child.match = child.fail.match
			}
			queue = append(queue, child)
		}
	}
	return &Scanner{root}
}

// Scan returns the first signature found, or "".
func (s *Scanner) Scan(data []byte) string {
	n := s.root
	for _, b := range data {
		for n != s.root && n.next[b] == nil {
			n = n.fail
		}
		if next := n.next[b]; next != nil {
			n = next
		}
		if n.match != "" {
			return n.match
		}
	}
	return ""
}
