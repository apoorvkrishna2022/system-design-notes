// Demo of Table Data Gateway and Row Data Gateway on a feature-flag table.
package main

import "fmt"

func seed() *FlagTable {
	t := &FlagTable{}
	g := FlagGateway{t}
	for i := range 100 {
		g.Insert(FlagRecord{Name: fmt.Sprintf("flag-%02d", i), Enabled: true, Percent: 100})
	}
	t.Queries = 0
	return t
}

func main() {
	fmt.Println("WITHOUT a set-based gateway: kill switch updates flags one by one")
	t := seed()
	for _, r := range (FlagGateway{t}).FindAll() {
		row, err := FindFlag(t, r.Name)
		if err != nil {
			panic(err)
		}
		row.Enabled = false
		if err := row.Update(); err != nil {
			panic(err)
		}
	}
	fmt.Println("  queries:", t.Queries)

	fmt.Println("WITH Table Data Gateway: one statement")
	t = seed()
	n := FlagGateway{t}.DisableAll()
	fmt.Printf("  disabled %d flags, queries: %d\n", n, t.Queries)

	fmt.Println("Row Data Gateway: convenient for editing one row")
	row, err := FindFlag(t, "flag-07")
	if err != nil {
		panic(err)
	}
	row.Enabled, row.Percent = true, 5
	fmt.Println("  update:", row.Update(), "stored:", FlagGateway{t}.FindAll()[7])
}
