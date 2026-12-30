// Service discovery: payment instances come and go.
package main

import (
	"errors"
	"fmt"
	"time"
)

func main() {
	now := time.Unix(0, 0)
	alive := map[string]bool{"10.0.0.1": true, "10.0.0.2": true}
	dial := func(a string) error {
		if !alive[a] {
			return errors.New("connection refused")
		}
		return nil
	}
	reg := NewRegistry(10*time.Second, func() time.Time { return now })
	tick := func(d time.Duration) { // time passes; live instances heartbeat
		now = now.Add(d)
		for a, ok := range alive {
			if ok {
				reg.Heartbeat("payments", a)
			}
		}
	}
	c := &Client{Registry: reg, Dial: dial}
	call := func(label string) {
		a, err := c.Call("payments")
		fmt.Printf("   %-32s -> %s %v   registry=%v\n", label, a, err, reg.Lookup("payments"))
	}

	hardcoded := "10.0.0.1"
	alive[hardcoded] = false
	fmt.Println("WITHOUT discovery, hard-coded address after a crash:", dial(hardcoded))
	alive[hardcoded] = true

	fmt.Println("WITH a registry:")
	tick(0)
	call("call 1")
	call("call 2")
	alive["10.0.0.3"] = true
	tick(time.Second)
	call("scaled out")
	alive["10.0.0.1"] = false
	tick(time.Second)
	call(".1 crashed, lease still live")
	call("next call")
	tick(5 * time.Second)
	tick(5 * time.Second)
	call(".1 lease expired")
}
