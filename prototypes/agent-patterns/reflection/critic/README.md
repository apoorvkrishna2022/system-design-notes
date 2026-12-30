# CRITIC (tool-checked critique)

Draft from memory, then verify with tools and revise from what they returned. A verdict is accepted only if its number appeared in a successful tool result.

**The model replies are scripted.** By default a fake model returns text written in advance, so the demo shows the control flow, not model intelligence. Parsing, checks, tool results and counts are computed by the code.

```
go run ./agent-patterns/reflection/critic          # from prototypes/, offline and free
go test -race ./agent-patterns/reflection/critic/...
```

`-live` uses the real API and needs `ANTHROPIC_API_KEY`; it costs money, has not been run for this prototype, and the narration (written for the script) may not match what a real model does.

## Control flow

```
question --> draft --> critic turn <-------------+
                          |                      |
                          |-- tool calls --> lookup / calc (results or errors)
                          |
                          +-- verdict --> number seen in a tool result? --yes--> answer
                                                   |no
                                                   +--> rejected, try again (max T turns)
```

## When to use it, and when not

- Use: claims can be checked by search, a database, a calculator or a test run.
- Avoid: nothing external can check the claim; then this is only reflection with extra steps.

## Cost in model calls

1 draft plus one call per critic turn (at most `T`). The demo's clean run uses 4.

## Failure cases in the demo

- Unknown fact, code instead of arithmetic, and a tool that does not exist: each comes back as an error result.
- "Looks right" without any tool use is rejected, and after the limit no answer is returned.

The evidence check is deliberately narrow: it proves a tool produced the number, not that the model asked the right question (`12+20` would also pass).

## Code layout

```
critic/
  main.go
  internal/repository/  Facts interface (stands for search or a database)
  internal/service/     the two read-only tools and the loop
  internal/demo/
  ../internal/expr/     hand-written integer calculator (no code execution)
```

Dependencies point one way: `main -> demo -> service -> everything else`. Model access and the tool registry come from `../../internal/agentkit`.

## Try or break

1. Script `calc("12+20")` and see the narrow evidence check accept it.
2. Tighten the check so the answer must come from `calc`.
3. Add a second facts implementation with stale values.

## Sources

- [Gou et al., CRITIC: LLMs Can Self-Correct with Tool-Interactive Critiquing](https://arxiv.org/abs/2305.11738) (ICLR 2024): verify with tools such as search and code interpreters, then revise.
