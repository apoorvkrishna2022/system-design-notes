// Interpreter: a tiny rule language for fraud screening, editable at runtime.
package main

import "fmt"

// WITHOUT: the rule is compiled into the binary; changing it needs a deploy.
func hardcodedSuspicious(country string, amount, accountAgeDays int) bool {
	return amount > 1000 && (country != "IN" || accountAgeDays < 30)
}

func main() {
	txns := []Context{
		{"country": "IN", "amount": 5000, "age": 400},
		{"country": "US", "amount": 5000, "age": 400},
		{"country": "IN", "amount": 800, "age": 2},
	}
	fmt.Println("== WITHOUT: rule hard-coded ==")
	for _, t := range txns {
		fmt.Println(t, "->", hardcodedSuspicious(t["country"].(string), t["amount"].(int), t["age"].(int)))
	}
	fmt.Println("Fraud team wants to catch new accounts above 500: edit, review, redeploy.")

	fmt.Println("\n== WITH: rules are data ==")
	for _, rule := range []string{
		"amount > 1000 and (country != 'IN' or age < 30)",
		"amount > 1000 and country != 'IN' or amount > 500 and age < 30", // changed live
	} {
		e, err := Parse(rule)
		if err != nil {
			panic(err)
		}
		fmt.Println("rule:", rule)
		for _, t := range txns {
			v, err := e.Eval(t)
			fmt.Println("  ", t, "->", v, errText(err))
		}
	}
	fmt.Println("bad rules are rejected when saved, not when money moves:")
	for _, bad := range []string{"amount >", "amount = 5", "(amount > 5"} {
		_, err := Parse(bad)
		fmt.Printf("   %-12q %v\n", bad, err)
	}
	e, _ := Parse("amout > 5") // misspelled field: syntax is fine
	_, err := e.Eval(txns[0])
	fmt.Println("   typo field fails at Eval:", err)
}

func errText(err error) string {
	if err != nil {
		return err.Error()
	}
	return ""
}
