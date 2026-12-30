// Package demo narrates the scenarios. It only reads through the repository interface.
package demo

import (
	"fmt"
	"io"
	"sort"

	"prototypes/agent-patterns/evals/extraction-scoring/internal/domain"
	"prototypes/agent-patterns/evals/extraction-scoring/internal/repository"
	"prototypes/agent-patterns/evals/extraction-scoring/internal/service"
)

// Run prints the demo, reading data from repo.
func Run(w io.Writer, repo repository.Invoices) {
	schema, docs := repo.Schema(), repo.Docs()
	fmt.Fprintln(w, "Invoice extraction. Gold records are hand-written; model replies are scripted.")
	exact, valid := 0, 0
	for _, d := range docs {
		got, ok := service.Parse(d.Reply)
		if ok {
			valid++
		}
		if ok && fmt.Sprint(got) == fmt.Sprint(d.Gold) {
			exact++
		}
		fmt.Fprintf(w, "\n%s (json ok: %v)\n", d.ID, ok)
		for _, f := range service.Keys(d.Gold, got) {
			one, _ := service.ScoreDocs(schema, []domain.Doc{{Gold: pick(d.Gold, f), Reply: replyOnly(got, f)}})
			for o := range one {
				fmt.Fprintf(w, "  %-11s gold=%-18q got=%-18q %s\n", f, d.Gold[f], got[f], o)
			}
		}
	}
	all, by := service.ScoreDocs(schema, docs)
	p, r, f := all.PRF(0.5)
	_, _, strict := all.PRF(0)
	fmt.Fprintf(w, "\ncounts COR=%d INC=%d PAR=%d MIS=%d SPU=%d\n", all[service.Correct], all[service.Incorrect], all[service.Partial], all[service.Missing], all[service.Spurious])
	fmt.Fprintf(w, "partial-credit P=%.3f R=%.3f F1=%.3f   strict F1=%.3f\n", p, r, f, strict)

	fmt.Fprintln(w, "\nper field (where to fix the extractor):")
	var names []string
	for n := range by {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		_, _, f1 := by[n].PRF(0.5)
		fmt.Fprintf(w, "  %-11s F1=%.3f\n", n, f1)
	}
	_, _, total := by["total"].PRF(0.5)
	fmt.Fprintf(w, "\nFOOLED (too harsh): whole-record string equality passes %d/%d, although d1 is fully right after normalising.\n", exact, len(docs))
	fmt.Fprintf(w, "FOOLED (too kind): \"is it valid JSON?\" passes %d/%d, but the money field, the one that pays people, has F1 %.3f.\n", valid, len(docs), total)
}

func pick(m map[string]string, k string) map[string]string {
	if v, ok := m[k]; ok {
		return map[string]string{k: v}
	}
	return nil
}

func replyOnly(got map[string]string, k string) string {
	v, ok := got[k]
	if !ok {
		return "{}"
	}
	return fmt.Sprintf("{%q:%q}", k, v)
}
