package controller_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"prototypes/design-patterns/data-access-and-enterprise/mvc/internal/controller"
	"prototypes/design-patterns/data-access-and-enterprise/mvc/internal/repository"
)

func do(h http.Handler, method, target, body string) (int, string) {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func TestFlowAndEscaping(t *testing.T) {
	h := controller.New(&repository.Tickets{})
	if code, _ := do(h, "POST", "/tickets", "title=%3Cscript%3E"); code != http.StatusSeeOther {
		t.Fatal(code)
	}
	if code, _ := do(h, "POST", "/tickets", "title=+"); code != http.StatusUnprocessableEntity {
		t.Fatal(code)
	}
	if code, _ := do(h, "POST", "/tickets/9/close", ""); code != http.StatusNotFound {
		t.Fatal(code)
	}
	do(h, "POST", "/tickets/1/close", "")
	_, html := do(h, "GET", "/tickets", "")
	if strings.Contains(html, "<script>") || !strings.Contains(html, "(closed)") {
		t.Fatal(html)
	}
	if _, js := do(h, "GET", "/tickets?format=json", ""); !strings.Contains(js, `"Closed":true`) {
		t.Fatal(js)
	}
}
