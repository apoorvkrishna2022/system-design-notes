# Cost and latency budgets

A change that keeps accuracy can still be too slow or too expensive. Measure tokens, money and latency percentiles per configuration and fail on a budget; cap agent loops with a hard limit.

```
go run ./agent-patterns/evals/cost-latency-budgets          # from prototypes/, offline and free
go run ./agent-patterns/evals/cost-latency-budgets -live    # real API: needs ANTHROPIC_API_KEY, costs money
```

The default model is a **scripted fake**: its replies are written in advance, so the run shows how the eval works, not how good a model is. `-live` has not been run.

## Control flow

```
task -> [timer] model call -> usage x price, duration -> sample store
samples -> accuracy, mean, p50, p95, cost -> budget -> violations
agent loop -> Limit(model) -> budget spent -> stop
```

## Where the naive eval is fooled
All three configurations score 100%. One costs far more per task; one has a good mean latency but a p95 over the limit. A naive accuracy (or mean latency) eval ships both.

Delays, reply lengths and prices here are **invented** (a virtual clock, not real time). With `-live` the real clock is used, but the price table is still an illustrative constant: set it to your model's prices. Tool use is not offered during the measured tasks.

## When to use / when not
- Use: anything user-facing or billed per token; every agent loop needs the cap.
- Not: do not let budgets replace quality checks.

## Cost in model calls
3 configurations x 20 tasks = 60, plus 4 for the runaway loop.

## Real products and papers
- [promptfoo assertions](https://promptfoo.dev/docs/configuration/expected-outputs/deterministic): `cost` and `latency` thresholds.
- [Anthropic, Demystifying evals for AI agents](https://anthropic.com/engineering/demystifying-evals-for-ai-agents): track latency, token usage, cost per task, error rates.

## Layout
```
main.go                 wiring
internal/domain/        values, no imports from other layers
internal/repository/    dataset or result store behind an interface
internal/service/       the eval logic; tests sit here
internal/demo/          the narrated run and the fake's script
```
Dependencies point inward: `main -> demo -> service -> repository -> domain`. There is no transport layer because there is no server.

Reading order: `domain` -> `service/measure.go` -> `demo`.

## Built from scratch vs borrowed
- Built: percentiles, cost, budget judging, virtual clock.
- Borrowed: `time`; the hard cap is `agentkit.Budget`. The shared `agentkit` core supplies the model interface, fake, budget and trace.

## Try or break
- Change `i%10 == 9` to `i%30 == 29`: does p95 still see it?
- Add an error-rate budget.
