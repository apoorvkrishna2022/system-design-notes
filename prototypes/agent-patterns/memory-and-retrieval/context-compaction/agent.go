package main

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	kit "prototypes/agent-patterns/internal/agentkit"
	"prototypes/agent-patterns/memory-and-retrieval/internal/history"
)

const (
	threshold = 60 // tokens; real systems compact near the context limit
	keepUnits = 3  // newest units stay word for word
	pinMark   = "IMPORTANT: "

	summaryHead = "Summary of earlier conversation:\n"
	pinHeader   = "\nPinned by code:\n" // only the lines after its last use are code-written
)

// compact replaces old turns with a summary. The program, not the model,
// guarantees that lines marked IMPORTANT survive.
func compact(ctx context.Context, m kit.Model, msgs []kit.Message) (out []kit.Message, restored int, err error) {
	units := history.Units(msgs)
	if history.Tokens(msgs...) <= threshold || len(units) <= keepUnits {
		return msgs, 0, nil
	}
	cut := len(units) - keepUnits
	old := slices.Concat(units[:cut]...)
	recent := slices.Concat(units[cut:]...)

	var transcript strings.Builder
	var pinned []string
	for _, msg := range old {
		fmt.Fprintf(&transcript, "%s: %s\n", msg.Role, msg.Text)
		for _, r := range msg.ToolResults {
			fmt.Fprintf(&transcript, "tool: %s\n", r.Content)
		}
		if msg.Role == kit.RoleUser {
			pinned = append(pinned, pins(msg.Text)...)
		}
	}
	summary, err := kit.Ask(ctx, m, "summarizer", "Summarise for your future self: goals, decisions, constraints, open items.", transcript.String())
	if err != nil {
		// Refused, truncated or down: fall back to dropping old turns, keeping pins.
		summary, restored = "", 0
	}
	var section strings.Builder
	for _, p := range pinned {
		if !strings.Contains(summary, p) {
			restored++
		}
		section.WriteString(p + "\n")
	}
	if len(pinned) > 0 {
		// Always written, even if the summary kept the line: the next
		// compaction trusts only this section, not the model's text.
		summary += pinHeader + section.String()
	}
	head := kit.User(summaryHead + summary)
	return append([]kit.Message{head}, recent...), restored, nil
}

// pins returns the protected lines of a user message. In a summary message from
// an earlier compaction those are the lines in the section code wrote.
func pins(text string) []string {
	if strings.HasPrefix(text, summaryHead) {
		i := strings.LastIndex(text, pinHeader)
		if i < 0 {
			return nil
		}
		return strings.Split(strings.TrimSuffix(text[i+len(pinHeader):], "\n"), "\n")
	}
	if strings.HasPrefix(text, pinMark) {
		return []string{text}
	}
	return nil
}

func conversation() []kit.Message {
	var msgs []kit.Message
	for _, turn := range [][2]string{
		{"IMPORTANT: never phone me, email only.", "Understood."},
		{"My order A-17 arrived with a cracked dock.", "Sorry. I opened replacement ticket T-9."},
		{"While I wait, can I charge on the old dock?", "No, a cracked dock should stay unplugged."},
		{"How loud is the robot on carpet?", "Louder than on wood, because suction rises."},
		{"Which filter should I buy?", "The F2 filter fits your model."},
		{"Does it map two floors?", "Yes, it stores up to three maps."},
	} {
		msgs = append(msgs, kit.User(turn[0]), kit.Assistant(turn[1]))
	}
	return msgs
}

// Report compares the history before and after.
type Report struct {
	Before, After, Restored int
	History                 []kit.Message
}

func run(ctx context.Context, w io.Writer, model kit.Model) (Report, error) {
	tr := kit.NewTrace(w)
	budget := kit.NewBudget(kit.Limits{MaxCalls: 2})
	m := kit.Traced(kit.Limit(model, budget), tr)
	msgs := conversation()
	r := Report{Before: history.Tokens(msgs...)}
	tr.Section("compacting %d messages, ~%d tokens (threshold %d)", len(msgs), r.Before, threshold)
	out, restored, err := compact(ctx, m, msgs)
	if err != nil {
		return r, err
	}
	r.After, r.Restored, r.History = history.Tokens(out...), restored, out
	tr.Section("new history: ~%d tokens, %d pinned line(s) the summary had lost", r.After, restored)
	for _, msg := range out {
		tr.Log("", string(msg.Role), "%s", msg.Text)
	}
	fmt.Fprintln(w, "\ncost:", budget)
	return r, nil
}
