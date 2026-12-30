// Package transport translates HTTP to service calls and errors to status
// codes. No business rules live here.
package transport

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"prototypes/design-patterns/data-access-and-enterprise/service-layer/internal/domain"
	"prototypes/design-patterns/data-access-and-enterprise/service-layer/internal/service"
)

func Handler(c *service.Checkout) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", func(w http.ResponseWriter, r *http.Request) {
		qty, err := strconv.Atoi(r.FormValue("qty"))
		if err != nil {
			http.Error(w, "qty must be a number", http.StatusBadRequest)
			return
		}
		o, err := c.PlaceOrder(r.FormValue("customer"), r.FormValue("sku"), qty)
		switch {
		case err == nil:
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w, "%d cents\n", o.Cents)
		case errors.Is(err, domain.ErrOutOfStock):
			http.Error(w, err.Error(), http.StatusConflict)
		case errors.Is(err, domain.ErrNoProduct):
			http.Error(w, err.Error(), http.StatusNotFound)
		default:
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		}
	})
	return mux
}
