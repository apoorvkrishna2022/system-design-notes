package transport

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"prototypes/25-game-leaderboard/internal/domain"
	"prototypes/25-game-leaderboard/internal/repository"
	"prototypes/25-game-leaderboard/internal/service"
)

func TestAPI(t *testing.T) {
	wins, err := repository.OpenWins(filepath.Join(t.TempDir(), "w"))
	if err != nil {
		t.Fatal(err)
	}
	defer wins.Close()
	key := []byte("k")
	svc := service.New(wins, repository.GeneratedUsers{}, func() repository.Leaderboard { return repository.NewSortedSet() }, key)
	h := NewHandler(svc, func() string { return "m" })
	do := func(method, url, body, sig string) (int, string) {
		req := httptest.NewRequest(method, url, strings.NewReader(body))
		req.Header.Set("X-Signature", sig)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	win := domain.Win{MatchID: "1", User: "a", Points: 3, Month: "m"}
	body, _ := json.Marshal(win)
	if c, _ := do("POST", "/v1/scores", string(body), "nope"); c != 401 {
		t.Fatal(c)
	}
	for range 2 {
		if c, b := do("POST", "/v1/scores", string(body), service.Sign(key, win)); c != 200 || !strings.Contains(b, `"score":3`) {
			t.Fatal(c, b)
		}
	}
	for _, url := range []string{"/v1/scores", "/v1/scores/a", "/v1/scores/a/around", "/v1/percentiles"} {
		if c, b := do("GET", url, "", ""); c != 200 {
			t.Fatal(url, c, b)
		}
	}
	if c, _ := do("GET", "/v1/scores/nobody", "", ""); c != 404 {
		t.Fatal(c)
	}
}
