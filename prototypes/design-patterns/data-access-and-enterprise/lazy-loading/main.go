// Demo of Lazy Loading: product pages and their reviews.
package main

import "fmt"

func report(label string, db *ReviewDB) {
	fmt.Printf("  %-34s queries=%-3d rows=%d\n", label, db.Queries.Load(), db.Rows.Load())
}

func main() {
	fmt.Println("WITHOUT (eager): the list page loads reviews it never shows")
	db := &ReviewDB{}
	for _, p := range ListProducts(db, 20) {
		p.Reviews.Get()
	}
	report("list page, 20 products:", db)

	fmt.Println("WITH lazy loading")
	db = &ReviewDB{}
	ps := ListProducts(db, 20)
	report("list page:", db)
	ps[3].Reviews.Get()
	ps[3].Reviews.Get()
	report("open product 3 twice:", db)

	fmt.Println("The trap (N+1): a loop that touches every lazy field")
	db = &ReviewDB{}
	for _, p := range ListProducts(db, 20) {
		p.Reviews.Get()
	}
	report("lazy in a loop:", db)

	fmt.Println("The fix: when you know you need all, fetch in a batch")
	db = &ReviewDB{}
	db.ByProducts([]int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19})
	report("batch:", db)
}
