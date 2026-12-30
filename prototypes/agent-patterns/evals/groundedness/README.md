# Groundedness / hallucination detection

**Where the naive eval is fooled:** word overlap of the whole answer with the source is high although 3 of 5 claims are wrong.

```
go run ./agent-patterns/evals/groundedness      # from prototypes/
go test -race ./agent-patterns/evals/groundedness/...
```

Add `-live` with `ANTHROPIC_API_KEY` set to use a real model (costs money; not exercised by the authors, and results will differ). The default replies are scripted, so the demo shows the measurement, not model intelligence.

## Flow

```
answer -> claims -> +-- lexical rules (overlap, numbers, negation) --+-> verdict per claim -> send / regenerate / block
                    +-- model judge -> quote really in source? -----+-> precision and recall against human labels
```

## Concepts

| concept | where (under internal/) |
|---|---|
| claim-level checking | service/lexical.go `Lexical` |
| untrusted judge output, quote verification, fail closed | service/judge.go `Judge` |
| detector precision/recall | service/judge.go `Score` |
| acting on the result | service/judge.go `Action` |

## When to use

- Use it for: answers must be backed by given text (RAG, summaries, support bots).
- Not for: there is no source text to check against (open chat, creative writing).

**Cost in model calls:** one judge call per claim; lexical rules are free.

## What real production does differently

It splits answers into claims with a model, uses an NLI model or LLM judge, and samples online because of cost. A verified quote proves the sentence exists, not that it entails the claim.

## Try or break

- Make the judge quote a real but irrelevant sentence: the quote check passes. What would catch it?
- Add a claim "The Basic plan costs 10 dollars per year" and see which detector notices.

## Layout

```
main.go        wiring
  internal/domain/
  internal/repository/
  internal/service/
  internal/demo/
```

Dependencies point inwards: demo -> service -> domain; the repository supplies fixtures behind an interface. There is no transport layer because nothing is served.

**Built from scratch:** sentence split, word overlap, number and negation checks, precision/recall.

**Borrowed from the standard library:** `encoding/json`, `strings` (plumbing, not the lesson).

**Reading order:** domain, repository, service/lexical.go, service/judge.go, demo.

## Sources

- [FactSelfCheck: fact-level detection](https://arxiv.org/html/2503.17229v3)
- [claim-level scoring compared](https://arxiv.org/html/2602.17431)
- [survey of fact-checking LLM output](https://arxiv.org/html/2403.04696v2)
