package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/txdb"
)

func TestHTTPEndToEnd(t *testing.T) {
	handler, syncer, err := build(txdb.New())
	if err != nil {
		t.Fatal(err)
	}
	defer syncer.Stop()
	srv := httptest.NewServer(handler)
	defer srv.Close()
	start := time.Now().AddDate(0, 0, 1).Format(time.DateOnly)
	end := time.Now().AddDate(0, 0, 3).Format(time.DateOnly)
	body, _ := json.Marshal(domain.Request{ID: "h", Guest: "g", Hotel: "245", RoomType: "king", Start: start, End: end, Count: 2})
	for i, want := range []int{201, 200} {
		resp, err := http.Post(srv.URL+"/v1/reservations", "application/json", bytes.NewReader(body))
		if err != nil || resp.StatusCode != want {
			t.Fatal(i, resp.StatusCode, err)
		}
		resp.Body.Close()
	}
	syncer.CatchUp()
	resp, err := http.Get(srv.URL + "/v1/hotels/245/availability?roomType=king&start=" + start + "&end=" + end)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var days []struct {
		Available int
		From      string
	}
	if err := json.NewDecoder(resp.Body).Decode(&days); err != nil || len(days) != 2 || days[0].Available != 9 || days[0].From != "cache" {
		t.Fatalf("%v %+v", err, days)
	}
	bad, err := http.Get(srv.URL + "/v1/hotels/245/availability?roomType=king&start=x&end=y")
	if err != nil || bad.StatusCode != 400 {
		t.Fatal(bad.StatusCode, err)
	}
}
