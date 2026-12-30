//go:build unix

package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestConcurrentClientsAndFragmentedInput(t *testing.T) {
	s, err := Start()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			c, err := net.Dial("tcp", s.Addr)
			if err != nil {
				t.Error(err)
				return
			}
			defer c.Close()
			r := bufio.NewReader(c)
			for range 25 {
				call(c, r, "INCR n")
			}
		})
	}
	wg.Wait()
	c, err := net.Dial("tcp", s.Addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	for _, part := range []string{"GE", "T ", "n\n"} {
		fmt.Fprint(c, part)
		time.Sleep(5 * time.Millisecond)
	}
	if got, _ := bufio.NewReader(c).ReadString('\n'); got != "500\n" {
		t.Fatalf("got %q", got)
	}
}

// A large pipelined burst with a late reader forces partial writes.
func TestPartialWritesAreResumed(t *testing.T) {
	s, err := Start()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err := net.Dial("tcp", s.Addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	val := strings.Repeat("v", 1000)
	fmt.Fprintf(c, "SET k %s\n%s", val, strings.Repeat("GET k\n", 600))
	time.Sleep(50 * time.Millisecond)
	r := bufio.NewReader(c)
	for i := range 601 {
		line, err := r.ReadString('\n')
		if err != nil {
			t.Fatal(i, err)
		}
		if i > 0 && line != val+"\n" {
			t.Fatal("corrupt reply", i)
		}
	}
}
