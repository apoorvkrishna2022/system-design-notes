# Step, trace and thread level evaluation

A step is one tool call or reply, a trace is one user turn, a thread is the whole conversation. A support agent issues refunds and the same four conversations are scored at all three levels.

```
thread  [ trace 1: step, step, reply ] [ trace 2: step, reply ] ...
          step eval:   did this call work?
          trace eval:  did this turn's reply match what this turn did?
          thread eval: right end state? repeated questions? invented IDs?
```

## Run

From `prototypes/`:

```
go run ./agent-patterns/evals/step-trace-thread
go test -race ./agent-patterns/evals/step-trace-thread/...
```

The default run is offline and free. **The model replies are scripted**, so the demo shows how the measurement behaves, not how good any model is. `-live` (with `ANTHROPIC_API_KEY`) swaps in a real model; this has not been run here.

## Where a naive eval is fooled

Step and turn checks all pass for `double` (the customer is refunded twice, each time legally) and `amnesia` (the agent keeps asking for an order ID it was given). Only the thread checks fail them. In the other direction, `recovered` fails a step check after a mistyped ID although the outcome is exactly right, so gating releases on step failures would punish a good agent. Use steps to locate problems and the thread to judge success.

The reply checks match English phrases; a real system would use a calibrated judge there.

## When to use

Multi-turn agents that change state: support, booking, operations.

## When not to use

One-shot tasks, where trace and thread are the same thing.

## Cost in model calls

Evaluation costs **0** calls. The four scripted threads use 15 agent calls, at most 5 per turn.

## Layout

```
main.go
internal/domain/       order, step, trace, thread, goal, finding
internal/repository/   Orders and Threads stores
internal/service/      agent.go (tool loop), levels.go (three evaluators)
internal/demo/         four scripted conversations
```

`main.go` -> `demo` -> `service` -> `repository` -> `domain`. In production threads are traces grouped by session ID.

Suggested reading order: `domain/domain.go`, `repository/repository.go`, `service/agent.go`, `service/levels.go`.

**Built from scratch:** the agent loop and all three evaluators.
**Borrowed from the standard library:** `regexp` for order IDs, `encoding/json` for tool arguments. The model interface, fake, budget and trace come from `../../internal/agentkit`.

## Things to try

- Add an idempotency key to `AddRefund` and see `double` pass.
- Add a thread check that flags a claim contradicting an earlier turn.

## Sources

- LangSmith multi-turn (thread) online evaluators: https://docs.langchain.com/langsmith/online-evaluations-multi-turn
- LangSmith evaluation concepts: https://docs.langchain.com/langsmith/evaluation-concepts
- Survey on Evaluation of LLM-based Agents: https://arxiv.org/abs/2503.16416 (section on frameworks covers stepwise and trajectory assessment)
