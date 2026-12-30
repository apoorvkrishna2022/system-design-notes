package service

import (
	"testing"

	"prototypes/agent-patterns/evals/code-based-checks/internal/repository"
)

func failed(t *testing.T, reply string) map[string]bool {
	t.Helper()
	o, err := repository.Default().Get("o3") // 5 x PAD = 2125
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]bool{}
	for _, f := range Grade(o, reply) {
		if f.Err != nil {
			m[f.Check] = true
		}
	}
	return m
}

func TestChecks(t *testing.T) {
	if f := failed(t, `{"lines":[{"sku":"PAD","qty":2,"unit_cents":425},{"sku":"PAD","qty":3,"unit_cents":425}],"total_cents":2125}`); len(f) != 0 {
		t.Errorf("split lines must pass: %v", f)
	}
	// Self-consistent but wrong: the model's lines and total agree.
	f := failed(t, `{"lines":[{"sku":"PAD","qty":5,"unit_cents":400}],"total_cents":2000}`)
	if !f["prices"] || !f["arithmetic"] {
		t.Errorf("want price and total failures, got %v", f)
	}
	if f := failed(t, "Sure! Here it is"); !f["schema"] {
		t.Errorf("want schema failure, got %v", f)
	}
}

func TestEmptyReportDoesNotPass(t *testing.T) {
	o, _ := repository.Default().Get("o1")
	if Grade(o, "{}").Pass() {
		t.Fatal("empty object passed")
	}
}
