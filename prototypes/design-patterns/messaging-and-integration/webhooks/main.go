// Webhooks: a payment platform notifies a merchant over HTTP.
package main

import (
	"fmt"
	"math/rand/v2"
	"net/http/httptest"
	"time"
)

const secret = "demo-signing-secret" // a real one is random and kept out of source

func try(url, label, sig, body string) {
	status, text, err := post(url, sig, []byte(body))
	fmt.Printf("  %-34s -> %d %s", label, status, text)
	if err != nil {
		fmt.Print(err)
	}
	fmt.Println()
}

func main() {
	event := `{"id":"evt_1","type":"payment.succeeded","amount":500}`
	forged := `{"id":"evt_666","type":"payment.succeeded","amount":999999}`

	fmt.Println("WITHOUT verification: the URL is the only protection")
	naive := &Receiver{Naive: true, Now: time.Now}
	s1 := httptest.NewServer(naive)
	defer s1.Close()
	try(s1.URL, "forged event from an attacker", "", forged)
	try(s1.URL, "real event", "", event)
	try(s1.URL, "same event redelivered", "", event)
	fmt.Printf("  merchant credited %d (should be 500)\n\n", naive.Credited)

	fmt.Println("WITH signatures, timestamp tolerance and event-ID dedup")
	rc := &Receiver{Secret: secret, Now: time.Now}
	s2 := httptest.NewServer(rc)
	defer s2.Close()
	good := Sign([]byte(event), time.Now(), secret)
	try(s2.URL, "forged, unsigned", "", forged)
	try(s2.URL, "forged, wrong secret", Sign([]byte(forged), time.Now(), "guess"), forged)
	try(s2.URL, "real signature, tampered body", good, forged)
	try(s2.URL, "captured 1 hour ago, replayed", Sign([]byte(event), time.Now().Add(-time.Hour), secret), event)
	try(s2.URL, "genuine", good, event)
	try(s2.URL, "genuine, delivered again", good, event)
	try(s2.URL, "rotating secrets, same event", Sign([]byte(event), time.Now(), "new-secret", secret), event)
	fmt.Printf("  merchant credited %d\n\n", rc.Credited)

	fmt.Println("Endpoint down for 3 requests: retry with backoff and jitter")
	rc.outage = 3
	sender := &Sender{
		Secret: secret, Base: 10 * time.Millisecond, Attempts: 5, Jitter: rand.Float64,
		Sleep: func(d time.Duration) {
			fmt.Printf("  waiting %v\n", d.Round(time.Millisecond))
			time.Sleep(d)
		},
		Log: func(m string) { fmt.Println("  " + m) },
	}
	err := sender.Deliver(s2.URL, Event{"evt_2", "payment.succeeded", 250})
	fmt.Printf("  err=%v, merchant credited %d\n", err, rc.Credited)
}
