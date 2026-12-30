// Package transport exposes the services over HTTP and a binary TCP protocol.
package transport

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"

	"prototypes/19-message-queue/internal/codec"
	"prototypes/19-message-queue/internal/domain"
	"prototypes/19-message-queue/internal/service"
)

// A small binary protocol over raw TCP, showing what a queue protocol needs:
// length-prefixed frames (TCP is a byte stream with no message boundaries) and
// records that travel in the same format they are stored in.
//
//	request : u32 length | u8 api | u16 topic length | topic | u32 partition | body
//	  api 1 PRODUCE  body = i8 acks | records...
//	  api 2 FETCH    body = u64 offset | u32 max records
//	response: u32 length | u8 status (0 ok, 1 error) | body
//	  PRODUCE ok: u64 last offset    FETCH ok: u64 next offset | records...

const (
	apiProduce = 1
	apiFetch   = 2
	maxFrame   = 16 << 20
)

func writeFrame(w io.Writer, payload []byte) error {
	buf := binary.BigEndian.AppendUint32(make([]byte, 0, 4+len(payload)), uint32(len(payload)))
	_, err := w.Write(append(buf, payload...))
	return err
}

func readFrame(r io.Reader) ([]byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n > maxFrame {
		return nil, fmt.Errorf("frame of %d bytes is too large", n)
	}
	buf := make([]byte, n)
	_, err := io.ReadFull(r, buf)
	return buf, err
}

// ServeTCP accepts connections until the listener is closed.
func ServeTCP(ln net.Listener, c *service.Cluster) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go func() {
			defer conn.Close()
			r := bufio.NewReader(conn)
			for {
				req, err := readFrame(r)
				if err != nil {
					return
				}
				body, err := handleFrame(c, req)
				resp := append([]byte{0}, body...)
				if err != nil {
					resp = append([]byte{1}, err.Error()...)
				}
				if writeFrame(conn, resp) != nil {
					return
				}
			}
		}()
	}
}

func handleFrame(c *service.Cluster, req []byte) ([]byte, error) {
	bad := errors.New("malformed request")
	if len(req) < 3 {
		return nil, bad
	}
	api, n := req[0], int(binary.BigEndian.Uint16(req[1:]))
	if len(req) < 3+n+4 {
		return nil, bad
	}
	topic := string(req[3 : 3+n])
	partition := int(binary.BigEndian.Uint32(req[3+n:]))
	body := req[3+n+4:]
	switch {
	case api == apiProduce && len(body) > 1:
		var recs []domain.Record
		for rest := body[1:]; len(rest) > 0; {
			r, size, err := codec.Decode(rest) // CRC verified end to end
			if err != nil {
				return nil, err
			}
			recs, rest = append(recs, r), rest[size:]
		}
		leader, err := c.Leader(topic, partition)
		if err != nil {
			return nil, err
		}
		off, err := c.Produce(leader, topic, partition, recs, domain.Acks(int8(body[0])))
		return binary.BigEndian.AppendUint64(nil, off), err
	case api == apiFetch && len(body) == 12:
		recs, next, err := c.Fetch(topic, partition, binary.BigEndian.Uint64(body), int(min(binary.BigEndian.Uint32(body[8:]), 10000)), "")
		out := binary.BigEndian.AppendUint64(nil, next)
		for _, r := range recs {
			out = codec.Append(out, r)
		}
		return out, err
	}
	return nil, bad
}

// Client speaks the protocol above.
type Client struct {
	conn net.Conn
	r    *bufio.Reader
}

func Dial(addr string) (*Client, error) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		return nil, err
	}
	return &Client{conn, bufio.NewReader(conn)}, nil
}

func (cl *Client) Close() error { return cl.conn.Close() }

func (cl *Client) call(api byte, topic string, partition int, body []byte) ([]byte, error) {
	req := []byte{api}
	req = binary.BigEndian.AppendUint16(req, uint16(len(topic)))
	req = append(req, topic...)
	req = binary.BigEndian.AppendUint32(req, uint32(partition))
	if err := writeFrame(cl.conn, append(req, body...)); err != nil {
		return nil, err
	}
	resp, err := readFrame(cl.r)
	if err != nil {
		return nil, err
	}
	if len(resp) == 0 || resp[0] != 0 {
		return nil, fmt.Errorf("broker: %s", resp[min(1, len(resp)):])
	}
	return resp[1:], nil
}

// Produce sends one batch in one round trip.
func (cl *Client) Produce(topic string, partition int, msgs []domain.Msg, acks domain.Acks) (uint64, error) {
	body := []byte{byte(acks)}
	for _, m := range msgs {
		body = codec.Append(body, domain.Record{Key: m.Key, Tag: m.Tag, Value: m.Value})
	}
	resp, err := cl.call(apiProduce, topic, partition, body)
	if err != nil || len(resp) != 8 {
		return 0, err
	}
	return binary.BigEndian.Uint64(resp), nil
}

// Fetch pulls up to max records: the consumer controls the pace.
func (cl *Client) Fetch(topic string, partition int, offset uint64, max int) ([]domain.Record, uint64, error) {
	body := binary.BigEndian.AppendUint64(nil, offset)
	resp, err := cl.call(apiFetch, topic, partition, binary.BigEndian.AppendUint32(body, uint32(max)))
	if err != nil || len(resp) < 8 {
		return nil, offset, err
	}
	next := binary.BigEndian.Uint64(resp)
	var out []domain.Record
	for rest := resp[8:]; len(rest) > 0; {
		r, size, err := codec.Decode(rest)
		if err != nil {
			return nil, offset, err
		}
		out, rest = append(out, r), rest[size:]
	}
	return out, next, nil
}
