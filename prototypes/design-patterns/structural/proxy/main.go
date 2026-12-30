// Demo of the Proxy pattern: virtual, protection and remote proxies in front of
// a report warehouse.
package main

import (
	"fmt"
	"log"
	"net"
	"time"
)

// exportWithout talks to the warehouse directly. Whoever wrote this new code
// path did not know callers are supposed to check permissions.
func exportWithout(user, id string) (string, error) {
	w, err := openWarehouse() // and opens a new one on every call
	if err != nil {
		return "", err
	}
	return w.Fetch(user, id)
}

func show(r Reports, user, id string) {
	body, err := r.Fetch(user, id)
	fmt.Printf("  %-7s %-8s -> %q err=%v\n", user, id, body, err)
}

func main() {
	fmt.Println("WITHOUT proxy")
	for range 3 {
		body, _ := exportWithout("intern", "payroll")
		fmt.Printf("  intern reads payroll -> %q\n", body)
	}
	fmt.Println("  warehouses opened:", opened.Load())

	opened.Store(0)
	rules := map[string]string{"payroll": "cfo"}
	local := guard{next: &lazy{open: openWarehouse}, restricted: rules}
	fmt.Println("\nWITH virtual + protection proxies")
	fmt.Println("  warehouses opened before first use:", opened.Load())
	show(local, "intern", "payroll")
	fmt.Println("  opened after a refused call:", opened.Load())
	show(local, "cfo", "payroll")
	show(local, "intern", "sales")
	fmt.Println("  opened in total:", opened.Load())

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go serve(l, local)
	var client Reports = remote{addr: l.Addr().String(), timeout: time.Second}
	fmt.Println("\nWITH remote proxy: same interface, now over TCP")
	show(client, "cfo", "payroll")
	show(client, "intern", "payroll")
	show(client, "intern", "missing")
	l.Close()
	fmt.Println("\nserver stopped: the remote proxy cannot hide the network")
	show(client, "cfo", "payroll")
}
