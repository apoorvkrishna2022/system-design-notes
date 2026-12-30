# Graph RAG

Build a knowledge graph, then answer by walking it or summarising its communities.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/graph-rag          # offline
go run ./agent-patterns/memory-and-retrieval/graph-rag -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/graph-rag
```

```
index:  document -> model extracts triples -> names must occur in the text -> graph
local:  entity in question -> neighbourhood (3 hops) -> model
global: communities -> one summary each (map) -> model combines (reduce)
```

- **Use when:** Questions that chain facts, or ask about the corpus as a whole.
- **Avoid when:** Simple lookups; corpora that change often (the index is costly to rebuild).
- **Cost in model calls:** Indexing: 1 per document. Global query: 1 per community + 1. Local query: 1.
- **Failure case shown:** An invented fact ("owned by MegaCorp") is dropped because the name is not in the source. Keyword top-2 misses the middle hop. Label propagation stands in for the paper's community detection (Leiden).
- **Files:** repository.go (graph store), graph.go (neighbourhood, communities), agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Edge et al., From Local to Global (GraphRAG)](https://arxiv.org/abs/2404.16130).
