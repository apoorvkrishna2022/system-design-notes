package agentkit_test

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	kit "prototypes/agent-patterns/internal/agentkit"
)

// The smallest complete agent. README.md shows the same code.
func Example() {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError) // a main uses flag.CommandLine
	opts := kit.AddFlags(fs)
	fs.Parse(nil)

	weather := kit.Tool{
		ToolDef: kit.ToolDef{
			Name:        "weather",
			Description: "Current weather for a city.",
			Schema:      kit.Object(map[string]kit.Schema{"city": kit.String("city name")}, "city"),
		},
		Run: func(_ context.Context, args json.RawMessage) (string, error) {
			var in struct{ City string }
			if err := json.Unmarshal(args, &in); err != nil {
				return "", err
			}
			return "18C and dry in " + in.City, nil
		},
	}
	reg := kit.NewRegistry(weather)

	fake := kit.NewFake(
		kit.CallTools(kit.NewCall("weather", map[string]any{"town": "Pune"})), // wrong argument
		kit.CallTools(kit.NewCall("weather", map[string]any{"city": "Pune"})), // corrected
		func(req kit.Request) (*kit.Response, error) { // quote the real result
			return kit.Say("Report: " + req.Messages[len(req.Messages)-1].ToolResults[0].Content)(req)
		},
	)
	live, err := opts.Select(fake)
	if err != nil {
		fmt.Println(err)
		return
	}
	trace := kit.NewTrace(os.Stdout) // tests pass io.Discard or a nil *Trace
	budget := kit.NewBudget(kit.Limits{MaxCalls: 6})
	model := kit.Traced(kit.Limit(live, budget), trace)

	ctx := context.Background()
	history := []kit.Message{kit.User("Weather in Pune?")}
	for { // bounded by the budget
		resp, err := model.Complete(ctx, kit.Request{System: "Be brief.", Messages: history, Tools: reg.Defs()})
		if err == nil {
			err = resp.Err() // refusal or truncation: run nothing
		}
		if err != nil {
			fmt.Fprintln(io.Discard, err)
			return
		}
		history = append(history, resp.Message)
		if resp.StopReason != kit.StopToolUse {
			break
		}
		history = append(history, kit.Results(reg.ExecuteAll(ctx, resp.Message.ToolCalls)...))
	}
	// Output:
	// prompt  Weather in Pune?
	// call    weather {"town":"Pune"}
	// error   invalid arguments for weather: args.city is required
	// call    weather {"city":"Pune"}
	// result  18C and dry in Pune
	// model   Report: 18C and dry in Pune
}
