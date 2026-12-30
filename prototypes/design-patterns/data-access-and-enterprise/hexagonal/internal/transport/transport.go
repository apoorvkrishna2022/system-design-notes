// Package transport holds two driving adapters: HTTP and a command line.
package transport

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/domain"
	"prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/port"
)

func HTTP(app port.Payments) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /payments/{key}", func(w http.ResponseWriter, r *http.Request) {
		cents, err := strconv.ParseInt(r.URL.Query().Get("cents"), 10, 64)
		if err != nil {
			http.Error(w, "bad cents", http.StatusBadRequest)
			return
		}
		p, err := app.Pay(r.PathValue("key"), cents)
		switch {
		case err == nil:
			fmt.Fprintln(w, p.Ref)
		case errors.Is(err, domain.ErrDeclined):
			http.Error(w, err.Error(), http.StatusPaymentRequired)
		case errors.Is(err, domain.ErrMismatch):
			http.Error(w, err.Error(), http.StatusConflict)
		case errors.Is(err, domain.ErrInvalid):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			http.Error(w, "internal error", http.StatusInternalServerError)
		}
	})
	return mux
}

// CLI runs lines of the form "pay <key> <cents>".
func CLI(app port.Payments, in string, out io.Writer) {
	for line := range strings.Lines(in) {
		var key string
		var cents int64
		if _, err := fmt.Sscanf(line, "pay %s %d", &key, &cents); err != nil {
			fmt.Fprintln(out, "  usage: pay <key> <cents>")
			continue
		}
		p, err := app.Pay(key, cents)
		fmt.Fprintf(out, "  cli %s -> ref=%q err=%v\n", key, p.Ref, err)
	}
}
