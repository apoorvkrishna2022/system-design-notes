// Demo of the Bridge pattern: notification kinds and delivery channels grow
// independently.
package main

import "fmt"

// Without a bridge every (kind, channel) pair is its own function. digestSMS
// was copied from digestEmail and nobody added truncation.
func digestEmail(o *Outbox, to string, items []string) error {
	return o.Deliver(to, fmt.Sprintf("%d updates: %v", len(items), items))
}

func digestSMS(o *Outbox, to string, items []string) error {
	return o.Deliver(to, fmt.Sprintf("%d updates: %v", len(items), items)) // BUG: no limit
}

func main() {
	email, sms, push := NewOutbox("email", 0), NewOutbox("sms", 60), NewOutbox("push", 80)
	items := []string{"order shipped", "refund issued", "new sign-in from a new device"}

	fmt.Println("WITHOUT bridge: one function per combination")
	fmt.Println("  digest by email:", digestEmail(email, "asha", items))
	fmt.Println("  digest by sms:  ", digestSMS(sms, "asha", items))

	fmt.Println("\nWITH bridge: any kind over any channel")
	kinds := []struct {
		name string
		n    Notification
	}{
		{"alert", Alert{Service: "checkout", Detail: "p99 latency above 2s for 5 minutes", Fallback: email}},
		{"digest", Digest{Items: items}},
		{"otp", OTP{Code: "493021"}},
	}
	channels := []*Outbox{email, sms, push}
	for _, k := range kinds {
		for _, c := range channels {
			err := k.n.Send(c, "asha")
			fmt.Printf("  %-6s over %-5s err=%v\n", k.name, c.Name(), err)
		}
	}
	fmt.Println("  sms got:", sms.Sent[1])

	fmt.Println("\nsms outage: the alert falls back to email, the OTP reports the failure")
	sms.SetDown(true)
	before := len(email.Sent)
	fmt.Println("  alert err:", kinds[0].n.Send(sms, "asha"), "| new emails:", len(email.Sent)-before)
	fmt.Println("  otp err:  ", kinds[2].n.Send(sms, "asha"))

	k, c := len(kinds), len(channels)
	fmt.Printf("\n%d kinds, %d channels: %d combinations from %d types; add one channel = +1 type instead of +%d\n",
		k, c, k*c, k+c, k)
}
