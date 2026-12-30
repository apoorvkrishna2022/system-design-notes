// Demo of Value Objects: money and email addresses.
package main

import "fmt"

func main() {
	fmt.Println("WITHOUT: float64 and naked strings")
	total := 0.0
	for range 10 {
		total += 0.10
	}
	fmt.Printf("  ten payments of 0.10 = %.17f, equals 1.00? %v\n", total, total == 1.00)
	share := int64(10000) / 3
	fmt.Printf("  100.00 split 3 ways with integer division loses %d cent\n", 10000-3*share)
	usd, inr := 5.0, 400.0
	fmt.Println("  adding dollars to rupees compiles:", usd+inr)

	fmt.Println("WITH: value objects")
	dime, _ := NewMoney(10, "USD")
	sum, _ := NewMoney(0, "USD")
	for range 10 {
		sum, _ = sum.Add(dime)
	}
	one, _ := NewMoney(100, "USD")
	fmt.Println("  ten dimes:", sum, "| == 1.00:", sum == one)
	hundred, _ := NewMoney(10000, "USD")
	parts, _ := hundred.Split(3)
	fmt.Println("  split 100.00:", parts, "original unchanged:", hundred)
	rupees, _ := NewMoney(40000, "INR")
	_, err := hundred.Add(rupees)
	fmt.Println("  USD+INR:", err)
	a, _ := ParseEmail(" Ada@Example.COM ")
	b, _ := ParseEmail("Ada@example.com")
	_, err = ParseEmail("ada")
	fmt.Println("  emails:", a, "equal:", a == b, "|", err)
}
