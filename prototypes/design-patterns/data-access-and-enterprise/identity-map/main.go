// Demo of Identity Map: two parts of one request edit the same customer.
package main

import "fmt"

func newDB() *DB {
	return &DB{rows: map[string]Customer{"c1": {ID: "c1", City: "Pune", Phone: "111"}}}
}

func changeCity(c *Customer)  { c.City = "Delhi" }
func changePhone(c *Customer) { c.Phone = "999" }

func main() {
	fmt.Println("WITHOUT: each step loads its own copy")
	db := newDB()
	a, _ := db.Load("c1")
	b, _ := db.Load("c1")
	changeCity(a)
	changePhone(b)
	db.Store(a)
	db.Store(b)
	fmt.Printf("  stored %+v (city change lost), reads=%d\n", db.rows["c1"], db.Reads)

	fmt.Println("WITH: a session hands out one object per id")
	db = newDB()
	s := NewSession(db)
	x, _ := s.Get("c1")
	y, _ := s.Get("c1")
	changeCity(x)
	changePhone(y)
	s.Flush()
	fmt.Printf("  stored %+v, same object=%v, reads=%d\n", db.rows["c1"], x == y, db.Reads)

	other, _ := NewSession(db).Get("c1")
	fmt.Println("  a different session gets a different object:", other != x)
}
