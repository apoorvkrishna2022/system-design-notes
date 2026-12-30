# Repeated trials, confidence intervals, pass@k and pass^k

Run every task many times. Report an interval, the chance of at least one success in k tries (pass@k) and the chance of k successes out of k (pass^k).

```
go run ./agent-patterns/evals/repeated-trials          # from prototypes/, offline and free
go run ./agent-patterns/evals/repeated-trials -live    # real API: needs ANTHROPIC_API_KEY, costs money
```

The default model is a **scripted fake**: its replies are written in advance, so the run shows how the eval works, not how good a model is. `-live` has not been run.

## Control flow

```
agent x task x n trials -> results store -> per task: Wilson CI, pass@k, pass^k
                                          -> per agent: pooled rate, mean of per-task pass@k / pass^k
```

## Where the naive eval is fooled
The two agents swap places depending on the metric: the flaky one wins pass@3, the steady one that always fails one task wins pass^3. Their success-rate intervals overlap. 5 of 5 successes still allows a true rate near 57%.

The pooled interval treats all trials as independent. Trials of one task are correlated, so for claims about new tasks it is too narrow.

## When to use / when not
- Use: non-deterministic systems, comparisons between versions, reliability claims.
- Not: a fully deterministic function; one run is enough.

## Cost in model calls
agents x tasks x trials: 2 x 5 x 20 = 200 in the demo.

## Real products and papers
- [tau-bench](https://arxiv.org/abs/2406.12045?context=cs): introduced pass^k for tool agents.
- [Anthropic, Demystifying evals for AI agents](https://anthropic.com/engineering/demystifying-evals-for-ai-agents): pass@k versus pass^k.
- [Adding Error Bars to Evals](https://arxiv.org/abs/2411.00640v1); [a caution that normal-approximation intervals fail on small samples](https://web3.arxiv.org/pdf/2503.01747).
- [NIST handbook: Wilson method](https://itl.nist.gov/div898/handbook/prc/section2/prc241.htm).

## Layout
```
main.go                 wiring
internal/domain/        values, no imports from other layers
internal/repository/    dataset or result store behind an interface
internal/service/       the eval logic; tests sit here
internal/demo/          the narrated run and the fake's script
```
Dependencies point inward: `main -> demo -> service -> repository -> domain`. There is no transport layer because there is no server.

Reading order: `domain` -> `repository` -> `service/stats.go` -> `service/runner.go` -> `demo`.

## Built from scratch vs borrowed
- Built: Wilson interval, unbiased pass@k and pass^k estimators, the results store.
- Borrowed: `math`. The shared `agentkit` core supplies the model interface, fake, budget and trace.

## Try or break
- Set `trials` to 3 (and shorten the patterns) and watch the intervals widen.
- Replace `PassPow` with `rate^k` and compare.
