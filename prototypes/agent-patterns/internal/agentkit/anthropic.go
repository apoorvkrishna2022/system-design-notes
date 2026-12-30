package agentkit

// A client for POST /v1/messages over plain net/http, so that the wire format
// is visible. Docs: https://platform.claude.com/docs/en/api/messages/create

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultModel is the most capable widely released model at the time of
	// writing. Cheaper choices: claude-opus-5-6, claude-sonnet-5-6,
	// claude-haiku-5-5. Override with -model or AGENT_MODEL.
	DefaultModel   = "claude-fable-5-2"
	defaultBaseURL = "https://api.anthropic.com"
	apiVersion     = "2026-10-21"
	betaFallback   = "server-side-fallback-2026-07-01"
	betaBinding    = "thinking-binding-controls-2026-08-01"
	maxBody        = 32 << 20
)

// newer lists the models that accept adaptive thinking with block_binding and
// server-side refusal fallbacks. Other models get a plain request.
var newer = []string{
	"claude-fable-5-2", "claude-fable-5-1", "claude-opus-5-6", "claude-opus-5-5",
	"claude-sonnet-5-6", "claude-sonnet-5-5", "claude-haiku-5-5",
}

// Config configures a live client. Only APIKey is required.
type Config struct {
	APIKey     string
	Model      string        // DefaultModel if empty
	BaseURL    string        // for tests
	MaxTokens  int           // per reply, default 16000
	Effort     string        // default effort, empty for the model's own
	Timeout    time.Duration // per attempt, default 10 minutes
	MaxRetries int           // default 2; negative disables
}

// Client is the live Model.
type Client struct {
	cfg Config
	// The key lives in a closure so that printing a Client cannot reveal it.
	key   func() string
	http  *http.Client
	sleep func(context.Context, time.Duration) error
}

// NewClient returns a live client.
func NewClient(cfg Config) *Client {
	key := cfg.APIKey
	cfg.APIKey = ""
	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 16000 // larger replies should be streamed, which this client does not do
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = 10 * time.Minute
	}
	switch {
	case cfg.MaxRetries == 0:
		cfg.MaxRetries = 2
	case cfg.MaxRetries < 0:
		cfg.MaxRetries = 0
	}
	return &Client{
		cfg: cfg,
		key: func() string { return key },
		http: &http.Client{
			Timeout: cfg.Timeout,
			// Go copies custom headers such as x-api-key to redirect targets,
			// so never follow one.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		sleep: sleepCtx,
	}
}

// Model returns the model this client asks for.
func (c *Client) Model() string { return c.cfg.Model }

// APIError is a non-2xx answer from the API.
type APIError struct {
	Status    int
	Type      string
	Message   string
	RequestID string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("api error %d %s: %s (request %s)", e.Status, e.Type, e.Message, e.RequestID)
}

// ---- wire format ----

type wireRequest struct {
	Model        string        `json:"model"`
	MaxTokens    int           `json:"max_tokens"`
	System       string        `json:"system,omitempty"`
	Messages     []wireMessage `json:"messages"`
	Tools        []wireTool    `json:"tools,omitempty"`
	Thinking     any           `json:"thinking,omitempty"`
	OutputConfig any           `json:"output_config,omitempty"`
	Fallbacks    string        `json:"fallbacks,omitempty"`
}

type wireMessage struct {
	Role    Role            `json:"role"`
	Content json.RawMessage `json:"content"`
}

type wireTool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	InputSchema Schema `json:"input_schema"`
}

// wireBlock is one element of a content array. Which fields are set depends on
// Type: "text", "tool_use" (from the model) or "tool_result" (from us).
type wireBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   string          `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
}

type wireResponse struct {
	Model       string          `json:"model"`
	Content     json.RawMessage `json:"content"`
	StopReason  StopReason      `json:"stop_reason"`
	StopDetails *struct {
		Category string `json:"category"`
	} `json:"stop_details"`
	Usage struct {
		InputTokens         int `json:"input_tokens"`
		OutputTokens        int `json:"output_tokens"`
		CacheReadTokens     int `json:"cache_read_input_tokens"`
		CacheCreationTokens int `json:"cache_creation_input_tokens"`
	} `json:"usage"`
}

func encodeMessage(m Message) (wireMessage, error) {
	if m.Role == RoleAssistant && len(m.Raw) > 0 {
		return wireMessage{Role: m.Role, Content: m.Raw}, nil
	}
	var blocks []wireBlock
	// Tool results must come first in their user turn.
	for _, r := range m.ToolResults {
		blocks = append(blocks, wireBlock{Type: "tool_result", ToolUseID: r.CallID, Content: r.Content, IsError: r.IsError})
	}
	if m.Text != "" {
		blocks = append(blocks, wireBlock{Type: "text", Text: m.Text})
	}
	for _, call := range m.ToolCalls {
		input := call.Args
		if !json.Valid(input) || !bytes.HasPrefix(bytes.TrimSpace(input), []byte("{")) {
			input = json.RawMessage("{}") // the matching result already reports the error
		}
		blocks = append(blocks, wireBlock{Type: "tool_use", ID: call.ID, Name: call.Name, Input: input})
	}
	if len(blocks) == 0 {
		return wireMessage{}, fmt.Errorf("empty %s message", m.Role)
	}
	content, err := json.Marshal(blocks)
	return wireMessage{Role: m.Role, Content: content}, err
}

// encode returns the request body and the beta headers it needs.
func (c *Client) encode(req Request) ([]byte, string, error) {
	w := wireRequest{Model: c.cfg.Model, MaxTokens: req.MaxTokens, System: req.System}
	if w.MaxTokens == 0 {
		w.MaxTokens = c.cfg.MaxTokens
	}
	for _, m := range req.Messages {
		wm, err := encodeMessage(m)
		if err != nil {
			return nil, "", err
		}
		w.Messages = append(w.Messages, wm)
	}
	for _, t := range req.Tools {
		w.Tools = append(w.Tools, wireTool{Name: t.Name, Description: t.Description, InputSchema: t.Schema})
	}
	effort := req.Effort
	if effort == "" {
		effort = c.cfg.Effort
	}
	if effort != "" {
		w.OutputConfig = map[string]string{"effort": effort}
	}
	beta := ""
	if slices.Contains(newer, c.cfg.Model) {
		// Thinking blocks are tied to the exact history that produced them.
		// Several patterns trim or rewrite history, so ask the API to drop
		// blocks that no longer match instead of rejecting the request.
		w.Thinking = map[string]any{
			"type":          "adaptive",
			"block_binding": map[string]string{"prefix_mismatch_behavior": "drop_block"},
		}
		// Retry a safety refusal on another model, server side.
		w.Fallbacks = "default"
		beta = betaFallback + "," + betaBinding
	}
	body, err := json.Marshal(w)
	return body, beta, err
}

func decode(body []byte) (*Response, error) {
	var w wireResponse
	if err := json.Unmarshal(body, &w); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	resp := &Response{
		Message:    Message{Role: RoleAssistant},
		StopReason: w.StopReason,
		Model:      w.Model,
		Usage: Usage{
			InputTokens:         w.Usage.InputTokens,
			OutputTokens:        w.Usage.OutputTokens,
			CacheReadTokens:     w.Usage.CacheReadTokens,
			CacheCreationTokens: w.Usage.CacheCreationTokens,
		},
	}
	if w.StopReason == StopRefusal {
		// Discard any partial output of a refused reply.
		if w.StopDetails != nil {
			resp.RefusalCategory = w.StopDetails.Category
		}
		return resp, nil
	}
	var blocks []wireBlock
	if err := json.Unmarshal(w.Content, &blocks); err != nil {
		return nil, fmt.Errorf("decode content: %w", err)
	}
	var text strings.Builder
	for _, b := range blocks {
		switch b.Type {
		case "text":
			text.WriteString(b.Text)
		case "tool_use":
			resp.Message.ToolCalls = append(resp.Message.ToolCalls, ToolCall{ID: b.ID, Name: b.Name, Args: b.Input})
		}
		// Other block types (thinking, fallback) stay in Raw only.
	}
	resp.Message.Text = text.String()
	resp.Message.Raw = w.Content
	return resp, nil
}

// ---- transport ----

// Complete implements Model, retrying transient failures.
func (c *Client) Complete(ctx context.Context, req Request) (*Response, error) {
	body, beta, err := c.encode(req)
	if err != nil {
		return nil, err
	}
	for attempt := 0; ; attempt++ {
		resp, retry, wait, err := c.once(ctx, body, beta)
		if err == nil {
			return resp, nil
		}
		if !retry || attempt >= c.cfg.MaxRetries || ctx.Err() != nil {
			return nil, err
		}
		if wait <= 0 {
			wait = backoff(attempt)
		}
		if serr := c.sleep(ctx, wait); serr != nil {
			return nil, errors.Join(serr, err)
		}
	}
}

// once makes one attempt. retry says whether trying again could help, and wait
// is the server's requested delay, if any.
func (c *Client) once(ctx context.Context, body []byte, beta string) (resp *Response, retry bool, wait time.Duration, err error) {
	hr, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.BaseURL+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, false, 0, err
	}
	hr.Header.Set("content-type", "application/json")
	hr.Header.Set("x-api-key", c.key())
	hr.Header.Set("anthropic-version", apiVersion)
	if beta != "" {
		hr.Header.Set("anthropic-beta", beta)
	}
	res, err := c.http.Do(hr)
	if err != nil {
		return nil, true, 0, err // connection failure or timeout
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return nil, true, 0, err
	}
	if res.StatusCode == http.StatusOK {
		resp, err = decode(data)
		return resp, false, 0, err
	}

	var e struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	apiErr := &APIError{Status: res.StatusCode, RequestID: res.Header.Get("request-id")}
	if json.Unmarshal(data, &e) == nil {
		apiErr.Type, apiErr.Message = e.Error.Type, e.Error.Message
	}
	if apiErr.Message == "" {
		apiErr.Message = http.StatusText(res.StatusCode)
	}

	// Timeouts, conflicts, rate limits and server errors may pass; a bad
	// request never will. The server can overrule with x-should-retry.
	s := res.StatusCode
	retry = s == 408 || s == 409 || s == 429 || s >= 500
	switch res.Header.Get("x-should-retry") {
	case "true":
		retry = true
	case "false":
		retry = false
	}
	if secs, perr := strconv.ParseFloat(res.Header.Get("retry-after"), 64); perr == nil && secs > 0 {
		wait = time.Duration(secs * float64(time.Second))
		if wait > time.Minute {
			retry = false // do not hang a demo; let the caller decide
		}
	}
	return nil, retry, wait, apiErr
}

// backoff doubles from 0.5s up to 8s. The random jitter stops many clients
// that failed together from retrying together.
func backoff(attempt int) time.Duration {
	d := 8 * time.Second
	if attempt < 4 {
		d = 500 * time.Millisecond << attempt
	}
	return d/2 + rand.N(d/2)
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
