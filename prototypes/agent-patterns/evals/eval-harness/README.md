# Eval harness: versioned prompts and run comparison

**Where the naive eval is fooled:** the total pass rate rises while a critical case breaks.

```
go run ./agent-patterns/evals/eval-harness      # from prototypes/
go test -race ./agent-patterns/evals/eval-harness/...
```

Add `-live` with `ANTHROPIC_API_KEY` set to use a real model (costs money; not exercised by the authors, and results will differ). The default replies are scripted, so the demo shows the measurement, not model intelligence.

## Flow

```
prompt (hash) + dataset (hash) -> run N trials -> JSON record
record A vs record B -> same dataset? -> fixed / broke / flaky -> block if critical broke
```

## Concepts

| concept | where (under internal/) |
|---|---|
| content-hash versioning | service/harness.go `Hash` |
| repeated trials, abort on model error | `Evaluate` |
| case-by-case comparison and gate | `Compare` |
| immutable file-backed runs | repository/repository.go `Files` |

## When to use

- Use it for: every prompt or model change.
- Not for: a one-off experiment you will throw away.

**Cost in model calls:** cases x trials for each version.

## What real production does differently

It also records model id, parameters and scorer version, stores outputs for reading, and tests whether a difference is more than noise (see contamination-check for McNemar).

## Try or break

- Run 1 trial instead of 3 and watch the flaky case flip the story.
- Save a run under an existing name.

## Layout

```
main.go        wiring
  internal/domain/
  internal/repository/
  internal/service/
  internal/demo/
```

Dependencies point inwards: demo -> service -> domain; the repository supplies fixtures behind an interface. There is no transport layer because nothing is served.

**Built from scratch:** harness, comparison rules, file store.

**Borrowed from the standard library:** `crypto/sha256` (content ids), `encoding/json`, `os` (plumbing, not the lesson).

**Reading order:** domain, repository, service, demo.

## Sources

- [MLflow: paired prompt comparison](https://mlflow.org/articles/ab-testing-prompts/)
- [evalix: per-case changes](https://pypi.org/project/evalix/)
