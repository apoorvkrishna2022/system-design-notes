// Command functional-options configures an API client with retries and backoff.
package main

import (
	"errors"
	"fmt"
	"time"
)

// Transport stands in for the network call.
type Transport func(path string, timeout time.Duration) (status int, err error)

// Client keeps its fields private: options are the only way to change them.
type Client struct {
	timeout   time.Duration
	retries   int
	baseDelay time.Duration
	transport Transport
	sleep     func(time.Duration)
	logf      func(string, ...any)
}

// Option is a function that edits a Client under construction and may refuse.
type Option func(*Client) error

func WithTimeout(d time.Duration) Option {
	return func(c *Client) error {
		if d <= 0 {
			return fmt.Errorf("timeout must be positive, got %v", d)
		}
		c.timeout = d
		return nil
	}
}

// WithRetries(0) means "no retries", which a zero-valued struct field cannot
// distinguish from "not set".
func WithRetries(n int, base time.Duration) Option {
	return func(c *Client) error {
		if n < 0 || base < 0 {
			return errors.New("retries and delay must not be negative")
		}
		c.retries, c.baseDelay = n, base
		return nil
	}
}

func WithLogger(f func(string, ...any)) Option {
	return func(c *Client) error { c.logf = f; return nil }
}

func WithSleep(f func(time.Duration)) Option {
	return func(c *Client) error { c.sleep = f; return nil }
}

// NewClient: required things are parameters, optional things are options.
// Defaults are set first, then options override them in order.
func NewClient(t Transport, opts ...Option) (*Client, error) {
	if t == nil {
		return nil, errors.New("transport is required")
	}
	c := &Client{
		timeout: 2 * time.Second, retries: 3, baseDelay: 100 * time.Millisecond,
		transport: t, sleep: time.Sleep, logf: func(string, ...any) {},
	}
	for _, o := range opts {
		if err := o(c); err != nil {
			return nil, fmt.Errorf("new client: %w", err)
		}
	}
	return c, nil
}

// Get retries 5xx and network errors with exponential backoff.
func (c *Client) Get(path string) (int, error) {
	delay := c.baseDelay
	for attempt := 0; ; attempt++ {
		status, err := c.transport(path, c.timeout)
		if err == nil && status < 500 {
			return status, nil
		}
		if attempt == c.retries {
			return status, fmt.Errorf("GET %s failed after %d attempts (status %d, err %v)", path, attempt+1, status, err)
		}
		c.logf("    attempt %d got %d, backing off %v", attempt+1, status, delay)
		c.sleep(delay)
		delay *= 2
	}
}

// Config is the "without" alternative: a struct whose zero values are ambiguous.
type Config struct {
	Timeout time.Duration
	Retries int
}

func newFromConfig(cfg Config) Config {
	if cfg.Timeout == 0 {
		cfg.Timeout = 2 * time.Second
	}
	if cfg.Retries == 0 {
		cfg.Retries = 3 // also overrides a caller who asked for zero
	}
	return cfg
}

// flaky answers 503 the first n times.
func flaky(n int) Transport {
	return func(string, time.Duration) (int, error) {
		if n > 0 {
			n--
			return 503, nil
		}
		return 200, nil
	}
}

func main() {
	fmt.Println("WITHOUT options (config struct):")
	got := newFromConfig(Config{Retries: 0})
	fmt.Printf("  caller asked Retries=0 for a non-idempotent payment call, got Retries=%d\n", got.Retries)

	fmt.Println("WITH functional options:")
	log := func(f string, a ...any) { fmt.Printf(f+"\n", a...) }
	c, _ := NewClient(flaky(2), WithLogger(log), WithRetries(3, 20*time.Millisecond))
	start := time.Now()
	s, err := c.Get("/balance")
	fmt.Printf("  /balance -> %d err=%v in %v\n", s, err, time.Since(start).Round(10*time.Millisecond))

	c, _ = NewClient(flaky(2), WithRetries(0, 0))
	_, err = c.Get("/charge")
	fmt.Println("  zero retries honoured:", err)

	_, err = NewClient(flaky(0), WithTimeout(-time.Second))
	fmt.Println("  bad option rejected at construction:", err)
}
