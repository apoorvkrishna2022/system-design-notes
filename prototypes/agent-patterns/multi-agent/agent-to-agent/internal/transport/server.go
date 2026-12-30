// Package transport is the JSON-RPC 2.0 over HTTP binding. No business logic.
package transport

import (
	"encoding/json"
	"errors"
	"net/http"

	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/domain"
	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/service"
)

const (
	cardPath = "/.well-known/agent-card.json"
	version  = "1.0"
	maxBody  = 64 << 10
)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// RPCError is a JSON-RPC error object.
type RPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *RPCError) Error() string { return e.Message }

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *RPCError       `json:"error,omitempty"`
}

type sendParams struct {
	Message domain.Message `json:"message"`
}

type sendResult struct {
	Task domain.Task `json:"task"`
}

type idParams struct {
	ID string `json:"id"`
}

var codes = map[error]int{
	domain.ErrInvalid: -32602, domain.ErrTaskNotFound: -32001,
	domain.ErrNotCancelable: -32002, domain.ErrUnsupported: -32004,
}

// Handler serves the card and the RPC endpoint. There is no authentication:
// bind it to loopback only.
func Handler(remote service.Remote, card domain.Card) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+cardPath, func(w http.ResponseWriter, _ *http.Request) { write(w, card) })
	mux.HandleFunc("POST /rpc", func(w http.ResponseWriter, r *http.Request) {
		var req request
		res := response{JSONRPC: "2.0"}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&req); err != nil {
			res.Error = &RPCError{-32700, "parse error"}
			write(w, res)
			return
		}
		res.ID = req.ID
		if req.JSONRPC != "2.0" {
			res.Error = &RPCError{-32600, "invalid request"}
		} else if r.Header.Get("A2A-Version") != version {
			res.Error = &RPCError{-32009, "only A2A-Version " + version + " is supported"}
		} else {
			res.Result, res.Error = dispatch(r, remote, req)
		}
		write(w, res)
	})
	return mux
}

func dispatch(r *http.Request, remote service.Remote, req request) (any, *RPCError) {
	var result any
	var err error
	switch req.Method {
	case "SendMessage":
		var p sendParams
		if json.Unmarshal(req.Params, &p) != nil {
			return nil, &RPCError{-32602, "invalid params"}
		}
		var t domain.Task
		t, err = remote.Send(r.Context(), p.Message)
		result = sendResult{t}
	case "GetTask", "CancelTask":
		var p idParams
		if json.Unmarshal(req.Params, &p) != nil || p.ID == "" {
			return nil, &RPCError{-32602, "invalid params"}
		}
		if req.Method == "GetTask" {
			result, err = remote.Get(p.ID)
		} else {
			result, err = remote.Cancel(p.ID)
		}
	default:
		return nil, &RPCError{-32601, "method not found"}
	}
	if err != nil {
		for known, code := range codes {
			if errors.Is(err, known) {
				return nil, &RPCError{code, err.Error()}
			}
		}
		return nil, &RPCError{-32603, "internal error"}
	}
	return result, nil
}

func write(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v) // the client has gone if this fails
}
