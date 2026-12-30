// Demo of Service Layer: a web endpoint and a nightly job place orders.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"prototypes/design-patterns/data-access-and-enterprise/service-layer/internal/repository"
	"prototypes/design-patterns/data-access-and-enterprise/service-layer/internal/service"
	"prototypes/design-patterns/data-access-and-enterprise/service-layer/internal/transport"
)

func main() {
	fmt.Println("WITHOUT: each entry point has its own copy of the rules")
	const price, limit = 40_000, service.FraudLimitCents
	web := func(qty int) bool { return price*qty <= limit }
	cron := func(qty int) bool { return true } // written later; the check was forgotten
	fmt.Printf("  qty=5: web accepts=%v, nightly job accepts=%v\n", web(5), cron(5))

	fmt.Println("WITH: both call Checkout.PlaceOrder")
	repo := repository.NewMemory(map[string]int64{"tv": price}, map[string]int{"tv": 3})
	checkout := service.NewCheckout(repo, func(c, msg string) { fmt.Printf("    email to %s: %s\n", c, msg) })
	h := transport.Handler(checkout)
	for _, qty := range []string{"5", "2"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader("customer=ada&sku=tv&qty="+qty))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		h.ServeHTTP(rec, req)
		fmt.Printf("  web qty=%s -> %d %s\n", qty, rec.Code, strings.TrimSpace(rec.Body.String()))
	}
	errs := transport.RunReorders(checkout, []transport.Subscription{
		{Customer: "bo", SKU: "tv", Qty: 5}, {Customer: "cy", SKU: "tv", Qty: 2}, {Customer: "di", SKU: "tv", Qty: 1}})
	for i, err := range errs {
		fmt.Printf("  job #%d -> %v\n", i+1, err)
	}
	fmt.Println("  orders stored:", len(repo.Orders()))
}
