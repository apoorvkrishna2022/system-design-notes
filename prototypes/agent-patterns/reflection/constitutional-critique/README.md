# Constitutional critique

Written principles, kept as data, are checked one at a time. A violation triggers a revision, and the passes repeat until one is completely clean. A regex guard backs up the rule that code can check.

**The model replies are scripted.** By default a fake model returns text written in advance, so the demo shows the control flow, not model intelligence. Parsing, checks, tool results and counts are computed by the code.

```
go run ./agent-patterns/reflection/constitutional-critique          # from prototypes/, offline and free
go test -race ./agent-patterns/reflection/constitutional-critique/...
```

`-live` uses the real API and needs `ANTHROPIC_API_KEY`; it costs money, has not been run for this prototype, and the narration (written for the script) may not match what a real model does.

## Control flow

```
request --> draft --> for each principle: critic --violates--> revise --+
                ^                                                      |
                +---------------- another pass if anything changed ----+
                          clean pass --> code guard --> send
                          P passes used, or guard trips --> withhold
```

## When to use it, and when not

- Use: behaviour rules that are easier to write in words than to code, and that should be auditable.
- Avoid: rules code can enforce exactly (enforce them in code), or tight latency budgets.

## Cost in model calls

1 draft, plus `principles x passes` critiques, plus 1 revision per violation. The first demo run uses 7.

## Failure cases in the demo

- The critic misses a leaked email address; the code guard withholds the reply.
- Revisions never satisfy a principle: nothing is sent.
- An unreadable critique counts as a violation (fail closed).

A later revision can break an earlier principle, which is why a whole clean pass is required.

## Code layout

```
constitutional-critique/
  main.go
  internal/repository/  Principles interface, in-memory implementation
  internal/service/     passes, revisions, code guard
  internal/demo/        the principles used
```

Dependencies point one way: `main -> demo -> service -> everything else`. Model access and the tool registry come from `../../internal/agentkit`.

## Try or break

1. Add a third principle and count the extra calls.
2. Find a phone number format the regex misses.
3. Delete the guard and rerun scenario 2.

## Sources

- [Bai et al., Constitutional AI: Harmlessness from AI Feedback](https://arxiv.org/abs/2212.08073): critique and revision against principles, used there to produce **training data** and followed by reinforcement learning from AI feedback. This prototype applies the same loop at request time, which is a different use.
