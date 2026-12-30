package websocket

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	maxMessage   = 1 << 20
	writeTimeout = 5 * time.Second // a reader this slow is disconnected
)

// Conn is one end of a WebSocket connection. One goroutine may read while any
// number of goroutines write.
type Conn struct {
	raw      net.Conn
	r        *bufio.Reader
	isClient bool
	wmu      sync.Mutex // frames must not interleave on the wire
}

func (c *Conn) write(opcode byte, payload []byte) error {
	b, err := encodeFrame(true, opcode, payload, c.isClient)
	if err != nil {
		return err
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	c.raw.SetWriteDeadline(time.Now().Add(writeTimeout))
	_, err = c.raw.Write(b)
	return err
}

// WriteText sends one text message.
func (c *Conn) WriteText(msg []byte) error { return c.write(opText, msg) }

// SetReadDeadline makes a silent connection fail instead of living forever.
func (c *Conn) SetReadDeadline(t time.Time) error { return c.raw.SetReadDeadline(t) }

// ReadMessage returns the next complete message. It reassembles fragments and
// answers ping and close frames on the way; control frames may arrive in the
// middle of a fragmented message.
func (c *Conn) ReadMessage() ([]byte, error) {
	var msg []byte
	var kind byte // opcode of the message being assembled, 0 if none
	for {
		f, err := readFrame(c.r, maxMessage-len(msg))
		if err == nil && f.masked == c.isClient {
			err = &protocolError{CloseProtocolError, "clients must mask, servers must not"}
		}
		if err != nil {
			var pe *protocolError
			if errors.As(err, &pe) {
				c.Close(pe.code)
			}
			return nil, err
		}
		switch f.opcode {
		case opPing:
			if err := c.write(opPong, f.payload); err != nil {
				return nil, err
			}
			continue
		case opPong:
			continue
		case opClose:
			c.Close(CloseNormal)
			return nil, io.EOF
		case opText, opBinary:
			if kind != 0 {
				c.Close(CloseProtocolError)
				return nil, &protocolError{CloseProtocolError, "new message inside a fragmented one"}
			}
			kind = f.opcode
		case opContinuation:
			if kind == 0 {
				c.Close(CloseProtocolError)
				return nil, &protocolError{CloseProtocolError, "continuation without a start"}
			}
		default:
			c.Close(CloseProtocolError)
			return nil, &protocolError{CloseProtocolError, "unknown opcode"}
		}
		msg = append(msg, f.payload...)
		if !f.fin {
			continue
		}
		if kind == opText && !utf8.Valid(msg) {
			c.Close(CloseBadData)
			return nil, &protocolError{CloseBadData, "text is not UTF-8"}
		}
		return msg, nil
	}
}

// Close sends a close frame with the status code and drops the connection.
func (c *Conn) Close(code int) error {
	c.write(opClose, binary.BigEndian.AppendUint16(nil, uint16(code)))
	return c.raw.Close()
}

// Abort drops the TCP connection without saying goodbye, like a dead process.
func (c *Conn) Abort() error { return c.raw.Close() }
