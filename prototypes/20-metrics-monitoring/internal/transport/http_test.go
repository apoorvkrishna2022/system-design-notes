package transport

import (
	"net/http/httptest"
	"testing"

	"prototypes/20-metrics-monitoring/internal/repository"
	"prototypes/20-metrics-monitoring/internal/service"
)

func TestSilenceEndpointNeedsToken(t *testing.T) {
	m, err := service.NewManager(repository.FileOutbox{Path: t.TempDir() + "/o"})
	if err != nil {
		t.Fatal(err)
	}
	h := API{Manager: m, AdminToken: "right", Now: func() int64 { return 0 }}.Handler()
	for token, want := range map[string]int{"": 403, "Bearer wrong": 403, "Bearer right": 200} {
		r := httptest.NewRequest("POST", "/silences?alertname=A&minutes=5", nil)
		r.Header.Set("Authorization", token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%q -> %d", token, w.Code)
		}
	}
}
