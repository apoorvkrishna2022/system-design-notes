package main

import "encoding/json"

// MCP messages are JSON-RPC 2.0, one per line. Since revision 2026-07-28 there
// is no handshake: every request carries its protocol version in _meta. Older
// servers use an initialize handshake; both are handled here.
const (
	modernVersion = "2026-07-28"
	legacyVersion = "2025-11-25"

	keyVersion      = "io.modelcontextprotocol/protocolVersion"
	keyClientInfo   = "io.modelcontextprotocol/clientInfo"
	keyCapabilities = "io.modelcontextprotocol/clientCapabilities"

	maxLine = 64 << 10 // a peer must not be able to exhaust memory

	codeParse           = -32700
	codeInvalidRequest  = -32600
	codeMethodNotFound  = -32601
	codeInvalidParams   = -32602
	codeUnsupportedVers = -32022
)

// message is a request (method + id), a notification (method only) or a
// response (id + result or error).
type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (e *rpcError) Error() string { return e.Message }

type callResult struct {
	ResultType string    `json:"resultType,omitempty"`
	Content    []content `json:"content"`
	IsError    bool      `json:"isError"`
}

type content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type listResult struct {
	ResultType string     `json:"resultType,omitempty"`
	Tools      []wireTool `json:"tools"`
	TTLMs      int        `json:"ttlMs"`
	CacheScope string     `json:"cacheScope"`
}

type wireTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"inputSchema"`
}
