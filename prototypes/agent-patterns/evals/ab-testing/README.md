# A/B testing

Split real users between two prompts and compare outcomes, with the checks that keep the answer honest.

```
go run ./agent-patterns/evals/ab-testing          # from prototypes/, offline and free
go run ./agent-patterns/evals/ab-testing -live    # real API: needs ANTHROPIC_API_KEY, costs money
```

The default model is a **scripted fake**: its replies are written in advance, so the run shows how the eval works, not how good a model is. `-live` has not been run.

## Control flow

```
user id -> hash -> A or B (sticky) -> reply -> outcome -> one row per user
rows -> sample ratio check -> two-proportion z-test + 95% interval -> decide
```

## Where the naive eval is fooled
With 100 users B looks worse than A. Losing some of B's failures in logging makes B look much better; the sample ratio check catches it. Checking p after every batch and stopping at the first p<0.05 declares winners in A/A tests far more often than 5%. Bonferroni is a simple, conservative fix; sequential methods do better.

## When to use / when not
- Use: the outcome you care about is user behaviour and you have enough traffic.
- Not: low traffic, or a change that could cause harm; gate offline first.

## Cost in model calls
Only 8 here (one reply per variant per ticket type). Users are **simulated**: a seeded random generator, with assumed success rates of 70% when the reply names the next step and 55% otherwise. The lift is therefore a property of the simulation.

## Real products and papers
- [Johari et al., always valid p-values](https://arxiv.org/abs/1512.04922): the peeking problem.
- [Review of A/B testing methodology](https://arxiv.org/pdf/2212.11366): A/A tests and sample ratio mismatch checks.
- [Anthropic, Demystifying evals for AI agents](https://anthropic.com/engineering/demystifying-evals-for-ai-agents): A/B tests measure user outcomes but are slow and need traffic.

## Layout
```
main.go                 wiring
internal/domain/        values, no imports from other layers
internal/repository/    dataset or result store behind an interface
internal/service/       the eval logic; tests sit here
internal/demo/          the narrated run and the fake's script
```
Dependencies point inward: `main -> demo -> service -> repository -> domain`. There is no transport layer because there is no server.

Reading order: `repository` -> `service/experiment.go` -> `service/stats.go` -> `demo`.

## Built from scratch vs borrowed
- Built: sticky assignment, z-test, interval, SRM test, peeking simulation.
- Borrowed: `crypto/sha256`, `math.Erfc`, seeded `math/rand/v2`. The shared `agentkit` core supplies the model interface, fake, budget and trace.

## Try or break
- Set both success rates equal and change the seed: how often does it say ship?
- Run with `shareB = 0.1` and see the interval widen.
