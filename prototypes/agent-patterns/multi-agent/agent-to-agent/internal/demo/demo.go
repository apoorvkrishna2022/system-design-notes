// Package demo runs a client agent against a remote agent over real HTTP on a
// loopback port chosen by the operating system.
package demo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/domain"
	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/repository"
	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/service"
	"prototypes/agent-patterns/multi-agent/agent-to-agent/internal/transport"
	"prototypes/agent-patterns/multi-agent/internal/agent"
	"prototypes/agent-patterns/multi-agent/internal/cli"
)

var fees = map[string]int{"pune": 120, "delhi": 180}

func rateTool() kit.Tool {
	return kit.Tool{
		ToolDef: kit.ToolDef{Name: "rate", Description: "Delivery fee for a city, in rupees.",
			Schema: kit.Object(map[string]kit.Schema{"city": kit.String("city")}, "city")},
		Run: func(_ context.Context, raw json.RawMessage) (string, error) {
			var in struct{ City string }
			if err := json.Unmarshal(raw, &in); err != nil {
				return "", err
			}
			fee, ok := fees[strings.ToLower(in.City)]
			if !ok {
				return "", errors.New("no delivery to that city")
			}
			return fmt.Sprintf("%s: %d rupees", in.City, fee), nil
		},
	}
}

func script() *kit.Fake {
	return kit.NewFake().
		On("courier",
			kit.Say("NEED: Which city should the parcel go to?"),
			kit.CallTools(kit.NewCall("rate", map[string]any{"city": "Pune"})),
			agent.Quote("Delivery fee for ")).
		On("assistant", kit.Say("Pune"))
}

// Run starts the server, then acts as the client.
func Run(ctx context.Context, w io.Writer, pick cli.Pick) error {
	live, err := pick(script())
	if err != nil {
		return err
	}
	trace := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 10})
	model := kit.Traced(kit.Limit(live, budget), trace)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	base := "http://" + ln.Addr().String()
	card := domain.Card{
		Name: "courier", Description: "Quotes parcel delivery.", Version: "0.1.0",
		SupportedInterfaces: []domain.Interface{{URL: base + "/rpc", ProtocolBinding: "JSONRPC", ProtocolVersion: "1.0"}},
		DefaultInputModes:   []string{"text/plain"}, DefaultOutputModes: []string{"text/plain"},
		Skills: []domain.Skill{{ID: "quote", Name: "Delivery quote", Description: "Fee by city.", Tags: []string{"shipping"}}},
	}
	remote := service.Remote{Model: model, Tasks: repository.NewMemory(), Agent: agent.Agent{
		Name: "courier", Tools: kit.NewRegistry(rateTool()),
		System: `Quote delivery fees with the rate tool. If the city is unknown to you, reply "NEED: <question>".`,
	}}
	srv := &http.Server{Handler: transport.Handler(remote, card), ReadHeaderTimeout: 5 * time.Second}
	go srv.Serve(ln) // returns when srv is closed
	defer srv.Close()

	trace.Section("discover: read the agent card")
	c, err := transport.Discover(ctx, base)
	if err != nil {
		return err
	}
	trace.Log("", "card", "%s: %s (skill %s)", c.Card.Name, c.Card.Description, c.Card.Skills[0].ID)

	trace.Section("send a task; the remote agent needs more information")
	task, err := c.Send(ctx, "msg-1", "", "What does it cost to deliver my parcel?")
	if err != nil {
		return err
	}
	trace.Log("", "state", "%s %s", task.ID, task.Status.State)
	if task.Status.State == domain.InputRequired && task.Status.Message != nil {
		reply, err := agent.Run(ctx, model, agent.Agent{Name: "assistant", System: "You know the user lives in Pune. Answer the other agent's question briefly."},
			"Another agent asks: "+task.Status.Message.Text())
		if err != nil {
			return err
		}
		if task, err = c.Send(ctx, "msg-2", task.ID, reply); err != nil {
			return err
		}
		trace.Log("", "state", "%s %s", task.ID, task.Status.State)
	}
	if task, err = c.Get(ctx, task.ID); err != nil {
		return err
	}
	for _, a := range task.Artifacts {
		trace.Log("", "result", "%s", a.Parts[0].Text)
	}

	trace.Section("failures: the protocol refuses these")
	_, err = c.Send(ctx, "msg-3", task.ID, "Actually, make it free.")
	trace.Log("", "refused", "message to a finished task: %v", err)
	_, err = c.Get(ctx, "task-999")
	trace.Log("", "refused", "unknown task: %v", err)
	fmt.Fprintf(w, "spend: %s\n", budget)
	return nil
}
