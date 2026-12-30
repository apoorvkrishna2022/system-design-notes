# Hybrid search with rerank

Keyword and vector search, fused, then reordered by a model.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/hybrid-search-rerank          # offline
go run ./agent-patterns/memory-and-retrieval/hybrid-search-rerank -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/hybrid-search-rerank
```

```
query -> BM25 -----+
                   +-> rank fusion -> top 5 -> model reranks -> final order
query -> vectors --+
```

- **Use when:** Queries mix exact codes and paraphrases.
- **Avoid when:** Tiny corpora; no budget for a rerank call.
- **Cost in model calls:** 1 rerank call per query.
- **Failure case shown:** BM25 returns nothing for paraphrases. Made-up ids from the reranker are ignored. The top-1 table is computed on 6 hand-labelled queries over 8 documents: an illustration, not a benchmark. The rerank win comes from a scripted judgement. BM25 and cosine search are hand-written in ../internal/search.
- **Files:** agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Azure AI Search: hybrid ranking with BM25 and RRF](https://learn.microsoft.com/en-us/azure/search/hybrid-search-ranking).
