// Command dependency-injection wires an order service by hand and with a small
// reflection container.
package main

import "fmt"

func main() {
	fmt.Println("WITHOUT DI (globals):")
	placeWithout("test-1", "real-customer@shop.test", 100) // imagine this is a test
	fmt.Printf("  a \"test\" run wrote %d prod row(s) and sent %d real mail(s)\n", len(prodDB.rows), len(prodMail.sent))

	fmt.Println("WITH constructor injection (this main is the composition root):")
	repo, mail := NewMemRepo(), NewOutbox()
	svc := NewOrderService(repo, mail)
	fmt.Println("  place:", svc.Place("A1", "asha@example.test", 49900), "| mails:", mail.sent)
	repo.down = true // a fake makes the failure path trivial to exercise
	fmt.Println("  db down:", svc.Place("A2", "asha@example.test", 100), "| mails:", len(mail.sent))

	fmt.Println("WITH a container:")
	c := NewContainer()
	c.Provide(NewOrderService) // order of registration does not matter
	c.Provide(func() OrderRepo { return NewMemRepo() })
	var s *OrderService
	fmt.Println("  before Mailer is provided:", c.Resolve(&s))
	c.Provide(func() Mailer { return NewOutbox() })
	err := c.Resolve(&s)
	fmt.Println("  after:", err, "| place:", s.Place("B1", "b@example.test", 1))
	fmt.Println("  note: by hand, the missing Mailer would have been a COMPILE error")
}
