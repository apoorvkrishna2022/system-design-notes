# Program-aided reasoning (PAL)

The model turns the problem into a program; an interpreter does the computing. The interpreter here is hand-written and tiny: assignments, arithmetic, lists, `sum/min/max`, and two read-only data functions.

**The model is a script.** Every reply is written in advance, so this shows control flow, not model intelligence. Checks, tool results, scores and counts are computed by the code.

```bash
cd prototypes
go run ./agent-patterns/reasoning/program-aided           # offline, free, deterministic
go test -race ./agent-patterns/reasoning/program-aided/...
```

`-live` (with `ANTHROPIC_API_KEY` set) uses a real model and costs money. It has not been run.

## Control flow

```
question -> model -> program -> lex -> parse+eval --> "answer"
              ^                     |
              +------- error -------+        (max 3 attempts)
                          price()/qty() -> Inventory (read only)
```

## When to use

Exact arithmetic, aggregation, date or unit math over data.

**When not to:** Judgement or language tasks. Never pass model text to a real `eval` or shell.

**Cost in model calls:** 1 call, up to 3 with repairs (3 in the demo).

## Failure cases shown

A hostile program cannot even be parsed, an undefined variable is reported back, the third attempt runs. Demo 2: a program with the wrong business logic runs cleanly and is wrong: the interpreter guarantees arithmetic, not intent.

## Layout

```
main.go        wiring only
internal/
  minilang/    lexer, parser/evaluator, builtins (the sandbox)
  repository/  Inventory interface, read-only
  service/     host functions and repair loop
  demo/        truth computed in Go, scripted scenarios
  (no domain/: the value types live in the interpreter and repository)
```

Dependencies point one way: `main -> demo -> service -> repository`. `agentkit` is the shared core (model interface, fake, budget, trace).
No transport layer: this is a command-line demo.

Built from scratch: the control loop, parsers, checks and stores above. Borrowed from the standard library: string, regexp, sorting and concurrency basics, plus the shared `agentkit`.

Suggested reading order: `internal/demo`, then `internal/service`, then what it calls.

## Papers and products

- [Gao et al., PAL](https://arxiv.org/abs/2211.10435)
- [Claude code execution tool](https://platform.claude.com/docs/en/agents-and-tools/tool-use/code-execution-tool): a hosted sandbox that runs Bash and code
- [Gemini API code execution](https://ai.google.dev/gemini-api/docs/code-execution)

## Try to break it

- Add a `round` builtin.
- Try to make the interpreter loop or read a file; then read `lexer.go` to see why you cannot.
