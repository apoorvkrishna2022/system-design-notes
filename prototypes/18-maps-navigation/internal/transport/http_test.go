package transport_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"prototypes/18-maps-navigation/internal/demo"
	"prototypes/18-maps-navigation/internal/transport"
)

func TestAPIAndReroute(t *testing.T) {
	app, err := demo.Build(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer app.Locations.Close()
	h := transport.NewHandler(app.Services)
	do := func(method, url, body string) (int, string) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, url, strings.NewReader(body)))
		return rec.Code, rec.Body.String()
	}
	if c, b := do("GET", "/v1/nav?user=a&origin=harbor&destination=museum", ""); c != 200 || !strings.Contains(b, "polyline") {
		t.Fatal(c, b)
	}
	trip, _ := app.Nav.Trip("a")
	mid := trip.Path[len(trip.Path)/2].Pos
	out, err := app.Nav.ReportIncident(mid, 800, 0.05)
	if err != nil || len(out) != 1 || !out[0].Switched || out[0].NewETA >= out[0].OldETA {
		t.Fatal(out, err)
	}
	body := `{"user":"p","locs":[{"lat":12.9,"lon":77.5,"ts":1}]}`
	if _, b := do("POST", "/v1/locations", body); !strings.Contains(b, `"stored":1`) {
		t.Fatal(b)
	}
	if _, b := do("POST", "/v1/locations", body); !strings.Contains(b, `"stored":0`) {
		t.Fatal("retry stored twice", b)
	}
	if c, _ := do("GET", "/v1/nav?origin=nowhere&destination=museum", ""); c != 404 {
		t.Fatal(c)
	}
	if c, b := do("GET", "/v1/tiles/12/2930/1898.svg", ""); c != 200 || !strings.HasPrefix(b, "<svg") {
		t.Fatal(c)
	}
}
