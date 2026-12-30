# Goal loop until verified

Attempt, check in code, feed the failures back, repeat until the check passes.

**The replies are scripted.** The default run uses a fake model whose answers were written in advance, so it shows the control flow, not model intelligence. Tool results and checks are computed by the code.

```sh
# from prototypes/
go run ./agent-patterns/planning/goal-loop          # offline, free
go run ./agent-patterns/planning/goal-loop -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested here
go test -race ./agent-patterns/planning/goal-loop
```

## Control flow

```
goal -> worker -> verify (code) -> no problems? -> done
           ^            |
           +-- last attempt + list of problems
     guards: max 5 iterations; an attempt seen before stops the loop
```

## When to use / not

- Use: you have a cheap, trustworthy checker: tests, type checker, constraint validator.
- Avoid: success is a matter of taste, or the checker can be gamed.

## Cost in model calls

1 per iteration, at most 5.

## Failure case in the demo

The model keeps returning the same broken schedule. It never gets to declare itself done, and the repeat is detected.

## Code (read in this order)

`verify.go` (the checker), `loop.go`, `main.go`.

No repository layer: each iteration needs only the last attempt.

Built from scratch: the control flow and its guards. Borrowed: `encoding/json`, `strings`, `flag` for plumbing, plus the shared `internal/agentkit` (model interface, fake, tool registry, budget, trace).

## In real products and papers

- [vercel-labs/ralph-loop-agent](https://github.com/vercel-labs/ralph-loop-agent): an outer loop that calls a completion verifier, with an iteration limit.
- [Claude Code /goal](https://code.claude.com/docs/en/goal): a session goal judged after each turn by a separate small model. That is a model judge; this prototype uses code, which is stricter but only covers what can be written as rules.
