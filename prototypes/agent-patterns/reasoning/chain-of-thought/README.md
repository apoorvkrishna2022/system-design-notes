# Chain of thought

Ask the model to write its intermediate steps before the answer. A worked exemplar shows the shape. Because the steps are text, the program can re-check them. (The checker is this prototype's addition, not part of the technique.)

**The model is a script.** Every reply is written in advance, so this shows control flow, not model intelligence. Checks, tool results, scores and counts are computed by the code.

```bash
cd prototypes
go run ./agent-patterns/reasoning/chain-of-thought           # offline, free, deterministic
go test -race ./agent-patterns/reasoning/chain-of-thought/...
```

`-live` (with `ANTHROPIC_API_KEY` set) uses a real model and costs money. It has not been run.

## Control flow

```
exemplars + question -> model -> "Step: a op b = c" ... "Answer: N"
                          ^                      |
                          |   error message      v
                          +--------------- recompute every step -> verified answer
                                          (at most 3 attempts)
```

## When to use

Multi-step arithmetic, logic or policy questions where you want to see, log or check the steps.

**When not to:** Simple lookups (extra tokens and latency for nothing). Do not read the written steps as proof of how the model reached the answer. Models with built-in thinking already reason internally, so an explicit "think step by step" prompt may add little.

**Cost in model calls:** 1 call; here up to 3 with repairs. Output tokens grow with the chain.

## Failure cases shown

Demo 1: a bare wrong answer offers nothing to check. Demo 2: an arithmetic slip is found and sent back. Demo 3: the steps verify but model the problem wrongly (6 cuts instead of 5); a step checker cannot catch that.

## Layout

```
main.go        wiring only
internal/
  domain/      Exemplar, Result
  repository/  Exemplars interface, in-memory
  service/     Solver (Direct, Chain), CheckChain
  demo/        scripted scenarios
```

Dependencies point one way: `main -> demo -> service -> repository -> domain`. `agentkit` is the shared core (model interface, fake, budget, trace).
No transport layer: this is a command-line demo.

Built from scratch: the control loop, parsers, checks and stores above. Borrowed from the standard library: string, regexp, sorting and concurrency basics, plus the shared `agentkit`.

Suggested reading order: `internal/demo`, then `internal/service`, then what it calls.

## Papers and products

- [Wei et al., Chain-of-Thought Prompting](https://arxiv.org/abs/2201.11903)
- [Claude extended thinking docs](https://platform.claude.com/docs/en/build-with-claude/extended-thinking): reasoning built into the API (the fixed-budget form is marked deprecated there in favour of adaptive thinking)

## Try to break it

- Script a chain whose answer differs from its last step.
- Lower `maxAttempts` to 1.
