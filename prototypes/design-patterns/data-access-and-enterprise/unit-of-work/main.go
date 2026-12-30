// Demo of Unit of Work: paying for an order touches three rows.
package main

import "fmt"

func newShop() *Store {
	return NewStore(map[string]int{"wallet:ada": 5000, "wallet:shop": 0, "stock:book": 3})
}

// payNaive commits each row as soon as it computes it. crashAfter injects a
// process death between two of those independent writes.
func payNaive(s *Store, crashAfter int) error {
	for i, step := range []struct {
		key   string
		delta int
	}{{"wallet:ada", -2000}, {"wallet:shop", 2000}, {"stock:book", -1}} {
		if i == crashAfter {
			return ErrCrash
		}
		r, _ := s.Get(step.key)
		if err := s.Apply([]Change{{Key: step.key, Value: r.Value + step.delta, Expect: r.Version}}); err != nil {
			return err
		}
	}
	return nil
}

func pay(u *UnitOfWork) error {
	for key, delta := range map[string]int{"wallet:ada": -2000, "wallet:shop": 2000, "stock:book": -1} {
		v, err := u.Get(key)
		if err != nil {
			return err
		}
		if err := u.Update(key, v+delta); err != nil {
			return err
		}
	}
	return nil
}

func state(s *Store) string {
	a, _ := s.Get("wallet:ada")
	b, _ := s.Get("wallet:shop")
	c, _ := s.Get("stock:book")
	return fmt.Sprintf("ada=%d shop=%d stock=%d (money in system: %d)", a.Value, b.Value, c.Value, a.Value+b.Value)
}

func main() {
	fmt.Println("WITHOUT: crash after the first write")
	s := newShop()
	err := payNaive(s, 1)
	fmt.Printf("  %v -> %s\n", err, state(s))

	fmt.Println("WITH: crash in the middle of Commit")
	s = newShop()
	s.FailAfter = 1
	u := NewUnitOfWork(s)
	if err := pay(u); err != nil {
		panic(err)
	}
	_, err = u.Commit()
	fmt.Printf("  %v -> %s\n", err, state(s))
	s.FailAfter = 0
	n, err := u.Commit()
	fmt.Printf("  retry: wrote %d rows, err=%v -> %s\n", n, err, state(s))

	fmt.Println("WITH: two requests read the same rows, second commit is stale")
	a, b := NewUnitOfWork(s), NewUnitOfWork(s)
	if err := pay(a); err != nil {
		panic(err)
	}
	if err := pay(b); err != nil {
		panic(err)
	}
	_, errA := a.Commit()
	_, errB := b.Commit()
	fmt.Printf("  A: %v, B: %v -> %s\n", errA, errB, state(s))
}
