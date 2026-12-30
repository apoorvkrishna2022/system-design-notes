package transport

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"prototypes/07-unique-id/internal/clock"
	"prototypes/07-unique-id/internal/repository"
	"prototypes/07-unique-id/internal/service"
	"prototypes/07-unique-id/internal/uuid"
)

func TestRoutes(t *testing.T) {
	wall := &clock.System{}
	gen, err := service.NewGenerator(1, 1, wall, service.Refuse, nil)
	if err != nil {
		t.Fatal(err)
	}
	tickets, err := service.NewTicketServer(repository.NewMemoryHighWater(), 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(NewHandler(Deps{gen, tickets, uuid.NewV7(wall), wall.Skew}))
	defer srv.Close()
	for _, tc := range [][3]string{
		{"GET", "/id?n=3", "base62"}, {"GET", "/uuid", "v7"}, {"GET", "/ticket", "ticket"},
		{"GET", "/id?n=0", "error"}, {"GET", "/decode/x", "error"},
		{"POST", "/clock?skew=-60000", "skewed"}, {"GET", "/id", "clock moved backwards"},
	} {
		req, _ := http.NewRequest(tc[0], srv.URL+tc[1], nil)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if !strings.Contains(string(b), tc[2]) {
			t.Fatalf("%v: %s", tc, b)
		}
	}
}
