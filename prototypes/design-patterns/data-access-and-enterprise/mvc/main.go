// Demo of MVC on a support-ticket list.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"prototypes/design-patterns/data-access-and-enterprise/mvc/internal/controller"
	"prototypes/design-patterns/data-access-and-enterprise/mvc/internal/repository"
)

func main() {
	title := "<script>steal()</script>"
	fmt.Println("WITHOUT: one function parses, stores and concatenates HTML")
	fmt.Println("    " + "<li>" + title + "</li>  <- script runs in the agent's browser")

	fmt.Println("WITH: controller -> model; one model, three views")
	h := controller.New(&repository.Tickets{})
	send := func(method, target, form string) string {
		r := httptest.NewRequest(method, target, strings.NewReader(form))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if method == http.MethodPost {
			fmt.Printf("  %s %s -> %d\n", method, target, w.Code)
		}
		return w.Body.String()
	}
	send(http.MethodPost, "/tickets", "title=refund+not+received")
	send(http.MethodPost, "/tickets", "title="+title)
	send(http.MethodPost, "/tickets/1/close", "")
	fmt.Println("  text view:\n" + strings.TrimRight(send(http.MethodGet, "/tickets?format=text", ""), "\n"))
	fmt.Println("  html view:", send(http.MethodGet, "/tickets", ""))
	fmt.Print("  json view: ", send(http.MethodGet, "/tickets?format=json", ""))
}
