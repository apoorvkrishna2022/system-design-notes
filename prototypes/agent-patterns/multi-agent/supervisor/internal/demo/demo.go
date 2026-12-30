// Package demo wires the scripted scenario.
package demo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/internal/cli"
	"prototypes/agent-patterns/multi-agent/supervisor/internal/repository"
	"prototypes/agent-patterns/multi-agent/supervisor/internal/service"
)

var riders = map[string]int{"monday": 420, "tuesday": 380, "wednesday": 460}

func tools() (lookup, average kit.Tool) {
	lookup = kit.Tool{
		ToolDef: kit.ToolDef{Name: "riders", Description: "Riders on a weekday.",
			Schema: kit.Object(map[string]kit.Schema{"day": kit.String("lower-case weekday")}, "day")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var in struct{ Day string }
			if err := json.Unmarshal(raw, &in); err != nil {
				return "", err
			}
			n, ok := riders[in.Day]
			if !ok {
				return "", fmt.Errorf("no data for %q", in.Day)
			}
			return fmt.Sprintf("%s=%d", in.Day, n), nil
		},
	}
	average = kit.Tool{
		ToolDef: kit.ToolDef{Name: "average", Description: "Mean of some integers.",
			Schema: kit.Object(map[string]kit.Schema{"values": kit.Array("numbers", kit.Integer("n"))}, "values")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var in struct{ Values []int }
			if err := json.Unmarshal(raw, &in); err != nil || len(in.Values) == 0 || len(in.Values) > 100 {
				return "", fmt.Errorf("need 1 to 100 values")
			}
			sum := 0
			for _, v := range in.Values {
				sum += v
			}
			return fmt.Sprintf("%.1f", float64(sum)/float64(len(in.Values))), nil
		},
	}
	return lookup, average
}

func script() *kit.Fake {
	day := func(d string) kit.ToolCall { return kit.NewCall("riders", map[string]any{"day": d}) }
	finish := func(req kit.Request) (*kit.Response, error) {
		ledger := strings.Split(agent.Latest(req), "\n")
		b, _ := json.Marshal(map[string]string{"next": "FINISH", "answer": "Ledger's last line: " + ledger[len(ledger)-1]})
		return kit.Say(string(b))(req)
	}
	return kit.NewFake().On("supervisor",
		kit.Say(`{"next":"intern","task":"get the ridership"}`), // failure case: no such worker
		kit.Say(`{"next":"researcher","task":"Ridership for monday, tuesday, wednesday"}`),
		kit.Say(`{"next":"analyst","task":"Average of 420, 380, 460"}`),
		finish,
	).On("researcher", kit.CallTools(day("monday"), day("tuesday"), day("wednesday")), agent.Quote("Found ")).
		On("analyst", kit.CallTools(kit.NewCall("average", map[string]any{"values": []int{420, 380, 460}})), agent.Quote("Average daily riders: "))
}

// Run executes the scenario.
func Run(ctx context.Context, w io.Writer, pick cli.Pick) error {
	live, err := pick(script())
	if err != nil {
		return err
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 16})
	lookup, average := tools()
	ledger := repository.NewMemory()
	sup := service.Supervisor{
		Model:  kit.Traced(kit.Limit(live, budget), trace),
		Ledger: ledger,
		Workers: map[string]agent.Agent{
			"researcher": {Name: "researcher", System: "Look up ridership with the riders tool.", Tools: kit.NewRegistry(lookup)},
			"analyst":    {Name: "analyst", System: "Compute with the average tool.", Tools: kit.NewRegistry(average)},
		},
	}
	trace.Section("supervisor: route, run one worker, record, route again")
	answer, err := sup.Run(ctx, "Average daily riders Monday to Wednesday.")
	if err != nil {
		return err
	}
	trace.Section("ledger (everything the supervisor knows)")
	for i, e := range ledger.Entries() {
		trace.Log("", "entry", "%d %s failed=%v: %s", i+1, e.Worker, e.Failed, e.Output)
	}
	fmt.Fprintf(w, "\nanswer: %s\nspend: %s\n", answer, budget)
	return nil
}
