// Package service measures whether stated confidence matches observed accuracy.
package service

import (
	"context"
	"math"
	"slices"
	"strconv"
	"strings"

	"prototypes/agent-patterns/evals/confidence-calibration/internal/domain"
	kit "prototypes/agent-patterns/internal/agentkit"
)

// System asks for a verbalised confidence.
const System = "Reply as: ANSWER | CONFIDENCE, where CONFIDENCE is a number from 0 to 1."

const bins = 10

// Parse reads untrusted "answer | confidence" text.
func Parse(s string) (answer string, conf float64, ok bool) {
	a, c, found := strings.Cut(s, "|")
	conf, err := strconv.ParseFloat(strings.TrimSpace(c), 64)
	if !found || err != nil || !(conf >= 0 && conf <= 1) { // also rejects NaN
		return "", 0, false
	}
	return strings.TrimSpace(a), conf, true
}

// Collect asks every question. Unparseable replies are counted, not guessed.
func Collect(ctx context.Context, m kit.Model, qs []domain.Question) (preds []domain.Prediction, bad int, err error) {
	for _, q := range qs {
		out, err := kit.Ask(ctx, m, "subject", System, q.Prompt)
		if err != nil {
			return nil, bad, err
		}
		a, c, ok := Parse(out)
		if !ok {
			bad++
			continue
		}
		preds = append(preds, domain.Prediction{Confidence: c, Correct: a == q.Want})
	}
	return preds, bad, nil
}

// Bin is one confidence range of the reliability table.
type Bin struct {
	N, Correct int
	SumConf    float64
}

func index(c float64) int { return min(int(c*bins), bins-1) }

// Reliability groups predictions by stated confidence.
func Reliability(p []domain.Prediction) []Bin {
	out := make([]Bin, bins)
	for _, x := range p {
		b := &out[index(x.Confidence)]
		b.N++
		b.SumConf += x.Confidence
		if x.Correct {
			b.Correct++
		}
	}
	return out
}

// ECE is the size-weighted gap between confidence and accuracy over the bins.
func ECE(p []domain.Prediction) float64 {
	var sum float64
	for _, b := range Reliability(p) {
		if b.N > 0 {
			sum += math.Abs(b.SumConf - float64(b.Correct))
		}
	}
	return sum / float64(max(len(p), 1))
}

// Brier is the mean squared error of the confidence. Lower is better.
func Brier(p []domain.Prediction) float64 {
	var sum float64
	for _, x := range p {
		y := 0.0
		if x.Correct {
			y = 1
		}
		sum += (x.Confidence - y) * (x.Confidence - y)
	}
	return sum / float64(max(len(p), 1))
}

// Accuracy is the share correct.
func Accuracy(p []domain.Prediction) float64 {
	n := 0
	for _, x := range p {
		if x.Correct {
			n++
		}
	}
	return float64(n) / float64(max(len(p), 1))
}

// Recalibrate replaces each confidence with the accuracy its bin had on the
// fitting split (histogram binning). Unseen bins fall back to overall accuracy.
func Recalibrate(fit, apply []domain.Prediction) []domain.Prediction {
	table, base := Reliability(fit), Accuracy(fit)
	out := slices.Clone(apply)
	for i, x := range out {
		out[i].Confidence = base
		if b := table[index(x.Confidence)]; b.N > 0 {
			out[i].Confidence = float64(b.Correct) / float64(b.N)
		}
	}
	return out
}

// AtThreshold reports coverage (share answered) and risk (error rate among them).
func AtThreshold(p []domain.Prediction, t float64) (coverage, risk float64) {
	var kept []domain.Prediction
	for _, x := range p {
		if x.Confidence >= t {
			kept = append(kept, x)
		}
	}
	if len(kept) == 0 {
		return 0, 0
	}
	return float64(len(kept)) / float64(len(p)), 1 - Accuracy(kept)
}

// Choose picks the lowest threshold whose risk on the fitting split is at most
// target. ok is false if no threshold meets it.
func Choose(fit []domain.Prediction, target float64) (t float64, ok bool) {
	var cands []float64
	for _, x := range fit {
		cands = append(cands, x.Confidence)
	}
	slices.Sort(cands)
	for _, c := range cands {
		if _, risk := AtThreshold(fit, c); risk <= target {
			return c, true
		}
	}
	return 0, false
}
