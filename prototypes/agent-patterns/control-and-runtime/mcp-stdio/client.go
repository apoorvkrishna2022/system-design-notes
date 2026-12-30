package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	kit "prototypes/agent-patterns/internal/agentkit"
)

var errClosed = errors.New("server closed the connection")

// client sends one request at a time and reads until the matching response.
type client struct {
	w      io.Writer
	lines  chan []byte // filled by one reader goroutine
	nextID int
	legacy bool
	junk   atomic.Int32 // stdout lines that were not protocol messages
}

func newClient(r io.Reader, w io.Writer) *client {
	c := &client{w: w, lines: make(chan []byte, 16)}
	go func() {
		defer close(c.lines)
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 4096), maxLine)
		for sc.Scan() {
			c.lines <- slices.Clone(sc.Bytes())
		}
	}()
	return c
}

func (c *client) send(m message) error {
	m.JSONRPC = "2.0"
	b, err := json.Marshal(m) // compact: no embedded newlines
	if err != nil {
		return err
	}
	_, err = c.w.Write(append(b, '\n'))
	return err
}

// call sends method and decodes the result into out. ctx is the time limit: a
// hung server must not hang the agent.
func (c *client) call(ctx context.Context, method string, params map[string]any, out any) error {
	if params == nil {
		params = map[string]any{}
	}
	if !c.legacy && method != "initialize" {
		params["_meta"] = map[string]any{
			keyVersion:      modernVersion,
			keyClientInfo:   map[string]string{"name": "demo-host", "version": "1"},
			keyCapabilities: map[string]any{},
		}
	}
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	c.nextID++
	id := strconv.Itoa(c.nextID)
	if err := c.send(message{ID: json.RawMessage(id), Method: method, Params: raw}); err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case line, ok := <-c.lines:
			if !ok {
				return errClosed
			}
			var m message
			if json.Unmarshal(line, &m) != nil || m.JSONRPC != "2.0" {
				c.junk.Add(1)
				continue
			}
			if string(m.ID) != id {
				continue // a late answer to a request we gave up on
			}
			if m.Error != nil {
				return m.Error
			}
			return json.Unmarshal(m.Result, out)
		}
	}
}

// connect probes with server/discover and falls back to the old handshake.
func (c *client) connect(ctx context.Context) (version string, err error) {
	var d struct {
		SupportedVersions []string `json:"supportedVersions"`
	}
	err = c.call(ctx, "server/discover", nil, &d)
	var re *rpcError
	switch {
	case err == nil:
		if !slices.Contains(d.SupportedVersions, modernVersion) {
			return "", fmt.Errorf("no common version: %v", d.SupportedVersions)
		}
		return modernVersion, nil
	case !errors.As(err, &re) || re.Code == codeUnsupportedVers:
		return "", err
	}
	c.legacy = true
	var init struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	if err := c.call(ctx, "initialize", map[string]any{"protocolVersion": legacyVersion,
		"capabilities": map[string]any{}, "clientInfo": map[string]string{"name": "demo-host", "version": "1"}}, &init); err != nil {
		return "", err
	}
	if init.ProtocolVersion != legacyVersion {
		return "", fmt.Errorf("unsupported version %q", init.ProtocolVersion)
	}
	return legacyVersion, c.send(message{Method: "notifications/initialized"})
}

// registry turns the server's tools into local ones, keeping only those the
// HOST allows. A server's list and descriptions are untrusted input.
func (c *client) registry(ctx context.Context, allow ...string) (*kit.Registry, []string, error) {
	var list listResult
	if err := c.call(ctx, "tools/list", nil, &list); err != nil {
		return nil, nil, err
	}
	reg := kit.NewRegistry()
	var offered []string
	for _, t := range list.Tools {
		offered = append(offered, t.Name)
		var schema kit.Schema
		if !slices.Contains(allow, t.Name) || json.Unmarshal(t.InputSchema, &schema) != nil {
			continue
		}
		name := t.Name
		err := reg.Register(kit.Tool{
			ToolDef: kit.ToolDef{Name: name, Description: t.Description, Schema: schema},
			Run: func(ctx context.Context, args json.RawMessage) (string, error) {
				var res callResult
				if err := c.call(ctx, "tools/call", map[string]any{"name": name, "arguments": args}, &res); err != nil {
					return "", err
				}
				var text []string
				for _, part := range res.Content {
					text = append(text, part.Text)
				}
				if res.IsError {
					return "", errors.New(strings.Join(text, "\n"))
				}
				return strings.Join(text, "\n"), nil
			},
		})
		if err != nil {
			return nil, nil, err
		}
	}
	return reg, offered, nil
}
