// Demo of Active Record on login accounts.
package main

import "fmt"

func main() {
	fmt.Println("WITHOUT: every caller writes rows itself and must remember the rules")
	raw := []string{"ada@example.com"}
	raw = append(raw, " ADA@example.com") // signup handler forgot to normalise
	raw = append(raw, "not-an-email")     // import script forgot to validate
	fmt.Printf("  %d rows accepted: %q\n", len(raw), raw)

	fmt.Println("WITH: the record validates and saves itself")
	accounts := NewTable()
	ada := accounts.New("Ada@example.com")
	fmt.Println("  save:", ada.Save(), "id:", ada.ID, "email:", ada.Email)
	fmt.Println("  duplicate:", accounts.New(" ADA@example.com").Save())
	fmt.Println("  garbage:", accounts.New("not-an-email").Save())

	fmt.Println("Its weak spot: two copies of one row, each saving the whole row")
	a, _ := accounts.Find(ada.ID)
	b, _ := accounts.Find(ada.ID)
	a.Failures++
	b.Failures++
	_, _ = a.Save(), b.Save()
	c, _ := accounts.Find(ada.ID)
	fmt.Println("  2 failed logins, stored failures =", c.Failures, "(lost update)")
	a.RecordFailure()
	b.RecordFailure()
	c, _ = accounts.Find(ada.ID)
	fmt.Println("  after 2 atomic RecordFailure: failures =", c.Failures, "locked:", c.Locked())
}
