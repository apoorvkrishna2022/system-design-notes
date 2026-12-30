// Package transport maps HTTP requests to service calls. No business logic.
package transport

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"prototypes/16-proximity-service/internal/domain"
	"prototypes/16-proximity-service/internal/geohash"
	"prototypes/16-proximity-service/internal/service"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	code := 400
	if errors.Is(err, domain.ErrNotFound) {
		code = 404
	}
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

var errCoordinates = errors.New("valid latitude and longitude required")

func queryPoint(r *http.Request) (domain.Point, bool) {
	lat, e1 := strconv.ParseFloat(r.URL.Query().Get("latitude"), 64)
	lon, e2 := strconv.ParseFloat(r.URL.Query().Get("longitude"), 64)
	p := domain.Point{Lat: lat, Lon: lon}
	return p, e1 == nil && e2 == nil && p.Valid()
}

func intParam(r *http.Request, name string, def, lo, hi int) int {
	v, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil {
		return def
	}
	return min(max(v, lo), hi)
}

// NewHandler exposes the chapter's API. In production a load balancer routes
// /search to the LBS fleet and /businesses to the Business service.
func NewHandler(lbs *service.LBS, businesses *service.Businesses) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/search/nearby", func(w http.ResponseWriter, r *http.Request) {
		p, ok := queryPoint(r)
		if !ok {
			fail(w, errCoordinates)
			return
		}
		radius := float64(intParam(r, "radius", 5000, 1, 50000))
		res := lbs.Search(p, radius, intParam(r, "limit", 20, 1, 100))
		writeJSON(w, 200, map[string]any{
			"precision": geohash.PrecisionFor(p, radius), "cells": geohash.Cover(p, radius), "businesses": res,
		})
	})
	mux.HandleFunc("GET /v1/search/nearest", func(w http.ResponseWriter, r *http.Request) {
		p, ok := queryPoint(r)
		if !ok {
			fail(w, errCoordinates)
			return
		}
		writeJSON(w, 200, lbs.Nearest(p, intParam(r, "k", 3, 1, 100)))
	})
	save := func(w http.ResponseWriter, r *http.Request, id int) {
		var b domain.Business
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&b); err != nil {
			fail(w, domain.ErrInvalid)
			return
		}
		b.ID = id
		saved, err := businesses.Save(b)
		if err != nil {
			fail(w, err)
			return
		}
		writeJSON(w, 200, saved)
	}
	mux.HandleFunc("POST /v1/businesses", func(w http.ResponseWriter, r *http.Request) { save(w, r, 0) })
	mux.HandleFunc("/v1/businesses/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id <= 0 {
			fail(w, domain.ErrNotFound)
			return
		}
		switch r.Method {
		case http.MethodGet:
			b, err := businesses.Get(id)
			if err != nil {
				fail(w, err)
				return
			}
			writeJSON(w, 200, b)
		case http.MethodPut:
			save(w, r, id)
		case http.MethodDelete:
			if err := businesses.Delete(id); err != nil {
				fail(w, err)
				return
			}
			writeJSON(w, 200, map[string]int{"deleted": id})
		default:
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		}
	})
	// In production this runs on a schedule; here you trigger it by hand.
	mux.HandleFunc("POST /admin/sync", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]int{"applied": lbs.Sync()})
	})
	return mux
}
