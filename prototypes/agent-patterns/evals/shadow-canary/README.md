# Shadow and canary rollout

**Where the naive eval is fooled:** offline shadow results look fine; only served users reveal the problem.

```
go run ./agent-patterns/evals/shadow-canary      # from prototypes/
go test -race ./agent-patterns/evals/shadow-canary/...
```

Add `-live` with `ANTHROPIC_API_KEY` set to use a real model (costs money; not exercised by the authors, and results will differ). The default replies are scripted, so the demo shows the measurement, not model intelligence.

## Flow

```
mirror -> candidate (dry run, replies dropped)
users  -> hash(user) % 100 < p ? candidate : base -> gate(invalid, sample size, z-score) -> advance | hold | rollback
```

## Concepts

| concept | where (under internal/) |
|---|---|
| shadow with side effects suppressed | service/rollout.go `Serve`, `Shadow` |
| sticky bucketing with hand-written FNV-1a | service/stats.go `Bucket` |
| two-proportion z gate, minimum sample | service/stats.go `ZScore`, service/rollout.go `Gate` |

## When to use

- Use it for: changing prompt or model in a live product.
- Not for: too little traffic to ever reach the minimum sample; use offline evals and human review.

**Cost in model calls:** about 1 per request; shadow doubles the cost of mirrored traffic.

## What real production does differently

It runs stages over hours or days, watches latency and cost too, and corrects for checking the same test repeatedly (peeking), which this gate does not.

## Try or break

- Remove the dry-run check in `Serve` and run the tests.
- Lower the minimum sample to 5 and replay.

## Layout

```
main.go        wiring
  internal/domain/
  internal/repository/
  internal/service/
  internal/demo/
```

Dependencies point inwards: demo -> service -> domain; the repository supplies fixtures behind an interface. There is no transport layer because nothing is served.

**Built from scratch:** FNV-1a, bucketing, z statistic, gates.

**Borrowed from the standard library:** `math.Sqrt` (plumbing, not the lesson).

**Reading order:** domain, repository, service/stats.go, service/rollout.go, demo.

## Sources

- [LaunchDarkly: catch and revert AI failures](https://launchdarkly.com/blog/catch-and-revert-ai-failures-in-production/)
- [shadow first, canary second](https://my-slops.github.io/Blog/posts/2026/04/shadow-to-canary-llm-release-workflow/)
