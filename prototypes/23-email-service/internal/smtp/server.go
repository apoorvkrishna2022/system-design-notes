package smtp

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// Receiver is the mail-accepting logic behind the server. An *Error picks the
// reply code; any other error becomes 451 (try again).
type Receiver interface {
	CheckRecipient(addr string) error
	Accept(recipients []string, raw []byte) error
}

type Server struct {
	ln   net.Listener
	recv Receiver
	wg   sync.WaitGroup
}

func Listen(addr string, recv Receiver) (*Server, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	s := &Server{ln: ln, recv: recv}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			s.wg.Add(1)
			go func() {
				defer s.wg.Done()
				s.session(conn)
			}()
		}
	}()
	return s, nil
}

func (s *Server) Addr() string { return s.ln.Addr().String() }
func (s *Server) Close()       { s.ln.Close(); s.wg.Wait() }

// readLine refuses lines longer than the reader's buffer (one whole message) so
// a client cannot exhaust memory.
func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadSlice('\n')
	return strings.TrimRight(string(line), "\r\n"), err
}

func (s *Server) session(conn net.Conn) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(timeout))
	r := bufio.NewReaderSize(conn, MaxMessage+2)
	say := func(code int, msg string) { fmt.Fprintf(conn, "%d %s\r\n", code, msg) }
	reply := func(err error, ok string) bool {
		var se *Error
		switch {
		case err == nil:
			say(250, ok)
		case errors.As(err, &se):
			say(se.Code, se.Msg)
		default:
			say(451, "local error: "+clean(err.Error()))
		}
		return err == nil
	}
	say(220, "ready")
	var from string
	var rcpts []string
	for {
		line, err := readLine(r)
		if err != nil {
			return
		}
		cmd := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
			say(250, "hello")
		case strings.HasPrefix(cmd, "MAIL FROM:<") && strings.HasSuffix(line, ">"):
			from, rcpts = line[11:len(line)-1], nil
			say(250, "OK")
		case strings.HasPrefix(cmd, "RCPT TO:<") && strings.HasSuffix(line, ">"):
			addr := line[9 : len(line)-1]
			switch {
			case from == "":
				say(503, "need MAIL first")
			case len(rcpts) >= maxRcpts:
				say(452, "too many recipients")
			case reply(s.recv.CheckRecipient(addr), "OK"):
				rcpts = append(rcpts, addr)
			}
		case cmd == "DATA":
			if len(rcpts) == 0 {
				say(503, "need RCPT first")
				continue
			}
			say(354, "end with <CRLF>.<CRLF>")
			var data []string
			size := 0
			for {
				l, err := readLine(r)
				if err != nil {
					return
				}
				if l == "." {
					break
				}
				l = strings.TrimPrefix(l, ".") // undo dot stuffing
				if size += len(l) + 2; size <= MaxMessage {
					data = append(data, l)
				}
			}
			if size > MaxMessage {
				say(552, "message too large")
			} else {
				reply(s.recv.Accept(rcpts, []byte(strings.Join(data, "\r\n"))), "queued")
			}
			from, rcpts = "", nil
		case cmd == "QUIT":
			say(221, "bye")
			return
		default:
			say(502, "command not implemented")
		}
	}
}
