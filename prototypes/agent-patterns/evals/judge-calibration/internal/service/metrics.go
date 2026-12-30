// Package service runs a judge over labelled data and scores the judge.
package service

import (
	"errors"
	"math"

	"prototypes/agent-patterns/evals/judge-calibration/internal/domain"
)

// ratio returns NaN for 0/0: "never measured" must not look like a score.
func ratio(a, b int) float64 {
	if b == 0 {
		return math.NaN()
	}
	return float64(a) / float64(b)
}

// Metrics are all derived from the four counts.
type Metrics struct {
	Accuracy  float64
	Precision float64 // of replies the judge flagged, how many were really bad
	Recall    float64 // TPR: of the really bad replies, how many it flagged
	TNR       float64 // of the good replies, how many it let through
	F1        float64
	Kappa     float64
}

// Score computes the metrics.
func Score(c domain.Confusion) Metrics {
	n := c.TP + c.FP + c.FN + c.TN
	return Metrics{
		Accuracy:  ratio(c.TP+c.TN, n),
		Precision: ratio(c.TP, c.TP+c.FP),
		Recall:    ratio(c.TP, c.TP+c.FN),
		TNR:       ratio(c.TN, c.TN+c.FP),
		F1:        ratio(2*c.TP, 2*c.TP+c.FP+c.FN),
		Kappa:     Kappa(c),
	}
}

// Kappa is Cohen's kappa: agreement beyond what two raters with these label
// frequencies would reach by guessing independently.
//
//	kappa = (observed - chance) / (1 - chance)
//
// A judge that always says "good" agrees with the human often when most replies
// are good, but exactly as often as chance would, so kappa is 0.
func Kappa(c domain.Confusion) float64 {
	n := float64(c.TP + c.FP + c.FN + c.TN)
	if n == 0 {
		return math.NaN()
	}
	observed := float64(c.TP+c.TN) / n
	chance := float64(c.TP+c.FP)/n*(float64(c.TP+c.FN)/n) + float64(c.TN+c.FN)/n*(float64(c.TN+c.FP)/n)
	if chance == 1 {
		return math.NaN() // both raters used a single label: undefined
	}
	return (observed - chance) / (1 - chance)
}

// Wilson is a 95% confidence interval for k successes in n trials. Unlike
// p +/- 1.96*sqrt(p(1-p)/n) it stays inside [0,1] and does not collapse to a
// point when p is 0 or 1, which is common with few labelled failures.
func Wilson(k, n int) (lo, hi float64) {
	if n == 0 {
		return 0, 1
	}
	const z = 1.96
	p, m := float64(k)/float64(n), float64(n)
	den := 1 + z*z/m
	mid := (p + z*z/(2*m)) / den
	half := z * math.Sqrt(p*(1-p)/m+z*z/(4*m*m)) / den
	return max(0, mid-half), min(1, mid+half)
}

// Correct estimates the true defect rate from the judge's flag rate on
// unlabelled traffic (Rogan-Gladen). The flag rate mixes true catches and
// false alarms:
//
//	flagged = true*TPR + (1-true)*FPR   =>   true = (flagged-FPR)/(TPR-FPR)
func Correct(flagged, tpr, tnr float64) (float64, error) {
	fpr := 1 - tnr
	if !(tpr-fpr > 0.05) { // also rejects NaN
		return 0, errors.New("judge is barely better than chance: its flag rate cannot be corrected")
	}
	return min(1, max(0, (flagged-fpr)/(tpr-fpr))), nil
}
