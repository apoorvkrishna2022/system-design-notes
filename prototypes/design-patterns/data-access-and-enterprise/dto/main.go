// Demo of Data Transfer Objects on a signup endpoint.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

func call(h http.Handler, body string) string {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/users", strings.NewReader(body)))
	return fmt.Sprintf("%d %s", rec.Code, strings.TrimSpace(rec.Body.String()))
}

func main() {
	evil := `{"first_name":"Eve","email":"eve@example.com","IsAdmin":true}`
	ok := `{"first_name":"Ada","last_name":"Lovelace","email":"ada@example.com"}`

	fmt.Println("WITHOUT: the entity is the API")
	s := &users{}
	fmt.Println("  ", call(naiveHandler(s), evil))
	fmt.Println("   eve is admin:", s.list[0].IsAdmin, "(mass assignment), hash sent to the client")

	fmt.Println("WITH: request and response DTOs")
	s = &users{}
	fmt.Println("  ", call(dtoHandler(s), evil))
	fmt.Println("  ", call(dtoHandler(s), ok))
}
