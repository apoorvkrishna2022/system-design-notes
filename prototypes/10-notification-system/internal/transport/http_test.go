package transport_test

import (
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"prototypes/10-notification-system/internal/demo"
	"prototypes/10-notification-system/internal/provider"
	"prototypes/10-notification-system/internal/repository"
	"prototypes/10-notification-system/internal/service"
	"prototypes/10-notification-system/internal/transport"
)

func TestSendingRequiresValidSignature(t *testing.T) {
	s, _ := service.New(demo.Options(demo.SeedUsers(1), repository.MemoryLog{}, provider.Set(0, 0)))
	defer s.Close()
	h := transport.Handler(s, &transport.Auth{Secrets: map[string]string{"k": "s"}, Now: time.Now}, nil)
	body := `{"event_id":"h1","user_id":"u0","template":"sale","data":{"percent":"5"}}`
	call := func(ts int64, sig string) int {
		req := httptest.NewRequest("POST", "/v1/notifications", strings.NewReader(body))
		req.Header.Set("X-App-Key", "k")
		req.Header.Set("X-Timestamp", strconv.FormatInt(ts, 10))
		req.Header.Set("X-Signature", sig)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		return w.Code
	}
	now := time.Now().Unix()
	old := now - 3600
	for _, c := range []struct {
		name string
		got  int
		want int
	}{
		{"wrong secret", call(now, transport.Sign("x", now, []byte(body))), 401},
		{"replayed old request", call(old, transport.Sign("s", old, []byte(body))), 401},
		{"good", call(now, transport.Sign("s", now, []byte(body))), 202},
		{"duplicate", call(now, transport.Sign("s", now, []byte(body))), 409},
	} {
		if c.got != c.want {
			t.Errorf("%s: got %d want %d", c.name, c.got, c.want)
		}
	}
}
