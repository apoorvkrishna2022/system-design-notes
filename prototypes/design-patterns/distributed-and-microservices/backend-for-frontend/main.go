// Backend for frontend: a product page served to a phone and to a browser.
package main

import (
	"fmt"
	"log"
	"strings"
)

func demoCatalog() Catalog {
	var reviews []Review
	for i := range 40 {
		reviews = append(reviews, Review{Author: fmt.Sprintf("user%d", i), Stars: 3 + i%3, Text: strings.Repeat("nice ", 20)})
	}
	return Catalog{
		Products: map[string]Product{"p1": {
			ID: "p1", Name: "Kettle", Description: strings.Repeat("boils water. ", 50),
			Specs: map[string]string{"power": "1500W", "volume": "1.7L"}, Images: []string{"a.jpg", "b.jpg", "c.jpg"}, PricePaise: 149900,
		}},
		Reviews: map[string][]Review{"p1": reviews},
	}
}

func main() {
	c := demoCatalog()
	for _, v := range []struct {
		label string
		f     func(Catalog, string) ([]byte, error)
	}{
		{"WITHOUT: general API (phone and browser alike)", GeneralAPI},
		{"WITH:    mobile BFF", MobileBFF},
		{"WITH:    web BFF", WebBFF},
	} {
		b, err := v.f(c, "p1")
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-48s %6d bytes\n", v.label, len(b))
	}
	b, _ := MobileBFF(c, "p1")
	fmt.Println("mobile payload:", string(b))
}
