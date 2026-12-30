package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
)

// User is the internal entity. Some fields must never leave the server and
// some must never be set by a client.
type User struct {
	ID           int
	FirstName    string
	LastName     string
	Email        string
	PasswordHash string
	IsAdmin      bool
}

// CreateUserRequest lists exactly what a client may set.
type CreateUserRequest struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

// UserResponse lists exactly what a client may see. It is shaped for the
// consumer (display_name), not for the table.
type UserResponse struct {
	ID          int    `json:"id"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
}

func toResponse(u User) UserResponse {
	return UserResponse{ID: u.ID, DisplayName: strings.TrimSpace(u.FirstName + " " + u.LastName), Email: u.Email}
}

type users struct {
	mu   sync.Mutex
	list []User
}

func (s *users) add(u User) User {
	s.mu.Lock()
	defer s.mu.Unlock()
	u.ID = len(s.list) + 1
	s.list = append(s.list, u)
	return u
}

// naiveHandler decodes into and encodes from the entity itself.
func naiveHandler(s *users) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		u.PasswordHash = "stored-hash-placeholder"
		json.NewEncoder(w).Encode(s.add(u))
	}
}

func dtoHandler(s *users) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateUserRequest
		dec := json.NewDecoder(io.LimitReader(r.Body, 1<<16))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if !strings.Contains(req.Email, "@") {
			http.Error(w, "invalid email", http.StatusUnprocessableEntity)
			return
		}
		u := s.add(User{FirstName: req.FirstName, LastName: req.LastName, Email: req.Email,
			PasswordHash: "stored-hash-placeholder"})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(toResponse(u))
	}
}
