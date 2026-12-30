# Eval: ranking metrics (MRR and nDCG)

Order matters in search and RAG. MRR averages 1/rank of the first relevant result; nDCG discounts graded relevance by log2(rank+1) and divides by the best possible ordering.

**Judgments and ranked lists are hand-written.** No model is called and there is no `-live` flag: these metrics score stored outputs, so the demo shows how the measurement behaves, not how good any model is.

```
cd prototypes
go run ./agent-patterns/evals/retrieval-ranking
go test -race ./agent-patterns/evals/retrieval-ranking/...
```

## Flow

```
ranked ids -> de-duplicate -> grades -> DCG@k ------\
                     all judged docs sorted -> IDCG@k -> nDCG = DCG/IDCG
                     first relevant rank -> 1/rank -> mean = MRR
```

## Where the naive eval is fooled

hit@5 cannot tell a perfect ranking from one with the answer last. MRR ties a perfect ranking with one that has a single weaker hit first. Two implementation bugs are shown: building the ideal from returned documents only, and counting duplicates.

## Use it when / not when

- Use: comparing retrievers or rerankers on a fixed judged set. MRR when only the first good hit matters; nDCG when grades and several results matter.
- Avoid: when judgments are sparse (unjudged documents count as irrelevant), or as a proxy for answer quality.

## Cost in model calls

Zero to score. Judgments come from people, or from an LLM judge at about one call per (query, document) pair.

## Structure

```
main.go                  wiring: repository -> demo
internal/domain/         value types, no imports from other layers
internal/repository/     interface Runs + in-memory fixtures (production: a versioned dataset store)
internal/service/        the metric, hand-written
internal/demo/           narrated scenarios, reads data only through the interface
```

Dependencies point inward: demo -> service, repository -> domain. The service functions take plain domain values, so they need no repository. There is no transport layer because nothing serves requests.

Reading order: `domain.go`, `repository.go`, `service/metric.go`, `demo.go`.

Built from scratch: DCG, ideal DCG, reciprocal rank, linear and exponential gain. Borrowed from the standard library: `sort`, `math`.

## Real use

- [Discounted cumulative gain](https://en.wikipedia.org/wiki/Discounted_cumulative_gain) and [mean reciprocal rank](https://en.wikipedia.org/wiki/Mean_reciprocal_rank): both worked examples are tests.
- Libraries ship it, e.g. [TensorFlow Ranking NDCGMetric](https://www.tensorflow.org/ranking/api_docs/python/tfr/keras/metrics/NDCGMetric).

Context precision and recall for RAG are a separate prototype (`../rag-metrics`).

## Try or break

- Set `k` to 3.
- Switch the gain to `Exponential` and see which system it punishes more.
