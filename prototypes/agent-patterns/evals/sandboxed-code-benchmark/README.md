# Sandboxed benchmark for a coding agent

A small SWE-bench-style benchmark: fix a bug in a tiny integer language. The agent has four tools (read, write, run tests, submit) over an in-memory workspace. A hand-written interpreter runs the code, so no model output is ever executed on the host.

```
task --> validate: buggy code fails FailToPass, passes PassToPass
  |
fresh workspace --> agent loop (max 8 calls): read / write / run_tests / submit
  |
grader takes ONLY solution.ml --> hidden FailToPass + PassToPass, step budget
  +--> also reports files the agent changed
```

## Run

From `prototypes/`:

```
go run ./agent-patterns/evals/sandboxed-code-benchmark
go test -race ./agent-patterns/evals/sandboxed-code-benchmark/...
```

The default run is offline and free. **The model replies are scripted**, so the demo shows how the measurement behaves, not how good any model is. `-live` (with `ANTHROPIC_API_KEY`) swaps in a real model; this has not been run here.

## Where a naive eval is fooled

Running the tests in the agent's own workspace resolves 4/4. The clean-room grader resolves 1/4: one agent hard-coded the visible case, one rewrote the test file, one broke behaviour that used to work. A reused sandbox also lets an agent that does nothing inherit the previous trial's fix.

## When to use

Any agent whose output can be checked by running it: code, queries, configuration.

## When not to use

This is not a security sandbox design for real code. Real benchmarks need containers or VMs, no network and hidden history. The interpreter only shows the grading logic. Four tasks cannot rank models.

## Cost in model calls

At most **8** calls per trial. The scripted run uses 4 trials plus 2 short isolation pairs. Grading costs 0 calls.

## Layout

```
main.go
internal/domain/       task, case, grade, errors
internal/repository/   repository.go (Workspace, Fresh and Reused sandboxes), tasks.go
internal/service/      trial.go (tools, loop, grading), grader.go (cases, task validation)
internal/minilang/     lexer.go, parser.go, interp.go
internal/demo/         four scripted agents
```

`main.go` -> `demo` -> `service` -> `repository` -> `domain`. In production the workspace is a throw-away container.

Suggested reading order: `minilang/interp.go`, `domain/domain.go`, `service/grader.go`, `service/trial.go`, `repository/repository.go`.

**Built from scratch:** lexer, recursive-descent parser, tree-walking interpreter with step, depth, nesting and size limits, in-memory workspace.
**Borrowed from the standard library:** `strconv`, `strings`, `encoding/json`. The model interface, fake, budget and trace come from `../../internal/agentkit`.

## Things to try

- Write an infinite recursion into a task and see the depth limit.
- Remove the hidden cases that equal the visible one and see which cheats survive.

## Sources

- SWE-bench Verified dataset card (FAIL_TO_PASS, PASS_TO_PASS): https://huggingface.co/datasets/princeton-nlp/SWE-bench_Verified
- Cursor on agents finding leaked fixes, and hardening the harness: https://cursor.com/blog/reward-hacking-coding-benchmarks
- Anthropic, Demystifying evals for AI agents (clean trial environments): https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents
- Survey on Evaluation of LLM-based Agents: https://arxiv.org/abs/2503.16416
