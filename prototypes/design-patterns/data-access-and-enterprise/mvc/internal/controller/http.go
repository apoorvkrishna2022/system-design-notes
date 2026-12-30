// Package controller turns requests into model operations and picks a view.
package controller

import (
	"net/http"
	"strconv"

	"prototypes/design-patterns/data-access-and-enterprise/mvc/internal/domain"
	"prototypes/design-patterns/data-access-and-enterprise/mvc/internal/view"
)

// Model is what the controller needs from the model.
type Model interface {
	Add(title string) (domain.Ticket, error)
	Close(id int) error
	All() []domain.Ticket
}

func New(m Model) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tickets", func(w http.ResponseWriter, r *http.Request) {
		var v view.View = view.HTML{}
		switch r.URL.Query().Get("format") {
		case "json":
			v = view.JSON{}
		case "text":
			v = view.Text{}
		}
		w.Header().Set("Content-Type", v.ContentType())
		_ = v.Render(w, m.All()) // headers are sent; nothing useful to do on error
	})
	mux.HandleFunc("POST /tickets", func(w http.ResponseWriter, r *http.Request) {
		if _, err := m.Add(r.FormValue("title")); err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		http.Redirect(w, r, "/tickets", http.StatusSeeOther)
	})
	mux.HandleFunc("POST /tickets/{id}/close", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err == nil {
			err = m.Close(id)
		}
		if err != nil {
			http.Error(w, domain.ErrNotFound.Error(), http.StatusNotFound)
			return
		}
		http.Redirect(w, r, "/tickets", http.StatusSeeOther)
	})
	return mux
}
