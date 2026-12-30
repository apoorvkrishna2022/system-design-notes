package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const header = "X-Webhook-Signature"

type Event struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Amount int    `json:"amount"`
}

// Receiver is the merchant's endpoint.
type Receiver struct {
	Secret string
	Naive  bool // trust whatever arrives (the pain)
	Now    func() time.Time

	mu       sync.Mutex
	seen     map[string]bool // processed event IDs; a database table in production
	Credited int
	outage   int // next N requests fail with 503
}

func (rc *Receiver) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		http.Error(w, "body too large", http.StatusRequestEntityTooLarge)
		return
	}
	rc.mu.Lock()
	defer rc.mu.Unlock()
	if rc.outage > 0 {
		rc.outage--
		http.Error(w, "restarting", http.StatusServiceUnavailable)
		return
	}
	if !rc.Naive {
		if err := Verify(r.Header.Get(header), body, rc.Secret, rc.Now(), 5*time.Minute); err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
	}
	var e Event
	if err := json.Unmarshal(body, &e); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if !rc.Naive && rc.seen[e.ID] {
		fmt.Fprint(w, "duplicate ignored") // 200 so the sender stops retrying
		return
	}
	if rc.seen == nil {
		rc.seen = map[string]bool{}
	}
	rc.seen[e.ID] = true
	rc.Credited += e.Amount
	fmt.Fprint(w, "processed")
}

func post(url, sig string, body []byte) (int, string, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set(header, sig)
	client := &http.Client{Timeout: 2 * time.Second} // never wait forever on a customer's server
	res, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer res.Body.Close()
	text, err := io.ReadAll(io.LimitReader(res.Body, 1024))
	return res.StatusCode, string(bytes.TrimSpace(text)), err
}

// Sender retries with exponential backoff. jitter in [0,1) spreads retries so a
// recovering endpoint is not hit by every sender at the same instant.
type Sender struct {
	Secret   string
	Base     time.Duration
	Attempts int
	Jitter   func() float64
	Sleep    func(time.Duration)
	Log      func(string)
}

func (s *Sender) Deliver(url string, e Event) error {
	body, err := json.Marshal(e)
	if err != nil {
		return err
	}
	delay := s.Base
	for attempt := 1; ; attempt++ {
		status, text, err := post(url, Sign(body, time.Now(), s.Secret), body)
		s.Log(fmt.Sprintf("attempt %d: status=%d %q", attempt, status, text))
		if err == nil && status/100 == 2 {
			return nil
		}
		if attempt == s.Attempts {
			return fmt.Errorf("giving up on %s after %d attempts", e.ID, attempt)
		}
		wait := delay/2 + time.Duration(s.Jitter()*float64(delay/2))
		s.Sleep(wait)
		delay *= 2
	}
}
