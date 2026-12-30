// Package service holds confusion matrix, precision, recall and F1.
package service

import (
	"strings"
)

// Invalid is the column for replies that are not one of the allowed labels.
// Dropping them instead would silently flatter the model.
const Invalid = "(invalid)"

// Matrix: Count[i][j] = examples whose true label is i and prediction is j.
type Matrix struct {
	Labels []string
	Count  [][]int // len(Labels) rows, len(Labels)+1 columns (last = invalid)
}

// ParseLabel treats model output as untrusted text: trim, lower-case, then
// require an exact member of the label set.
func ParseLabel(reply string, labels []string) string {
	s := strings.ToLower(strings.Trim(strings.TrimSpace(reply), ".\"'"))
	for _, l := range labels {
		if s == l {
			return l
		}
	}
	return Invalid
}

// Confusion tallies gold labels against raw replies. Unknown gold labels are
// a dataset bug and are skipped and counted.
func Confusion(labels, gold, replies []string) (m Matrix, skipped int) {
	idx := map[string]int{Invalid: len(labels)}
	for i, l := range labels {
		idx[l] = i
	}
	m = Matrix{Labels: labels, Count: make([][]int, len(labels))}
	for i := range m.Count {
		m.Count[i] = make([]int, len(labels)+1)
	}
	for i, g := range gold {
		row, ok := idx[g]
		if !ok || row == len(labels) || i >= len(replies) {
			skipped++
			continue
		}
		m.Count[row][idx[ParseLabel(replies[i], labels)]]++
	}
	return m, skipped
}

// Score holds one class (or average).
type Score struct {
	Precision, Recall, F1 float64
	Support               int
}

// Report is the full set of averages.
type Report struct {
	PerClass               []Score
	Macro, Micro, Weighted Score
	Accuracy               float64
}

// Evaluate derives everything from the matrix. 0/0 is reported as 0.
func (m Matrix) Evaluate() Report {
	var r Report
	var tpAll, fpAll, fnAll, total int
	for i := range m.Labels {
		tp, fp, fn, support := m.Count[i][i], 0, 0, 0
		for j, c := range m.Count[i] {
			support += c
			if j != i {
				fn += c
			}
		}
		for k := range m.Labels {
			if k != i {
				fp += m.Count[k][i]
			}
		}
		s := score(tp, fp, fn)
		s.Support = support
		r.PerClass = append(r.PerClass, s)
		tpAll, fpAll, fnAll, total = tpAll+tp, fpAll+fp, fnAll+fn, total+support
	}
	// macro: every class counts equally, so a tiny class cannot hide
	for _, s := range r.PerClass {
		n := float64(len(r.PerClass))
		r.Macro.Precision += s.Precision / n
		r.Macro.Recall += s.Recall / n
		r.Macro.F1 += s.F1 / n
		if total > 0 {
			w := float64(s.Support) / float64(total)
			r.Weighted.Precision += w * s.Precision
			r.Weighted.Recall += w * s.Recall
			r.Weighted.F1 += w * s.F1
		}
	}
	// micro: pool the counts first, so big classes dominate
	r.Micro = score(tpAll, fpAll, fnAll)
	r.Macro.Support, r.Micro.Support, r.Weighted.Support = total, total, total
	if total > 0 {
		r.Accuracy = float64(tpAll) / float64(total)
	}
	return r
}

func score(tp, fp, fn int) Score {
	var s Score
	if tp+fp > 0 {
		s.Precision = float64(tp) / float64(tp+fp)
	}
	if tp+fn > 0 {
		s.Recall = float64(tp) / float64(tp+fn)
	}
	if s.Precision+s.Recall > 0 {
		s.F1 = 2 * s.Precision * s.Recall / (s.Precision + s.Recall)
	}
	return s
}
