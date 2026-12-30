// Distributed lock with fencing: two report generators write one file.
package main

import (
	"fmt"
	"log"
	"time"
)

func scenario(fenced bool) {
	now := time.Unix(0, 0)
	ls := &LockService{now: func() time.Time { return now }}
	st := &Storage{}
	acquire := func(who string) uint64 {
		t, err := ls.Acquire(10 * time.Second)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("   %s gets the lock, token %d\n", who, t)
		return t
	}
	write := func(who string, t uint64, v string) {
		if !fenced {
			st.WriteUnfenced(v)
			fmt.Printf("   %s writes %q: accepted\n", who, v)
			return
		}
		fmt.Printf("   %s writes %q with token %d: err=%v\n", who, v, t, st.Write(t, v))
	}
	a := acquire("A")
	fmt.Println("   A pauses 15s (GC, VM freeze, slow network); its lease expires")
	now = now.Add(15 * time.Second)
	b := acquire("B")
	write("B", b, "B's new report")
	write("A", a, "A's old report")
	ls.Release(a)
	_, err := ls.Acquire(time.Second)
	fmt.Println("   A releases late; can a third client steal B's lock?", err == nil)
	fmt.Printf("   file now: %q\n", st.Value)
}

func main() {
	fmt.Println("WITHOUT fencing:")
	scenario(false)
	fmt.Println("WITH fencing:")
	scenario(true)
}
