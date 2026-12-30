// Demo of Hexagonal (Ports and Adapters) architecture on a payment service.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"

	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/gateway"
	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/repository"
	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/service"
	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/transport"
)

func main() {
	fmt.Println("WITHOUT: the handler calls the vendor itself, with no core in between")
	vendor := &gateway.Alpha{}
	attempt := 0
	naive := func(cents int64) { // no core, so nobody owns the idempotency rule
		attempt++
		_, _ = vendor.Charge(fmt.Sprintf("request-%d", attempt), cents)
	}
	naive(2500)
	naive(2500) // client retries after a timeout
	fmt.Println("  one purchase, vendor charges:", vendor.Charges)

	fmt.Println("WITH: HTTP and CLI drive one core; the core drives ports")
	alpha := &gateway.Alpha{}
	app := service.New(repository.NewMemory(), alpha)
	h := transport.HTTP(app)
	for _, target := range []string{"/payments/order-1?cents=2500", "/payments/order-1?cents=2500", "/payments/order-2?cents=999999"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, target, nil))
		fmt.Printf("  http %s -> %d %s\n", target, rec.Code, strings.TrimSpace(rec.Body.String()))
	}
	fmt.Println("  vendor charges:", alpha.Charges)
	transport.CLI(app, "pay order-1 2500\npay order-3 100\n", os.Stdout)

	fmt.Println("Swap the processor adapter; service code is untouched")
	transport.CLI(service.New(repository.NewMemory(), gateway.Beta{}), "pay order-4 4200\n", os.Stdout)
}
