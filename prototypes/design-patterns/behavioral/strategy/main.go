// Strategy: interchangeable load-balancing algorithms.
package main

import "fmt"

func pool() []*Backend {
	return []*Backend{{Name: "a", Weight: 5}, {Name: "b", Weight: 1}, {Name: "c", Weight: 1}}
}

// WITHOUT: one function, all algorithms. Each new one edits this switch, and
// all of them share the counter whether they need it or not.
func naivePick(algo string, b []*Backend, n *int) *Backend {
	switch algo {
	case "round-robin":
		*n++
		return b[(*n-1)%len(b)]
	case "least-conn":
		return LeastConnections{}.Pick(b)
	default:
		return b[0] // a typo in config silently sends everything to "a"
	}
}

// run simulates requests where backend "a" is slow: its requests never finish.
func run(lb *Balancer, n int) (order string, active map[string]int) {
	active = map[string]int{}
	for range n {
		b, release, err := lb.Acquire()
		if err != nil {
			panic(err)
		}
		order += b.Name
		if b.Name != "a" {
			release()
		}
	}
	for _, b := range lb.backends {
		active[b.Name] = b.Active
	}
	return order, active
}

func main() {
	fmt.Println("== WITHOUT: switch on a string ==")
	var n int
	b := pool()
	out := ""
	for range 9 {
		out += naivePick("least-connections", b, &n).Name // real name is "least-conn"
	}
	fmt.Println("typo in algorithm name:", out)

	fmt.Println("\n== WITH: strategies (9 requests, backend a never finishes) ==")
	for _, s := range []Strategy{&RoundRobin{}, LeastConnections{}, &SmoothWeighted{}} {
		order, active := run(NewBalancer(s, pool()...), 9)
		fmt.Printf("%-18s order=%s stuck-in-flight=%v\n", s.Name(), order, active)
	}

	lb := NewBalancer(&RoundRobin{}, pool()...)
	first, _ := run(lb, 3)
	lb.SetStrategy(LeastConnections{})
	second, _ := run(lb, 3)
	fmt.Printf("swapped live: %s then %s\n", first, second)
}
