package kvstore

import (
	"bufio"
	"net"
	"time"

	"prototypes/04-rate-limiter/internal/resp"
)

// Client is a Server connection pool.
type Client struct {
	addr string
	pool chan *conn
}

type conn struct {
	c net.Conn
	r *bufio.Reader
}

func NewClient(addr string) *Client { return &Client{addr: addr, pool: make(chan *conn, 64)} }

const timeout = 500 * time.Millisecond // a slow limiter must not stall the API

// Do sends one command and waits for its reply.
func (c *Client) Do(args ...string) (resp.Reply, error) {
	var cn *conn
	select {
	case cn = <-c.pool:
	default:
		nc, err := net.DialTimeout("tcp", c.addr, timeout)
		if err != nil {
			return resp.Reply{}, err
		}
		cn = &conn{nc, bufio.NewReader(nc)}
	}
	cn.c.SetDeadline(time.Now().Add(timeout))
	if _, err := cn.c.Write(resp.Command(args...)); err != nil {
		cn.c.Close()
		return resp.Reply{}, err
	}
	rep, err := resp.ReadReply(cn.r)
	if err != nil {
		cn.c.Close() // the stream may be out of step; never reuse it
		return resp.Reply{}, err
	}
	select {
	case c.pool <- cn:
	default:
		cn.c.Close()
	}
	return rep, nil
}
