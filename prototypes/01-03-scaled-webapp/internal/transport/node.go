// Package transport turns requests into service calls: Node is the in-process
// form used by the demo, HTTP the network form used by -serve.
package transport

import (
	"errors"
	"sync/atomic"

	"prototypes/01-03-scaled-webapp/internal/domain"
	"prototypes/01-03-scaled-webapp/internal/machine"
	"prototypes/01-03-scaled-webapp/internal/service"
)

// Request and Response are the in-process form of an HTTP exchange.
type Request struct {
	Op      string // "login", "post", "timeline"
	User    string // login
	Token   string
	Text    string
	Media   bool
	ForUser string // whose timeline
	MinLSN  int
}

type Response struct {
	Status int
	Token  string
	Posts  []domain.Post
	LSN    int
	Server string
}

// Node is one web server: a machine running the application.
type Node struct {
	Name string
	CPU  *machine.Machine
	App  *service.Microblog
	down atomic.Bool
}

func (n *Node) Healthy() bool { return !n.down.Load() }
func (n *Node) Kill()         { n.down.Store(true) }

func (n *Node) Serve(r Request) (Response, error) {
	if n.down.Load() {
		return Response{}, domain.ErrUnavailable
	}
	n.CPU.Run(machine.WebCPU)
	res := Response{Status: 200, Server: n.Name}
	var err error
	switch r.Op {
	case "login":
		res.Token = n.App.Login(r.User)
	case "post":
		res.LSN, err = n.App.Publish(r.Token, r.Text, r.Media)
	case "timeline":
		res.Posts, err = n.App.Timeline(r.Token, r.ForUser, r.MinLSN)
	default:
		res.Status = 404
	}
	switch {
	case errors.Is(err, domain.ErrUnauthorized):
		res.Status = 401
	case err != nil:
		res.Status = 500
	}
	return res, nil
}
