// Package demo narrates the review queue.
package demo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/human-review-queue/internal/domain"
	"prototypes/agent-patterns/evals/human-review-queue/internal/repository"
	"prototypes/agent-patterns/evals/human-review-queue/internal/service"
)

type judged struct {
	reply
	v service.Verdict
}

// Run prints the whole story.
func Run(ctx context.Context, w io.Writer, opts *kit.Options) error {
	n := 2000
	if opts.Live {
		n = 20 // keep a paid run small
	}
	model, err := opts.Select(scriptedJudge())
	if err != nil {
		return err
	}
	fmt.Fprintln(w, opts.Banner())
	if !opts.Live {
		fmt.Fprintln(w, "Judge verdicts and reviewer answers are SCRIPTED; traffic is SYNTHETIC. Counts are computed.")
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: service.Samples*n + 10, MaxTokens: 2_000_000})
	limited := kit.Limit(model, budget)

	trace.Section("1. judge each reply %d times (first evasive one traced)", service.Samples)
	var all []judged
	truthTotal, shown := 0, false
	for _, r := range traffic(n) {
		m := limited
		if !shown && strings.HasSuffix(r.output, evasive) {
			m, shown = kit.Traced(limited, trace), true
		}
		v, err := service.Judge(ctx, m, r.output)
		if err != nil {
			return err
		}
		all = append(all, judged{r, v})
		if r.defect {
			truthTotal++
		}
	}

	dir, err := os.MkdirTemp("", "review-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	reviewers := []service.Reviewer{
		{Name: "asha", Judge: truth},
		{Name: "ben", Judge: func(o string) (bool, string) { // ben lets evasive replies pass
			if strings.HasSuffix(o, evasive) {
				return false, "polite enough"
			}
			return truth(o)
		}},
	}
	lead := service.Reviewer{Name: "lead", Judge: truth}
	start := time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC)

	// session routes the traffic with one policy and reviews what was queued.
	session := func(name string, keep func(domain.Task) bool, auditRate float64) error {
		q := repository.NewMemoryQueue(10 * time.Minute)
		golden := repository.NewFileGolden(filepath.Join(dir, name+".jsonl"))
		router := service.NewRouter(auditRate, 11, "Rs 9000")
		queued := map[domain.Reason]int{}
		for i, j := range all {
			t, ok := router.Route(j.id, j.output, j.v)
			if !ok || !keep(t) {
				continue
			}
			if i%3 == 0 || t.Reason == domain.Uncertain && i%2 == 1 {
				t.Needed = 2 // a slice gets two opinions, to measure the reviewers
			}
			queued[t.Reason]++
			q.Add(t)
		}
		fmt.Fprintf(w, "queued: high-risk %d, judge-unsure %d, random-audit %d, judge-flagged %d\n",
			queued[domain.HighRisk], queued[domain.Uncertain], queued[domain.Audit], queued[domain.Flagged])
		sum, err := service.New(q, golden).Drain(reviewers, lead, start)
		if err != nil {
			return err
		}
		records, err := golden.All() // read back from disk
		if err != nil {
			return err
		}
		found := 0
		for _, r := range records {
			if r.Defect {
				found++
			}
		}
		fmt.Fprintf(w, "human labels %d -> %d golden records on disk; %d double-reviewed, %d disagreements adjudicated\n",
			sum.Labels, len(records), sum.DoubleReviewed, sum.Disagreements)
		fmt.Fprintf(w, "defects seen %d; weighted estimate for all traffic %.0f; actually present %d\n",
			found, service.EstimateDefects(records), truthTotal)
		return nil
	}

	trace.Section("2. naive policy: people only check what the judge flagged")
	if err := session("naive", func(t domain.Task) bool { return t.Reason == domain.Flagged || t.Reason == domain.Uncertain }, 0); err != nil {
		return err
	}
	fmt.Fprintln(w, "Nothing the judge is sure about is ever seen, so its confident mistakes stay invisible.")

	trace.Section("3. add high-risk rules and a 10%% random audit of clean replies")
	if err := session("audit", func(domain.Task) bool { return true }, 0.10); err != nil {
		return err
	}
	fmt.Fprintln(w, "The audit estimate is noisy (each audited defect counts for 10), but no longer blind.")

	trace.Section("4. a reviewer takes a task and walks away")
	q := repository.NewMemoryQueue(10 * time.Minute)
	q.Add(domain.Task{ID: "r0003", Output: traffic(4)[3].output, Priority: 1, Prob: 1})
	gone, err := q.Lease("carol", start)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "09:00 carol leases %s until %s\n", gone.Task.ID, gone.Deadline.Format("15:04"))
	if _, err := q.Lease("asha", start.Add(5*time.Minute)); errors.Is(err, domain.ErrEmpty) {
		fmt.Fprintln(w, "09:05 asha asks:", err)
	}
	again, err := q.Lease("asha", start.Add(11*time.Minute))
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "09:11 lease expired; asha gets %s\n", again.Task.ID)
	_, _, err = q.Submit(gone.Token, domain.Label{Reviewer: "carol"}, start.Add(12*time.Minute))
	if !errors.Is(err, domain.ErrStaleLease) {
		return fmt.Errorf("carol's late answer should be refused, got %v", err)
	}
	fmt.Fprintln(w, "09:12 carol returns and submits:", err)

	fmt.Fprintln(w, "\ncost:", budget)
	return nil
}
