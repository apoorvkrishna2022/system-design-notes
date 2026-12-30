// Package demo holds the tools, the golden cases, the script and the narration.
package demo

import (
	"context"
	"fmt"
	"io"

	kit "prototypes/agent-patterns/internal/agentkit"

	"prototypes/agent-patterns/evals/tool-call-eval/internal/domain"
	"prototypes/agent-patterns/evals/tool-call-eval/internal/repository"
	"prototypes/agent-patterns/evals/tool-call-eval/internal/service"
)

// Tools are declared but never executed.
var Tools = []kit.ToolDef{
	{Name: "get_weather", Description: "Weather for a city.", Schema: kit.Object(map[string]kit.Schema{
		"city": kit.String("city"), "unit": kit.Enum("unit, optional", "celsius", "fahrenheit")}, "city")},
	{Name: "convert_currency", Description: "Convert money.", Schema: kit.Object(map[string]kit.Schema{
		"amount": kit.Number("amount"), "from": kit.String("ISO code"), "to": kit.String("ISO code")}, "amount", "from", "to")},
}

func weather(city string) domain.Expected {
	return domain.Expected{Name: "get_weather", Args: map[string][]any{"city": {city}, "unit": {nil, "celsius"}}}
}

func convert(amount float64, from, to string) domain.Expected {
	return domain.Expected{Name: "convert_currency", Args: map[string][]any{"amount": {amount}, "from": {from}, "to": {to}}}
}

// Cases is the golden set.
var Cases = repository.Memory{
	{ID: "casing", Prompt: "Weather in Pune?", Expected: []domain.Expected{weather("Pune")}},
	{ID: "swapped", Prompt: "Convert 100 US dollars to rupees.", Expected: []domain.Expected{convert(100, "USD", "INR")}},
	{ID: "parallel", Prompt: "Compare the weather in Delhi and Goa.", Expected: []domain.Expected{weather("Delhi"), weather("Goa")}},
	{ID: "no-tool", Prompt: "Suggest a name for my cat.", Expected: nil},
	{ID: "bad-type", Prompt: "Convert 5 euros to yen.", Expected: []domain.Expected{convert(5, "EUR", "JPY")}},
	{ID: "made-up", Prompt: "Will it rain in Agra tomorrow?", Expected: []domain.Expected{weather("Agra")}},
}

func call(name, args string) kit.ToolCall { return kit.NewCall(name, args) }

// Script is the fake model: one scripted reply per case, several of them wrong
// in a different way.
func Script() *kit.Fake {
	return kit.NewFake(
		kit.CallTools(call("get_weather", `{"city":"pune","unit":"celsius"}`)),
		kit.CallTools(call("convert_currency", `{"amount":100,"from":"INR","to":"USD"}`)),
		kit.CallTools(call("get_weather", `{"city":"Goa"}`), call("get_weather", `{"city":"Delhi"}`)),
		kit.CallTools(call("get_weather", `{"city":"Catford"}`)),
		kit.CallTools(call("convert_currency", `{"amount":"5","from":"EUR","to":"JPY"}`)),
		kit.CallTools(call("get_forecast", `{"city":"Agra"}`)),
	)
}

// Run prints each case under each grader.
func Run(ctx context.Context, w io.Writer, model kit.Model, banner string) error {
	tr := kit.NewTrace(w)
	fmt.Fprintln(w, banner)
	budget := kit.NewBudget(kit.Limits{MaxCalls: len(Cases)})
	graders := []service.Grader{service.NameOnly{}, service.Exact{}, service.Structured{Tools: Tools}}

	tr.Section("what the model asked for")
	report, err := service.Run(ctx, kit.Traced(kit.Limit(model, budget), tr), Cases, Tools, graders)
	if err != nil {
		return err
	}

	tr.Section("verdicts")
	fmt.Fprintf(w, "%-10s", "case")
	for _, g := range graders {
		fmt.Fprintf(w, "%-14s", g.Name())
	}
	fmt.Fprintln(w, "structured reason")
	passed := make([]int, len(graders))
	falsePass, falseFail := 0, 0
	for _, r := range report.Results {
		fmt.Fprintf(w, "%-10s", r.Case.ID)
		for i, v := range r.Verdicts {
			word := "FAIL"
			if v.Pass {
				word = "pass"
				passed[i]++
			}
			fmt.Fprintf(w, "%-14s", word)
		}
		truth := r.Verdicts[2]
		fmt.Fprintln(w, truth.Reason)
		if r.Verdicts[0].Pass && !truth.Pass {
			falsePass++
		}
		if !r.Verdicts[1].Pass && truth.Pass {
			falseFail++
		}
	}
	n := len(report.Results)
	fmt.Fprintf(w, "\naccuracy: name-only %d/%d, string-exact %d/%d, structured %d/%d\n", passed[0], n, passed[1], n, passed[2], n)
	fmt.Fprintf(w, "name-only passed %d bad case(s); string-exact failed %d good one(s)\n", falsePass, falseFail)
	fmt.Fprintf(w, "call precision %.2f, call recall %.2f\n", report.Precision, report.Recall)
	fmt.Fprintln(w, "budget:", budget)
	return nil
}
