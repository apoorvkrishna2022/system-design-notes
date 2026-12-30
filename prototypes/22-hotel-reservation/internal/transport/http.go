// Package transport is the HTTP API. It decodes requests, calls a service and
// encodes the answer; no business rules live here.
package transport

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"prototypes/22-hotel-reservation/internal/domain"
	"prototypes/22-hotel-reservation/internal/repository"
	"prototypes/22-hotel-reservation/internal/service"
)

func NewHandler(s *service.Reservations, avail *service.Availability, hotels repository.HotelRepository) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/hotels/{id}", func(w http.ResponseWriter, r *http.Request) {
		h, err := hotels.Hotel(r.PathValue("id"))
		reply(w, 200, h, err)
	})
	mux.HandleFunc("GET /v1/hotels/{id}/availability", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		days, err := avail.Lookup(r.PathValue("id"), q.Get("roomType"), q.Get("start"), q.Get("end"))
		reply(w, 200, days, err)
	})
	// The "reservation order" page: hand out the idempotency key before the click.
	mux.HandleFunc("POST /v1/reservation-ids", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 201, map[string]string{"reservationID": rand.Text()}, nil)
	})
	mux.HandleFunc("POST /v1/reservations", func(w http.ResponseWriter, r *http.Request) {
		var req domain.Request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
			reply(w, 0, nil, fmt.Errorf("%w: %v", domain.ErrBadRequest, err))
			return
		}
		res, dup, err := s.Book(req)
		code := 201
		if dup {
			code = 200
			w.Header().Set("Idempotent-Replay", "true")
		}
		reply(w, code, res, err)
	})
	mux.HandleFunc("GET /v1/reservations", func(w http.ResponseWriter, r *http.Request) {
		list, err := s.History(r.URL.Query().Get("guest"))
		reply(w, 200, list, err)
	})
	mux.HandleFunc("GET /v1/reservations/{id}", func(w http.ResponseWriter, r *http.Request) {
		res, err := s.Get(r.PathValue("id"))
		reply(w, 200, res, err)
	})
	mux.HandleFunc("DELETE /v1/reservations/{id}", func(w http.ResponseWriter, r *http.Request) {
		res, err := s.Cancel(r.PathValue("id"))
		reply(w, 200, res, err)
	})
	return mux
}

func reply(w http.ResponseWriter, code int, v any, err error) {
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound), errors.Is(err, domain.ErrNoSuchDay):
			code = 404
		case errors.Is(err, domain.ErrNoRooms), errors.Is(err, domain.ErrKeyReused):
			code = 409
		case errors.Is(err, domain.ErrDeclined):
			code = 402
		case errors.Is(err, domain.ErrBadRequest):
			code = 400
		default:
			code = 500
		}
		v = map[string]string{"error": err.Error()}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
