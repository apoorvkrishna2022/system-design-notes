// Package websocket is a small RFC 6455 implementation, written by hand because
// the protocol is part of the lesson. This file is the FRAME format.
//
//	byte 0:  FIN(1) RSV(3) OPCODE(4)
//	byte 1:  MASK(1) LENGTH(7)      126 = next 2 bytes hold the length,
//	                                127 = next 8 bytes hold it
//	[4 byte masking key, only client -> server]
//	payload (XORed with the key when masked)
package websocket

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"
)

// Opcodes.
const (
	opContinuation = 0x0
	opText         = 0x1
	opBinary       = 0x2
	opClose        = 0x8
	opPing         = 0x9
	opPong         = 0xA
)

// Close status codes.
const (
	CloseNormal        = 1000
	CloseGoingAway     = 1001
	CloseProtocolError = 1002
	CloseBadData       = 1007
	CloseTooBig        = 1009
)

type protocolError struct {
	code int
	msg  string
}

func (e *protocolError) Error() string { return "websocket: " + e.msg }

type frame struct {
	fin     bool
	opcode  byte
	masked  bool
	payload []byte
}

// readFrame reads one frame, refusing anything larger than limit BEFORE
// allocating memory for it.
func readFrame(r io.Reader, limit int) (frame, error) {
	var f frame
	var h [8]byte
	if _, err := io.ReadFull(r, h[:2]); err != nil {
		return f, err
	}
	f.fin, f.opcode, f.masked = h[0]&0x80 != 0, h[0]&0x0f, h[1]&0x80 != 0
	if h[0]&0x70 != 0 {
		return f, &protocolError{CloseProtocolError, "reserved bits set"}
	}
	length := uint64(h[1] & 0x7f)
	switch length {
	case 126:
		if _, err := io.ReadFull(r, h[:2]); err != nil {
			return f, err
		}
		length = uint64(binary.BigEndian.Uint16(h[:2]))
	case 127:
		if _, err := io.ReadFull(r, h[:8]); err != nil {
			return f, err
		}
		length = binary.BigEndian.Uint64(h[:8])
	}
	if f.opcode >= opClose && (!f.fin || length > 125) {
		return f, &protocolError{CloseProtocolError, "control frames must be short and unfragmented"}
	}
	if length > uint64(limit) {
		return f, &protocolError{CloseTooBig, "message too big"}
	}
	var key [4]byte
	if f.masked {
		if _, err := io.ReadFull(r, key[:]); err != nil {
			return f, err
		}
	}
	f.payload = make([]byte, length)
	if _, err := io.ReadFull(r, f.payload); err != nil {
		return f, err
	}
	if f.masked {
		applyMask(f.payload, key)
	}
	return f, nil
}

// applyMask XORs data with the repeating key; doing it twice restores it.
// Masking is not secrecy: it stops a malicious web page from choosing the exact
// bytes on the wire and confusing proxies.
func applyMask(data []byte, key [4]byte) {
	for i := range data {
		data[i] ^= key[i%4]
	}
}

func encodeFrame(fin bool, opcode byte, payload []byte, mask bool) ([]byte, error) {
	b := []byte{opcode, 0}
	if fin {
		b[0] |= 0x80
	}
	switch n := len(payload); {
	case n < 126:
		b[1] = byte(n)
	case n <= 0xffff:
		b[1] = 126
		b = binary.BigEndian.AppendUint16(b, uint16(n))
	default:
		b[1] = 127
		b = binary.BigEndian.AppendUint64(b, uint64(n))
	}
	if !mask {
		return append(b, payload...), nil
	}
	b[1] |= 0x80
	var key [4]byte
	if _, err := rand.Read(key[:]); err != nil {
		return nil, errors.New("websocket: no randomness for mask")
	}
	b = append(b, key[:]...)
	start := len(b)
	b = append(b, payload...)
	applyMask(b[start:], key)
	return b, nil
}
