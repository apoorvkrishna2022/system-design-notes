// Memento: rolling back a bad configuration push.
package main

import "fmt"

func live() *Config {
	return &Config{Flags: map[string]string{"checkout": "v1", "timeout": "2s"}, Replicas: []string{"db-1", "db-2"}}
}

func main() {
	fmt.Println("== WITHOUT: 'backup' by assignment ==")
	c := live()
	backup := *c // copies the struct, but the map and slice are shared
	c.Flags["timeout"] = "0s"
	c.Replicas[0] = "db-typo"
	*c = backup
	fmt.Println("after rollback:", c.Flags, c.Replicas, " <- still broken")

	fmt.Println("\n== WITH: mementos ==")
	c = live()
	h := NewHistory(3)
	h.Push(c.Save("initial"))
	c.Flags["checkout"] = "v2"
	h.Push(c.Save("enable checkout v2"))
	c.Flags["timeout"] = "0s"
	c.Replicas[0] = "db-typo"
	fmt.Println("bad push:     ", c.Flags, c.Replicas)

	s, err := h.Back(0)
	if err != nil {
		panic(err)
	}
	c.Restore(s)
	fmt.Printf("restore %q: %v %v\n", s.Note, c.Flags, c.Replicas)

	s, _ = h.Back(1)
	c.Restore(s)
	fmt.Printf("restore %q: %v\n", s.Note, c.Flags)

	c.Flags["checkout"] = "scribble"
	c.Restore(s)
	fmt.Println("editing after a restore leaves the snapshot intact:", c.Flags["checkout"])

	h.Push(c.Save("third"))
	h.Push(c.Save("fourth"))
	fmt.Println("history capped at 3:", h.Notes())
	_, err = h.Back(5)
	fmt.Println("too far back:", err)
}
