# Chain-of-Verification (CoVe)

Draft a list, plan one check question per item, answer each in a fresh request that cannot see the draft, then write the answer from the items that survived.

**The model replies are scripted.** By default a fake model returns text written in advance, so the demo shows the control flow, not model intelligence. Parsing, checks, tool results and counts are computed by the code.

```
go run ./agent-patterns/reflection/chain-of-verification          # from prototypes/, offline and free
go test -race ./agent-patterns/reflection/chain-of-verification/...
```

`-live` uses the real API and needs `ANTHROPIC_API_KEY`; it costs money, has not been run for this prototype, and the narration (written for the script) may not match what a real model does.

## Control flow

```
question --> baseline items --> planner: one question per item
                                  |
                 +----------------+----------------+
                 v                v                v      (concurrent, no draft in context)
              check-1          check-2          check-3
                 +----------------+----------------+
                                  v
                    code keeps verified items --> reviser --> code rejects smuggled items
```

## When to use it, and when not

- Use: list or multi-fact answers where each claim can be asked about on its own.
- Avoid: errors in reasoning steps or opinions (the paper did not test those), or when a tool can check the facts directly.

## Cost in model calls

`N + 3` calls for `N` items (baseline, plan, `N` checks, revision). `N` is capped at 8. Checks run concurrently, so trace order varies between runs; results do not.

## Failure cases in the demo

- Joint checking (the model sees its draft) repeats the error; this is scripted to illustrate the risk the paper describes.
- Items with no question or an unreadable answer are dropped, not trusted.
- A revision that mentions a dropped item is replaced by the plain verified list, even when the mention is harmless. The check is a simple substring match.

The checks still use the same model's knowledge: independence reduces copying, it does not add facts.

## Code layout

```
chain-of-verification/
  main.go
  internal/service/  the pipeline
  internal/demo/

No repository layer: nothing is stored or looked up.
```

Dependencies point one way: `main -> demo -> service -> everything else`. Model access and the tool registry come from `../../internal/agentkit`.

## Try or break

1. Put the baseline into the check prompt and watch the test fail.
2. Lower `maxItems` to 2.
3. Have the planner skip an item and see what happens to it.

## Sources

- [Dhuliawala et al., Chain-of-Verification Reduces Hallucination in Large Language Models](https://arxiv.org/abs/2309.11495) (Findings of ACL 2024): the four steps, and the factored variant that hides earlier answers.

I found no product documentation that says it uses this exact method.
