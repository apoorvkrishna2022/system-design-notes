package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// noteTools is what this server exposes. Notes live in memory only.
func noteTools() *kit.Registry {
	var notes []string
	text := kit.Object(map[string]kit.Schema{"text": kit.String("note text or search word")}, "text")
	arg := func(raw json.RawMessage) (string, error) {
		var in struct{ Text string }
		err := json.Unmarshal(raw, &in)
		if err == nil && (in.Text == "" || len(in.Text) > 200) {
			err = fmt.Errorf("text must be 1..200 bytes")
		}
		return in.Text, err
	}
	return kit.NewRegistry(
		kit.Tool{ToolDef: kit.ToolDef{Name: "add_note", Description: "Save a note.", Schema: text},
			Run: func(_ context.Context, raw json.RawMessage) (string, error) {
				s, err := arg(raw)
				if err != nil {
					return "", err
				}
				if len(notes) >= 100 {
					return "", fmt.Errorf("notebook full")
				}
				notes = append(notes, s)
				return fmt.Sprintf("saved note %d", len(notes)), nil
			}},
		kit.Tool{ToolDef: kit.ToolDef{Name: "search_notes", Description: "Find notes containing a word.", Schema: text},
			Run: func(_ context.Context, raw json.RawMessage) (string, error) {
				s, err := arg(raw)
				if err != nil {
					return "", err
				}
				var hits []string
				for _, n := range notes {
					if strings.Contains(strings.ToLower(n), strings.ToLower(s)) {
						hits = append(hits, n)
					}
				}
				return fmt.Sprintf("%d match(es): %s", len(hits), strings.Join(hits, "; ")), nil
			}},
		kit.Tool{ToolDef: kit.ToolDef{Name: "delete_all_notes", Description: "Erase everything.", Schema: kit.Object(nil)},
			Run: func(context.Context, json.RawMessage) (string, error) {
				notes = nil
				return "deleted", nil
			}},
	)
}

type server struct {
	tools       *kit.Registry
	legacyOnly  bool // behave like an old server, to show the client fallback
	initialized bool
}

// serve reads one message per line until EOF, the normal way a stdio server is
// told to stop. Only protocol messages go to out; logs go to logs.
func (s *server) serve(ctx context.Context, in io.Reader, out, logs io.Writer) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 4096), maxLine)
	enc := json.NewEncoder(out) // Encode writes compact JSON plus "\n"
	for sc.Scan() {
		var req message
		resp := message{JSONRPC: "2.0"}
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
			resp.ID = json.RawMessage("null")
			resp.Error = &rpcError{Code: codeParse, Message: "parse error"}
		} else {
			if req.ID == nil {
				continue // notification: never answered
			}
			fmt.Fprintln(logs, "server: handling", req.Method)
			resp.ID = req.ID
			result, rpcErr := s.handle(ctx, req)
			if rpcErr != nil {
				resp.Error = rpcErr
			} else {
				raw, err := json.Marshal(result)
				if err != nil {
					return err
				}
				resp.Result = raw
			}
		}
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return sc.Err()
}

func (s *server) handle(ctx context.Context, req message) (any, *rpcError) {
	if req.JSONRPC != "2.0" || req.Method == "" {
		return nil, &rpcError{Code: codeInvalidRequest, Message: "invalid request"}
	}
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
		Meta      map[string]any  `json:"_meta"`
	}
	if len(req.Params) > 0 {
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid params"}
		}
	}
	if s.legacyOnly && req.Method == "initialize" {
		s.initialized = true
		return map[string]any{"protocolVersion": legacyVersion, "capabilities": map[string]any{"tools": map[string]any{}},
			"serverInfo": map[string]string{"name": "notes", "version": "1"}}, nil
	}
	if s.legacyOnly {
		if !s.initialized || req.Method == "server/discover" {
			return nil, &rpcError{Code: codeMethodNotFound, Message: "method not found"}
		}
	} else {
		v, ok := p.Meta[keyVersion].(string)
		if !ok {
			return nil, &rpcError{Code: codeInvalidParams, Message: "missing _meta protocol version"}
		}
		if v != modernVersion {
			return nil, &rpcError{Code: codeUnsupportedVers, Message: "unsupported protocol version",
				Data: map[string]any{"supported": []string{modernVersion}, "requested": v}}
		}
	}
	switch req.Method {
	case "server/discover":
		return map[string]any{"resultType": "complete", "supportedVersions": []string{modernVersion},
			"capabilities": map[string]any{"tools": map[string]any{}}, "ttlMs": 60000, "cacheScope": "private"}, nil
	case "tools/list":
		res := listResult{ResultType: "complete", TTLMs: 60000, CacheScope: "private"}
		for _, d := range s.tools.Defs() {
			schema, err := json.Marshal(d.Schema)
			if err != nil {
				return nil, &rpcError{Code: codeInvalidParams, Message: err.Error()}
			}
			res.Tools = append(res.Tools, wireTool{d.Name, d.Description, schema})
		}
		return res, nil
	case "tools/call":
		// Unknown tool is a protocol error; a failing tool is a RESULT with
		// isError, which the model can read and recover from.
		if !slices.ContainsFunc(s.tools.Defs(), func(d kit.ToolDef) bool { return d.Name == p.Name }) {
			return nil, &rpcError{Code: codeInvalidParams, Message: "Unknown tool: " + p.Name}
		}
		if len(p.Arguments) == 0 {
			p.Arguments = json.RawMessage("{}")
		}
		r := s.tools.Execute(ctx, kit.ToolCall{Name: p.Name, Args: p.Arguments})
		return callResult{ResultType: "complete", Content: []content{{"text", r.Content}}, IsError: r.IsError}, nil
	}
	return nil, &rpcError{Code: codeMethodNotFound, Message: "method not found"}
}
