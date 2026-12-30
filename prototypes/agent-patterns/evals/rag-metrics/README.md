# RAG metrics: context precision, context recall, faithfulness

A retrieval-augmented answerer has two places to fail: retrieval and generation. These three numbers say which one did.

```
go run ./agent-patterns/evals/rag-metrics            # from prototypes/; offline, free
go test -race ./agent-patterns/evals/rag-metrics/...
```

`-live` (with `ANTHROPIC_API_KEY`) swaps in a real model; it costs money and was not run while building this. By default **every model reply is scripted**: the demo shows how the evaluation works, not how capable any model is. The scores are computed by the code from those replies.

## Control flow

```
golden case -> Retriever(top k) -> answerer -> answer -> split into claims
                  |                                      |
                  +-- context precision (gold IDs)       +-- Verifier -> faithfulness
reference claims ----------------------------------------- Verifier -> context recall
```

## When to use it

You change chunking, embeddings, ranking or the answer prompt and need to know which stage got better or worse.

**When not:** there is no retrieval step, or you cannot write relevant-chunk labels and reference answers. Faithfulness alone says nothing about truth: a faithful answer from a stale document is still wrong.

**Cost in model calls:** per case, 1 answerer call plus 2 judge calls (answer claims, reference claims), plus at most 1 retry each. Context precision here uses gold labels and costs nothing.

## The naive eval that gets fooled

Word overlap marks "returns within 60 days" as supported by a "30 days" passage. Faithfulness scores the stale shipping answer 1.00 while context recall scores it 0.00. Keyword counting ranks a keyword-stuffed advert above the right passage; BM25 does not.

**Failure handling:** a judge reply that is not the required JSON, or has the wrong number of verdicts, is retried once and then reported as an error. It is never counted as supported.

## Layout (dependencies point downwards)

```
main.go
internal/demo        data, scripted answerer and judge, narration
internal/service     metrics, verifiers (word overlap, LLM judge), evaluator
internal/retrieval   keyword-count and BM25 behind one Retriever interface
internal/repository  Chunks and Cases interfaces, in-memory
internal/domain      Chunk, Case, Scores
```

Reading order: `service/metrics.go`, `service/verifier.go`, `retrieval/retrieval.go`, `service/evaluator.go`.

**Built from scratch:** BM25, the rank-weighted precision formula, claim splitting, both verifiers.
**Borrowed:** `encoding/json`, `strings`, `slices` and `sync` for plumbing, plus the shared `internal/agentkit` (model interface, scripted fake, tool registry, budget, trace). No third-party modules. There is no HTTP layer, so there is no `transport/` folder.

## Real systems and papers

- Ragas defines [faithfulness](https://docs.ragas.io/en/stable/concepts/metrics/available_metrics/faithfulness/), [context precision](https://docs.ragas.io/en/stable/concepts/metrics/available_metrics/context_precision/) and [context recall](https://docs.ragas.io/en/stable/concepts/metrics/available_metrics/context_recall/); the formulas here follow those pages.
- NVIDIA NeMo documents the same family of [RAG metrics](https://docs.nvidia.com/nemo-platform/documentation/evaluate-models/metrics/rag-metrics).

## Things to try

1. Set `K` to 1 in `demo.Evaluator` and watch precision and recall move.
2. Lower the overlap `Threshold`: the naive verifier gets even more generous.
3. Remove the stale `ship-old` chunk and add a correct one.

## Simplified

Claims are one per sentence (Ragas uses a model to split). The judge's knowledge is a table of which passage states which claim; its verdict still depends on what was actually retrieved.
