package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

// This file is a REMOTE proxy over a tiny line protocol:
//
//	request:  <user> <id>\n
//	response: OK <body>\n | ERR forbidden\n | ERR notfound\n | ERR internal\n
//
// It assumes names have no spaces and bodies no newlines. The server believes
// whatever user name it is sent: real systems authenticate the connection.

var wire = map[string]error{"forbidden": ErrForbidden, "notfound": ErrNotFound}

// serve answers requests until the listener is closed.
func serve(l net.Listener, s Reports) {
	for {
		conn, err := l.Accept()
		if err != nil {
			return
		}
		go func() {
			defer conn.Close()
			conn.SetDeadline(time.Now().Add(2 * time.Second))
			line, err := bufio.NewReader(conn).ReadString('\n')
			if err != nil {
				return
			}
			user, id, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
			body, err := s.Fetch(user, id)
			if err == nil {
				fmt.Fprintf(conn, "OK %s\n", body)
				return
			}
			code := "internal"
			for c, e := range wire {
				if errors.Is(err, e) {
					code = c
				}
			}
			fmt.Fprintf(conn, "ERR %s\n", code)
		}()
	}
}

// remote looks like a local Reports but every call crosses the network.
type remote struct {
	addr    string
	timeout time.Duration
}

func (r remote) Fetch(user, id string) (string, error) {
	if strings.ContainsAny(user, " \n") || strings.ContainsAny(id, " \n") {
		return "", errors.New("remote: user and id must not contain spaces or newlines")
	}
	conn, err := net.DialTimeout("tcp", r.addr, r.timeout)
	if err != nil {
		return "", fmt.Errorf("remote: %w", err) // a failure a local call never has
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(r.timeout))
	if _, err := fmt.Fprintf(conn, "%s %s\n", user, id); err != nil {
		return "", fmt.Errorf("remote: %w", err)
	}
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("remote: %w", err)
	}
	status, rest, _ := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
	if status == "OK" {
		return rest, nil
	}
	if e := wire[rest]; e != nil {
		return "", e
	}
	return "", errors.New("remote: server error")
}
