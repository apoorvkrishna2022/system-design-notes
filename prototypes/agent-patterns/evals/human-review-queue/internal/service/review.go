package service

import (
	"errors"
	"time"

	"prototypes/agent-patterns/evals/human-review-queue/internal/domain"
	"prototypes/agent-patterns/evals/human-review-queue/internal/repository"
)

// Reviewer labels one reply. In production this is a person at a screen.
type Reviewer struct {
	Name  string
	Judge func(output string) (defect bool, note string)
}

// Summary counts what happened in a review session.
type Summary struct {
	Labels, Records, DoubleReviewed, Disagreements int
}

// Review drains the queue with reviewers taking turns. Split opinions go to the
// adjudicator, whose answer wins.
type Review struct {
	queue  repository.Queue
	golden repository.Golden
}

// New builds the service.
func New(q repository.Queue, g repository.Golden) *Review { return &Review{q, g} }

// Drain runs until no reviewer can get a task.
func (s *Review) Drain(reviewers []Reviewer, adjudicator Reviewer, now time.Time) (Summary, error) {
	var sum Summary
	for progressed := true; progressed; { // each turn consumes a needed label, so this ends
		progressed = false
		for _, r := range reviewers {
			lease, err := s.queue.Lease(r.Name, now)
			if errors.Is(err, domain.ErrEmpty) {
				continue
			} else if err != nil {
				return sum, err
			}
			progressed = true
			defect, note := r.Judge(lease.Task.Output)
			done, labels, err := s.queue.Submit(lease.Token, domain.Label{Reviewer: r.Name, Defect: defect, Note: note}, now)
			if err != nil {
				return sum, err
			}
			sum.Labels++
			if !done {
				continue
			}
			t := lease.Task
			rec := domain.Record{ID: t.ID, Output: t.Output, Defect: labels[0].Defect, Reason: t.Reason, Prob: t.Prob}
			if len(labels) > 1 {
				sum.DoubleReviewed++
				for _, l := range labels[1:] {
					if l.Defect != labels[0].Defect {
						sum.Disagreements++
						rec.Defect, _ = adjudicator.Judge(t.Output)
						rec.Adjudicated = true
						break
					}
				}
			}
			if err := s.golden.Append(rec); err != nil {
				return sum, err
			}
			sum.Records++
		}
	}
	return sum, nil
}

// EstimateDefects is the Horvitz-Thompson estimate of how many defects exist in
// all traffic: each reviewed defect stands for 1/Prob replies like it. Looking
// only at what was reviewed, unweighted, would undercount the audited pool.
func EstimateDefects(records []domain.Record) float64 {
	total := 0.0
	for _, r := range records {
		if r.Defect && r.Prob > 0 {
			total += 1 / r.Prob
		}
	}
	return total
}
