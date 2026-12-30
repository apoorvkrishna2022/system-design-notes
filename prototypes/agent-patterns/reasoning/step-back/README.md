# Step-back prompting

First ask a more general question (which principle applies?), then answer the specific one with that principle in the prompt. The applicability check is this prototype's addition.

**The model is a script.** Every reply is written in advance, so this shows control flow, not model intelligence. Checks, tool results, scores and counts are computed by the code.

```bash
cd prototypes
go run ./agent-patterns/reasoning/step-back           # offline, free, deterministic
go test -race ./agent-patterns/reasoning/step-back/...
```

`-live` (with `ANTHROPIC_API_KEY` set) uses a real model and costs money. It has not been run.

## Control flow

```
question -> [abstract] "which principle?" -> look up -> assumptions broken?
                 ^                                             | yes (max 3 tries)
                 +---------------------------------------------+
                                                               | no
              principle + question -> [apply] -> answer -> compare with the principle
```

## When to use

Questions where details distract from a rule: physics, policy, law, support rules.

**When not to:** No general rule exists, or the model already applies it reliably (two calls instead of one).

**Cost in model calls:** 2 calls; here up to 4 with a re-chosen principle.

## Failure cases shown

Direct answering is wrong. A principle that assumes a constant which the question changes is rejected by code. If only inapplicable principles are named, it gives up.

## Layout

```
main.go        wiring only
internal/
  domain/      Principle, Question, applicability and formula
  repository/  Principles interface (stands for a textbook or policy corpus)
  service/     Direct and StepBack
  demo/        scripted scenarios
```

Dependencies point one way: `main -> demo -> service -> repository -> domain`. `agentkit` is the shared core (model interface, fake, budget, trace).
No transport layer: this is a command-line demo.

Built from scratch: the control loop, parsers, checks and stores above. Borrowed from the standard library: string, regexp, sorting and concurrency basics, plus the shared `agentkit`.

Suggested reading order: `internal/demo`, then `internal/service`, then what it calls.

## Papers and products

- [Zheng et al., Take a Step Back](https://arxiv.org/abs/2310.06117)

## Try to break it

- Ask a question that changes only V and check that `boyle` is accepted.
