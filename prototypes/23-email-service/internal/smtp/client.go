package smtp

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"
)

type Client struct {
	Trace func(string) // observes the conversation; may be nil
}

// Send delivers one message. Recipients the server permanently refuses are
// returned in rejected; any error means the others did not get it.
func (c *Client) Send(addr, from string, to []string, raw []byte) (rejected map[string]error, err error) {
	conn, err := net.DialTimeout("tcp", addr, time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(timeout))
	r := bufio.NewReader(conn)
	trace := func(s string) {
		if c.Trace != nil {
			c.Trace(s)
		}
	}
	exchange := func(send string, want int) error {
		if send != "" {
			trace("C: " + send)
			if _, err := fmt.Fprintf(conn, "%s\r\n", send); err != nil {
				return err
			}
		}
		line, err := readLine(r)
		if err != nil {
			return err
		}
		trace("S: " + line)
		var code int
		if _, err := fmt.Sscanf(line, "%d", &code); err != nil {
			return err
		}
		if code != want {
			return &Error{code, strings.TrimSpace(line[min(3, len(line)):])}
		}
		return nil
	}
	if err := exchange("", 220); err != nil {
		return nil, err
	}
	_, domain, _ := strings.Cut(from, "@")
	if err := exchange("EHLO "+clean(domain), 250); err != nil {
		return nil, err
	}
	if err := exchange("MAIL FROM:<"+clean(from)+">", 250); err != nil {
		return nil, err
	}
	rejected = map[string]error{}
	for _, rcpt := range to {
		if err := exchange("RCPT TO:<"+clean(rcpt)+">", 250); Permanent(err) {
			rejected[rcpt] = err
		} else if err != nil {
			return nil, err
		}
	}
	if len(rejected) == len(to) {
		return rejected, nil
	}
	if err := exchange("DATA", 354); err != nil {
		return rejected, err
	}
	// Dot stuffing: a lone "." ends the data, so any line that starts with a dot
	// gets one more, which the server strips.
	lines := strings.Split(string(raw), "\r\n")
	for i, l := range lines {
		if strings.HasPrefix(l, ".") {
			lines[i] = "." + l
		}
	}
	if _, err := fmt.Fprintf(conn, "%s\r\n", strings.Join(lines, "\r\n")); err != nil {
		return rejected, err
	}
	trace(fmt.Sprintf("C: <%d bytes of headers and body>", len(raw)))
	if err := exchange(".", 250); err != nil {
		return rejected, err
	}
	_ = exchange("QUIT", 221) // already accepted; a failed goodbye must not cause a resend
	return rejected, nil
}
