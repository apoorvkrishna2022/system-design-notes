// Iterator: walking a paginated transaction feed that is changing under you.
package main

import "fmt"

func seed() *API {
	a := &API{}
	for i := 1; i <= 7; i++ {
		a.Add(i * 100)
	}
	return a
}

func main() {
	fmt.Println("== WITHOUT: caller manages offsets ==")
	api := seed()
	var ids []int
	for offset := 0; ; offset += 3 {
		page := api.ListByOffset(offset, 3)
		if len(page) == 0 {
			break
		}
		for _, t := range page {
			ids = append(ids, t.ID)
		}
		if offset == 0 {
			api.Add(999) // a payment arrives while we are exporting
		}
	}
	fmt.Println("ids seen:", ids, "  <- one row exported twice")

	fmt.Println("\n== WITH: cursor iterator ==")
	api = seed()
	ids = nil
	c := NewCursor(api, 3)
	for c.Next() {
		ids = append(ids, c.Txn().ID)
		if len(ids) == 1 {
			api.Add(999)
		}
	}
	fmt.Println("ids seen:", ids, "err:", c.Err(), "API calls:", api.Calls)

	fmt.Println("\n== range-over-func: stop early, fetch only what is needed ==")
	api = seed()
	for t, err := range All(api, 3) {
		if err != nil || t.Amount <= 500 {
			fmt.Println("stopped at txn", t.ID)
			break
		}
	}
	fmt.Println("API calls:", api.Calls)

	fmt.Println("\n== a failure mid-walk is reported, not mistaken for the end ==")
	api = seed()
	n := 0
	for t, err := range All(api, 3) {
		if err != nil {
			fmt.Println("after", n, "rows:", err)
			break
		}
		n++
		if t.ID == 5 {
			api.FailNext = true
		}
	}
}
