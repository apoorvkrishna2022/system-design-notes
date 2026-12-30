// Demo of Data Mapper: an order object and two tables that look nothing like it.
package main

import (
	"fmt"
	"strconv"
	"time"
)

func main() {
	fmt.Println("WITHOUT: the business rule works directly on a row")
	row := map[string]string{"total_cents": "4500", "paid_at_utc": "", "line_count": "0"}
	total, _ := strconv.Atoi(row["total_cents"])
	// The stored total drifted from the lines and nothing can notice.
	fmt.Printf("  charging %d cents for an order with %s lines\n", total, row["line_count"])

	fmt.Println("WITH: rules live on Order; only Mapper knows columns")
	m := Mapper{NewDB()}
	o := &Order{ID: "o-1", Lines: []Line{{"book", 2, 1500}, {"pen", 3, 500}}}
	fmt.Println("  total:", o.Total(), "pay:", o.Pay(time.Date(2030, 3, 1, 10, 0, 0, 0, time.UTC)))
	m.Save(o)
	fmt.Printf("  rows: orders=%d order_lines=%d, order row=%v\n", len(m.db.orders), len(m.db.lines), m.db.orders["o-1"])
	back, err := m.Find("o-1")
	if err != nil {
		panic(err)
	}
	fmt.Println("  reloaded total:", back.Total(), "pay again:", back.Pay(time.Now()))
	empty := &Order{ID: "o-2"}
	fmt.Println("  empty order pay:", empty.Pay(time.Now()))
}
