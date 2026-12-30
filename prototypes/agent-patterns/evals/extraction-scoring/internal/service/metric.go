// Package service scores extraction field by field.
package service

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"

	"prototypes/agent-patterns/evals/extraction-scoring/internal/domain"
)

// Outcome is the MUC / SemEval style verdict for one slot.
type Outcome string

// The five verdicts.
const (
	Correct   Outcome = "COR"
	Incorrect Outcome = "INC"
	Partial   Outcome = "PAR"
	Missing   Outcome = "MIS"
	Spurious  Outcome = "SPU"
)

// Tally counts verdicts.
type Tally map[Outcome]int

// PRF applies precision = (COR + 0.5 PAR)/ACT and recall = (...)/POS.
// Pass partialCredit=0 for strict scoring.
func (t Tally) PRF(partialCredit float64) (p, r, f float64) {
	num := float64(t[Correct]) + partialCredit*float64(t[Partial])
	act := t[Correct] + t[Incorrect] + t[Partial] + t[Spurious]
	pos := t[Correct] + t[Incorrect] + t[Partial] + t[Missing]
	if act > 0 {
		p = num / float64(act)
	}
	if pos > 0 {
		r = num / float64(pos)
	}
	if p+r > 0 {
		f = 2 * p * r / (p + r)
	}
	return p, r, f
}

// Parse reads untrusted model output. Anything that is not a JSON object yields
// no fields, so every gold field becomes Missing.
func Parse(raw string) (map[string]string, bool) {
	var obj map[string]any
	if len(raw) > 1<<16 || json.Unmarshal([]byte(raw), &obj) != nil || obj == nil {
		return nil, false
	}
	out := map[string]string{}
	for k, v := range obj {
		switch x := v.(type) {
		case string:
			if strings.TrimSpace(x) != "" {
				out[k] = x
			}
		case float64:
			out[k] = strconv.FormatFloat(x, 'f', -1, 64)
		case nil: // null means "not found", not a value
		default:
			b, _ := json.Marshal(x)
			out[k] = string(b)
		}
	}
	return out, true
}

// Compare judges one predicted value against the gold value.
func Compare(k domain.Kind, gold, got string) Outcome {
	switch k {
	case domain.Money:
		a, ok1 := money(gold)
		b, ok2 := money(got)
		if ok1 && ok2 && a == b {
			return Correct
		}
	case domain.Date:
		a, ok1 := day(gold)
		b, ok2 := day(got)
		if ok1 && ok2 && a.Equal(b) {
			return Correct
		}
	case domain.ID:
		if strings.TrimSpace(gold) == strings.TrimSpace(got) {
			return Correct
		}
	case domain.Text:
		a, b := norm(gold), norm(got)
		if a == b {
			return Correct
		}
		if a != "" && b != "" && (strings.Contains(" "+a+" ", " "+b+" ") || strings.Contains(" "+b+" ", " "+a+" ")) {
			return Partial
		}
	}
	return Incorrect
}

func norm(s string) string {
	return strings.Join(strings.Fields(strings.ToLower(strings.NewReplacer(".", "", ",", "").Replace(s))), " ")
}

// money returns the amount in cents, avoiding float equality surprises.
func money(s string) (int64, bool) {
	s = strings.NewReplacer("$", "", ",", "", "USD", "", " ", "").Replace(s)
	whole, frac, _ := strings.Cut(s, ".")
	if len(frac) > 2 || whole == "" {
		return 0, false
	}
	n, err := strconv.ParseInt(whole+(frac + "00")[:2], 10, 64)
	return n, err == nil
}

func day(s string) (time.Time, bool) {
	for _, layout := range []string{"2006-01-02", "2 January 2006", "January 2, 2006", "02 Jan 2006"} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// ScoreDocs returns the overall tally and one per field. Keys outside the
// schema are hallucinated fields and count as Spurious.
func ScoreDocs(schema map[string]domain.Kind, docs []domain.Doc) (all Tally, byField map[string]Tally) {
	all, byField = Tally{}, map[string]Tally{}
	add := func(field string, o Outcome) {
		if byField[field] == nil {
			byField[field] = Tally{}
		}
		byField[field][o]++
		all[o]++
	}
	for _, d := range docs {
		got, _ := Parse(d.Reply)
		for _, f := range Keys(d.Gold, got) {
			g, inGold := d.Gold[f]
			p, inGot := got[f]
			kind, known := schema[f]
			switch {
			case inGold && inGot:
				add(f, Compare(kind, g, p))
			case inGold:
				add(f, Missing)
			case known:
				add(f, Spurious)
			default:
				add("(unknown)", Spurious)
			}
		}
	}
	return all, byField
}

// Keys is the sorted union of both key sets.
func Keys(a, b map[string]string) []string {
	set := map[string]bool{}
	for k := range a {
		set[k] = true
	}
	for k := range b {
		set[k] = true
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
