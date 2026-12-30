package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/domain"
)

// Client calls a remote agent found through its card.
type Client struct {
	Card     domain.Card
	endpoint string
	http     *http.Client
	nextID   int // a Client is used by one goroutine
}

// Discover fetches the card from base. The card is untrusted: the endpoint it
// names must be on the host we chose to talk to, and redirects are not followed.
func Discover(ctx context.Context, base string) (*Client, error) {
	c := &Client{http: &http.Client{
		Timeout:       30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+cardPath, nil)
	if err != nil {
		return nil, err
	}
	if err := c.do(req, &c.Card); err != nil {
		return nil, fmt.Errorf("agent card: %w", err)
	}
	want, err := url.Parse(base)
	if err != nil {
		return nil, err
	}
	for _, i := range c.Card.SupportedInterfaces {
		u, err := url.Parse(i.URL)
		if i.ProtocolBinding != "JSONRPC" || i.ProtocolVersion != version || err != nil {
			continue
		}
		if u.Scheme != want.Scheme || u.Host != want.Host {
			return nil, fmt.Errorf("agent card points to another host: %q", u.Host)
		}
		c.endpoint = i.URL
		return c, nil
	}
	return nil, errors.New("agent card offers no JSONRPC 1.0 interface")
}

func (c *Client) do(req *http.Request, out any) error {
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(res.Body, maxBody)).Decode(out)
}

// Call performs one JSON-RPC method.
func (c *Client) Call(ctx context.Context, method string, params, result any) error {
	c.nextID++
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	body, err := json.Marshal(request{JSONRPC: "2.0", ID: json.RawMessage(fmt.Sprint(c.nextID)), Method: method, Params: raw})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("A2A-Version", version)
	var res struct {
		Result json.RawMessage `json:"result"`
		Error  *RPCError       `json:"error"`
	}
	if err := c.do(req, &res); err != nil {
		return err
	}
	if res.Error != nil {
		return res.Error
	}
	return json.Unmarshal(res.Result, result)
}

// Send delivers a message and returns the resulting task.
func (c *Client) Send(ctx context.Context, messageID, taskID, text string) (domain.Task, error) {
	var out sendResult
	err := c.Call(ctx, "SendMessage", sendParams{domain.Message{
		MessageID: messageID, TaskID: taskID, Role: "ROLE_USER", Parts: []domain.Part{{Text: text}}}}, &out)
	return out.Task, err
}

// Get fetches a task.
func (c *Client) Get(ctx context.Context, id string) (domain.Task, error) {
	var t domain.Task
	err := c.Call(ctx, "GetTask", idParams{id}, &t)
	return t, err
}

// Cancel asks the server to stop a task.
func (c *Client) Cancel(ctx context.Context, id string) (domain.Task, error) {
	var t domain.Task
	err := c.Call(ctx, "CancelTask", idParams{id}, &t)
	return t, err
}
