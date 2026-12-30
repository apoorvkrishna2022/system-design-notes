# Perturbation / metamorphic testing

**Where the naive eval is fooled:** 100% accuracy on the labelled seeds hides 8 broken relations.

```
go run ./agent-patterns/evals/metamorphic-robustness      # from prototypes/
go test -race ./agent-patterns/evals/metamorphic-robustness/...
```

Add `-live` with `ANTHROPIC_API_KEY` set to use a real model (costs money; not exercised by the authors, and results will differ). The default replies are scripted, so the demo shows the measurement, not model intelligence.

## Flow

```
seed -> model -> answer A
  |                          relation holds between A and B?
  +-> transform -> model -> answer B      (no label needed)
```

## Concepts

| concept | where (under internal/) |
|---|---|
| invariance and directional tests | service/relations.go `Relations` |
| typo generator | service/relations.go `Typo` |
| runner, invalid answers count as violations | service/runner.go `Run` |

## When to use

- Use it for: labels are scarce, or small input changes must not flip behaviour.
- Not for: many different answers are all correct and you cannot state a relation between them.

**Cost in model calls:** 1 per seed plus 1 per applicable relation (at most seeds x (relations+1)).

## What real production does differently

It generates many more perturbations, repeats calls to separate real violations from sampling noise, and checks that each transform really preserves meaning.

## Try or break

- Add a relation that translates one word to Hindi.
- Write a wrong relation (upper case must raise urgency) and see how it floods the report: relations need review too.

## Layout

```
main.go        wiring
  internal/domain/
  internal/repository/
  internal/service/
  internal/demo/
```

Dependencies point inwards: demo -> service -> domain; the repository supplies fixtures behind an interface. There is no transport layer because nothing is served.

**Built from scratch:** transforms, relation checks, report.

**Borrowed from the standard library:** `strings` (plumbing, not the lesson).

**Reading order:** domain, service/relations.go, service/runner.go, demo.

## Sources

- [CheckList (INV, DIR, MFT tests)](https://arxiv.org/pdf/2005.04118)
- [metamorphic relations for LLMs](https://arxiv.org/abs/2511.02108v1)
