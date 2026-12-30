# Production (online) monitoring

Score live traffic with no reference answers: cheap checks on everything, a judge on a sample, a sliding-window alert, a drift number and a review queue.

```
go run ./agent-patterns/evals/production-monitoring          # from prototypes/, offline and free
go run ./agent-patterns/evals/production-monitoring -live    # real API: needs ANTHROPIC_API_KEY, costs money
```

The default model is a **scripted fake**: its replies are written in advance, so the run shows how the eval works, not how good a model is. `-live` has not been run.

## Control flow

```
request -> assistant -> reply -> cheap checks (100%) -> redact -> ring buffer of traces
                                 judge (hash-sampled 20%) -+
                        bad? -> review queue; sliding window > limit -> alert
                        topic mix before vs after -> PSI
```

## Where the naive eval is fooled
The whole-run bad rate stays under the limit, while the 20-request window crosses it shortly after refund questions surge. Unsampled vague replies slip through, because the cheap checks cannot see them.

The PII redaction and refusal detection are narrow patterns, not complete filters. "PSI above 0.25 means a large shift" is a common rule of thumb; no source was checked for it here.

## When to use / when not
- Use: anything in production.
- Not: as the only eval: users see the failure before you do.

## Cost in model calls
One per request plus the sampled judge: 200 + 44 in the demo. The judge's verdicts are **scripted** by a simple rule.

## Real products and papers
- [LangSmith online evaluations](https://docs.langchain.com/langsmith/online-evaluations): sampled, reference-free evaluators on production traces.
- [Anthropic, Demystifying evals for AI agents](https://anthropic.com/engineering/demystifying-evals-for-ai-agents): monitoring finds what offline evals miss, but has no ground truth.

## Layout
```
main.go                 wiring
internal/domain/        values, no imports from other layers
internal/repository/    dataset or result store behind an interface
internal/service/       the eval logic; tests sit here
internal/demo/          the narrated run and the fake's script
```
Dependencies point inward: `main -> demo -> service -> repository -> domain`. There is no transport layer because there is no server.

Reading order: `domain` -> `repository` -> `service/signals.go` -> `service/monitor.go` -> `demo`.

## Built from scratch vs borrowed
- Built: hash sampling, ring buffer, sliding window, PSI, redaction, injection-resistant verdict parsing.
- Borrowed: `regexp`, `crypto/sha256`, `math`. The shared `agentkit` core supplies the model interface, fake, budget and trace.

## Try or break
- Set the sample rate to 0.02: when does the alert fire?
- Make the window 200 and watch the incident disappear.
