// Package view renders the model. It decides how things look and nothing else.
package view

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"

	"prototypes/design-patterns/data-access-and-enterprise/mvc/internal/domain"
)

type View interface {
	ContentType() string
	Render(w io.Writer, tickets []domain.Ticket) error
}

// html/template escapes by context, so a title cannot inject markup.
var page = template.Must(template.New("list").Parse(
	`<ul>{{range .}}<li>#{{.ID}} {{.Title}}{{if .Closed}} (closed){{end}}</li>{{end}}</ul>`))

type HTML struct{}

func (HTML) ContentType() string                         { return "text/html; charset=utf-8" }
func (HTML) Render(w io.Writer, t []domain.Ticket) error { return page.Execute(w, t) }

type JSON struct{}

func (JSON) ContentType() string { return "application/json" }
func (JSON) Render(w io.Writer, t []domain.Ticket) error {
	return json.NewEncoder(w).Encode(t)
}

type Text struct{}

func (Text) ContentType() string { return "text/plain; charset=utf-8" }
func (Text) Render(w io.Writer, tickets []domain.Ticket) error {
	for _, t := range tickets {
		mark := " "
		if t.Closed {
			mark = "x"
		}
		if _, err := fmt.Fprintf(w, "    [%s] %d %q\n", mark, t.ID, t.Title); err != nil {
			return err
		}
	}
	return nil
}
