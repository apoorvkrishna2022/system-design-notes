// Package resp is a minimal version of RESP, the Redis wire protocol.
//
// A command is an array of length-prefixed strings:  *2 CRLF $3 CRLF GET CRLF $1 CRLF k CRLF
// A reply starts with a type byte: + status, - error, : integer,
// $ string ($-1 means "no value"), * array.
// Length prefixes mean values may contain any byte, including newlines.
package resp

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

const maxArgs, maxBulk = 64, 1 << 16

var errProtocol = errors.New("protocol error")

func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadSlice('\n') // fails instead of growing without bound
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(string(line), "\r\n"), nil
}

func readLen(r *bufio.Reader, prefix byte, limit int) (int, error) {
	line, err := readLine(r)
	if err != nil {
		return 0, err
	}
	if len(line) < 2 || line[0] != prefix {
		return 0, errProtocol
	}
	n, err := strconv.Atoi(line[1:])
	if err != nil || n > limit {
		return 0, errProtocol
	}
	return n, nil
}

func readBulk(r *bufio.Reader, n int) (string, error) {
	buf := make([]byte, n+2) // payload + CRLF
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", err
	}
	return string(buf[:n]), nil
}

// ReadCommand reads one client command.
func ReadCommand(r *bufio.Reader) ([]string, error) {
	n, err := readLen(r, '*', maxArgs)
	if err != nil {
		return nil, err
	}
	if n < 1 {
		return nil, errProtocol
	}
	args := make([]string, n)
	for i := range args {
		size, err := readLen(r, '$', maxBulk)
		if err != nil {
			return nil, err
		}
		if size < 0 {
			return nil, errProtocol
		}
		if args[i], err = readBulk(r, size); err != nil {
			return nil, err
		}
	}
	return args, nil
}

// Command encodes a command for the wire.
func Command(args ...string) []byte {
	b := append([]byte("*"), strconv.Itoa(len(args))...)
	b = append(b, "\r\n"...)
	for _, a := range args {
		b = append(b, '$')
		b = append(b, strconv.Itoa(len(a))...)
		b = append(b, "\r\n"...)
		b = append(b, a...)
		b = append(b, "\r\n"...)
	}
	return b
}

// Server-side reply encoders.
const (
	OK   = "+OK\r\n"
	Null = "$-1\r\n"
)

func Int(n int64) string     { return ":" + strconv.FormatInt(n, 10) + "\r\n" }
func Error(s string) string  { return "-ERR " + s + "\r\n" }
func String(s string) string { return "$" + strconv.Itoa(len(s)) + "\r\n" + s + "\r\n" }

func Ints(ns ...int64) string {
	s := "*" + strconv.Itoa(len(ns)) + "\r\n"
	for _, n := range ns {
		s += Int(n)
	}
	return s
}

// Reply is a decoded server answer.
type Reply struct {
	Str  string
	Int  int64
	Nil  bool
	List []int64
}

// ReadReply reads one server answer.
func ReadReply(r *bufio.Reader) (Reply, error) {
	line, err := readLine(r)
	if err != nil {
		return Reply{}, err
	}
	if line == "" {
		return Reply{}, errProtocol
	}
	body := line[1:]
	switch line[0] {
	case '+':
		return Reply{Str: body}, nil
	case '-':
		return Reply{}, errors.New(body)
	case ':':
		n, err := strconv.ParseInt(body, 10, 64)
		return Reply{Int: n}, err
	case '$':
		n, err := strconv.Atoi(body)
		if err != nil || n > maxBulk {
			return Reply{}, errProtocol
		}
		if n < 0 {
			return Reply{Nil: true}, nil
		}
		s, err := readBulk(r, n)
		return Reply{Str: s}, err
	case '*':
		n, err := strconv.Atoi(body)
		if err != nil || n < 0 || n > maxArgs {
			return Reply{}, errProtocol
		}
		var rep Reply
		for i := 0; i < n; i++ {
			v, err := readLen(r, ':', 1<<62)
			if err != nil {
				return Reply{}, err
			}
			rep.List = append(rep.List, int64(v))
		}
		return rep, nil
	}
	return Reply{}, errProtocol
}
