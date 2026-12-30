// Package service runs the memory pipeline (write, retrieve, read) and scores
// each stage separately, so a wrong answer can be traced to its cause.
package service

import (
	"context"
	"fmt"
	"strings"

	"prototypes/agent-patterns/evals/memory-recall-update/internal/domain"
	"prototypes/agent-patterns/evals/memory-recall-update/internal/repository"
	kit "prototypes/agent-patterns/internal/agentkit"
)

const maxOpsPerSession = 8

const writerSystem = "Extract durable facts about the user. One per line: set|subject|attribute|value " +
	"or forget|subject|attribute. Lower-case subject and attribute. Attributes: city, dog, job, phone, sister. No other text."

// ParseOps reads the writer's reply. Lines that do not fit the format are
// dropped, and the number of operations is capped: model output is untrusted.
func ParseOps(text string) []domain.Op {
	var ops []domain.Op
	for _, line := range strings.Split(text, "\n") {
		p := strings.Split(strings.TrimSpace(line), "|")
		if len(ops) == maxOpsPerSession {
			break
		}
		switch {
		case len(p) == 4 && p[0] == "set" && p[3] != "":
			ops = append(ops, domain.Op{Key: domain.Key{Subject: p[1], Attribute: p[2]}, Value: p[3]})
		case len(p) == 3 && p[0] == "forget":
			ops = append(ops, domain.Op{Key: domain.Key{Subject: p[1], Attribute: p[2]}, Forget: true})
		}
	}
	return ops
}

// Extract asks the writer model what each session should change.
func Extract(ctx context.Context, m kit.Model, sessions []domain.Session) ([][]domain.Op, error) {
	out := make([][]domain.Op, len(sessions))
	for i, s := range sessions {
		text, err := kit.Ask(ctx, m, "writer", writerSystem, s.Text)
		if err != nil {
			return nil, fmt.Errorf("session %d: %w", s.ID, err)
		}
		out[i] = ParseOps(text)
	}
	return out, nil
}

// WriteScore compares extracted operations with the gold ones.
func WriteScore(sessions []domain.Session, got [][]domain.Op) (precision, recall float64) {
	hit, nGot, nGold := 0, 0, 0
	for i, s := range sessions {
		left := map[domain.Op]bool{}
		for _, op := range s.Gold {
			left[op] = true
		}
		nGold += len(s.Gold)
		nGot += len(got[i])
		for _, op := range got[i] {
			if left[op] {
				delete(left, op)
				hit++
			}
		}
	}
	return ratio(hit, nGot), ratio(hit, nGold)
}

func ratio(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

// Result is one question's outcome against one store.
type Result struct {
	Question  domain.Question
	Retrieved []string
	Answer    string
	RetrOK    bool // the right values reached the prompt
	Correct   bool
	Stale     bool // answered with an outdated or deleted value
}

const readerSystem = "Answer using only the memory lines. Reply with the value or values, comma separated. " +
	"Reply 'unknown' if memory does not contain the answer."

// Ask retrieves memories for q and asks the reader model.
func Ask(ctx context.Context, m kit.Model, store repository.Memory, q domain.Question) (Result, error) {
	r := Result{Question: q}
	var lines []string
	for _, k := range q.Keys {
		get := store.Current
		if q.Previous {
			get = store.Previous
		}
		if v, ok := get(k); ok {
			r.Retrieved = append(r.Retrieved, v)
			lines = append(lines, "memory: "+k.String()+" = "+v)
		}
	}
	want := domain.Unknown
	if len(r.Retrieved) > 0 {
		want = strings.Join(r.Retrieved, ", ")
	}
	r.RetrOK = strings.EqualFold(want, q.Want)
	prompt := strings.Join(append(lines, "question: "+q.Text), "\n")
	answer, err := kit.Ask(ctx, m, "reader", readerSystem, prompt)
	if err != nil {
		return r, err
	}
	r.Answer = strings.TrimSpace(answer)
	r.Correct = strings.EqualFold(r.Answer, q.Want)
	for _, old := range q.Outdated {
		if strings.Contains(strings.ToLower(r.Answer), strings.ToLower(old)) {
			r.Stale = true
		}
	}
	return r, nil
}

// Run loads the operations into a store and asks every question.
func Run(ctx context.Context, m kit.Model, store repository.Memory, ops [][]domain.Op, qs []domain.Question) ([]Result, error) {
	for _, session := range ops {
		for _, op := range session {
			store.Apply(op)
		}
	}
	out := make([]Result, 0, len(qs))
	for _, q := range qs {
		r, err := Ask(ctx, m, store, q)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// Accuracy is the share of correct answers in one category ("" means all).
func Accuracy(rs []Result, category string) (correct, total int) {
	for _, r := range rs {
		if category == "" || r.Question.Category == category {
			total++
			if r.Correct {
				correct++
			}
		}
	}
	return correct, total
}
