# Reflection

One model writes, then reviews its own draft in a separate request, then revises. The loop ends on approval, on a revision that changes nothing, or at a round limit.

**The model replies are scripted.** By default a fake model returns text written in advance, so the demo shows the control flow, not model intelligence. Parsing, checks, tool results and counts are computed by the code.

```
go run ./agent-patterns/reflection/reflection          # from prototypes/, offline and free
go test -race ./agent-patterns/reflection/reflection/...
```

`-live` uses the real API and needs `ANTHROPIC_API_KEY`; it costs money, has not been run for this prototype, and the narration (written for the script) may not match what a real model does.

## Control flow

```
task --> writer --> draft --> critic --approved--> done
                      ^          |
                      |       issues
                      +-- writer revises   (same text again => stalled; R critiques => stop)
```

## When to use it, and when not

- Use: criteria you can state in words (tone, completeness, style) and where a second look visibly helps.
- Avoid: facts, arithmetic or code correctness. The critic shares the writer's blind spots; use a tool or test instead.

## Cost in model calls

At most `2R` calls for `R` critiques: 1 draft, `R` critiques, `R-1` revisions.

## Failure cases in the demo

- A critic that never approves: the writer repeats itself and stall detection stops the loop.
- A critic that approves a wrong answer: the demo computes the true value outside the loop.
- An unreadable critique, or "approved" together with issues, is never counted as approval (see tests).

## Code layout

```
reflection/
  main.go            wiring
  internal/service/  the loop
  internal/demo/     scenarios

No repository or domain layer: a run keeps one draft and nothing is stored.
```

Dependencies point one way: `main -> demo -> service -> everything else`. Model access and the tool registry come from `../../internal/agentkit`.

## Try or break

1. Set `MaxRounds` to 1 and see which scenarios change.
2. Remove the stall check and count the calls spent in scenario 2.
3. Let an unreadable critique count as approval and run the tests.

## Sources

- [Anthropic, Building effective agents](https://www.anthropic.com/engineering/building-effective-agents): calls this shape the evaluator-optimizer workflow and recommends it when evaluation criteria are clear.
- [Huang et al., Large Language Models Cannot Self-Correct Reasoning Yet](https://arxiv.org/abs/2310.01798): without external feedback, self-correction of reasoning often fails to help and can hurt.
- [Claude Code best practices](https://code.claude.com/docs/en/best-practices): a shipped form of the idea, where a reviewer subagent with fresh context reviews the diff.
