# Prompt chaining

A fixed sequence of calls. Code decides the order and checks each output with a gate before paying for the next step.

```
input -> [outline] -> gate -> [draft] -> gate -> [sms] -> gate -> done
                       |                  |
                  retry with the reason; after 2 attempts, stop
```

## Run (from `prototypes/`)

```sh
go run ./agent-patterns/workflows/prompt-chaining
go test -race ./agent-patterns/workflows/prompt-chaining/...
# real model, costs money, needs ANTHROPIC_API_KEY:  add -live
```

**The default replies are scripted.** The demo shows control flow, not model intelligence.
With `-live` a real model may not make the scripted mistakes, so the failure cases may not appear.

## What the demo shows

1. The outline omits breaking changes; the gate says why; the retry fixes it.
2. A draft stays too long twice, so the chain stops and the last step is never called.

## When to use

The task splits into steps that are the same every time (write then translate, outline then write).

**Not when:** the steps depend on the input (use orchestrator-workers), or one call is already good enough. Latency adds up, step by step.

## Cost in model calls

One per step, plus retries: 3 at best, at most 6 here.

## Where it is used

- [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents): marketing copy then translation; outline, check, then document.
- [AI Chains, Wu et al.](https://arxiv.org/abs/2110.01691v2) studied chaining prompts in an interactive tool.

## Code, in reading order

```
internal/service/chain.go  the engine: steps, gates, retries
internal/service/steps.go  one concrete chain and its gates
internal/demo/demo.go      scenarios
```

Dependencies point inwards: `main -> demo -> service -> repository/domain`. Written here: the pattern itself and everything in the tree above. From the standard library: `strings`. No repository layer: nothing is stored. The model client, tool registry, budget and trace come from `agent-patterns/internal/agentkit`.

## Try or break

- Remove `OutlineGate` and see the missing breaking change reach the text message.
- A gate only checks what you wrote. Make the fake draft short but wrong: it passes.
