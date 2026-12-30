package service

import (
	"math"
	"testing"

	"prototypes/agent-patterns/evals/extraction-scoring/internal/domain"
	"prototypes/agent-patterns/evals/extraction-scoring/internal/repository"
)

// COR=2 INC=1 PAR=1 MIS=2 SPU=1: ACT=5, POS=6.
func TestPRFByHand(t *testing.T) {
	ty := Tally{Correct: 2, Incorrect: 1, Partial: 1, Missing: 2, Spurious: 1}
	p, r, f := ty.PRF(0.5)
	if math.Abs(p-0.5) > 1e-9 || math.Abs(r-2.5/6) > 1e-9 || math.Abs(f-2*0.5*(2.5/6)/(0.5+2.5/6)) > 1e-9 {
		t.Fatal(p, r, f)
	}
	if p, r, _ = ty.PRF(0); math.Abs(p-0.4) > 1e-9 || math.Abs(r-2.0/6) > 1e-9 {
		t.Fatal("strict", p, r)
	}
}

func TestCompare(t *testing.T) {
	for _, c := range []struct {
		k         domain.Kind
		gold, got string
		want      Outcome
	}{
		{domain.Money, "1200.00", "$1,200", Correct},
		{domain.Money, "89.50", "8950", Incorrect},
		{domain.Money, "89.50", "89.5", Correct},
		{domain.Date, "2026-03-05", "5 March 2026", Correct},
		{domain.Date, "2026-03-05", "2026-05-03", Incorrect},
		{domain.Text, "Blue River Foods", "Blue River", Partial},
		{domain.Text, "Blue River Foods", "Riv", Incorrect},
		{domain.ID, "INV-001", "inv-001", Incorrect},
	} {
		if got := Compare(c.k, c.gold, c.got); got != c.want {
			t.Errorf("Compare(%q,%q)=%s want %s", c.gold, c.got, got, c.want)
		}
	}
}

func TestUntrustedReplies(t *testing.T) {
	g := map[string]string{"total": "1.00"}
	for _, reply := range []string{"not json", "[1]", "null", `{"total":null}`, `{"total":""}`} {
		all, _ := ScoreDocs(schema, []domain.Doc{{Gold: g, Reply: reply}})
		if all[Missing] != 1 || len(all) != 1 {
			t.Errorf("%q: %v", reply, all)
		}
	}
	all, by := ScoreDocs(schema, []domain.Doc{{Gold: g, Reply: `{"total":1,"evil":"x"}`}})
	if all[Correct] != 1 || by["(unknown)"][Spurious] != 1 {
		t.Fatal(all, by)
	}
}

func TestFixtureCounts(t *testing.T) {
	all, _ := ScoreDocs(schema, repository.NewMemory().Docs())
	// d1: 4 COR. d2: 2 COR 1 PAR 1 INC. d3: 3 COR 1 INC 1 SPU. d4: 4 MIS.
	want := Tally{Correct: 9, Partial: 1, Incorrect: 2, Spurious: 1, Missing: 4}
	for k, v := range want {
		if all[k] != v {
			t.Errorf("%s=%d want %d", k, all[k], v)
		}
	}
}

var schema = repository.NewMemory().Schema()
