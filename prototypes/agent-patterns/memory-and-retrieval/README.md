# Memory and retrieval patterns

All demos are offline by default with a **scripted model**, so they show control flow, not intelligence.
Run one with `cd prototypes && go run ./agent-patterns/memory-and-retrieval/<name>`.

| Pattern | Idea | Model calls |
|---|---|---|
| [rag](rag/) | Retrieve once, paste into the prompt, answer from it. | 1 call per question, 0 when nothing is retrieved. |
| [agentic-rag](agentic-rag/) | The model decides what to search, how often, and when to stop. | One call per step: the demo's two-hop question takes 4; plain RAG takes 1. |
| [corrective-rag](corrective-rag/) | Grade what was retrieved and fall back when it is bad. | One call per retrieved document plus 1. |
| [self-rag](self-rag/) | Decide whether to retrieve, then critique each candidate answer. | 1 decision, then up to 3 passages x (write + critique) x 2 attempts. |
| [adaptive-rag](adaptive-rag/) | Route each question to no, single-step or multi-step retrieval. | Router + 1 for none or single; up to router + 3 for multi. |
| [graph-rag](graph-rag/) | Build a knowledge graph, then answer by walking it or summarising its communities. | Indexing: 1 per document. Global query: 1 per community + 1. Local query: 1. |
| [hyde](hyde/) | Search with a made-up answer instead of the question. | 1 call per query. |
| [rag-fusion](rag-fusion/) | Search several rewrites of the question and fuse the rankings. | 1 call, plus one search per variant. |
| [contextual-retrieval](contextual-retrieval/) | Prepend a short description of where each chunk comes from, before indexing. | 1 call per chunk at indexing time, none at query time. |
| [hybrid-search-rerank](hybrid-search-rerank/) | Keyword and vector search, fused, then reordered by a model. | 1 rerank call per query. |
| [short-term-window](short-term-window/) | Send only the newest part of the conversation. | No extra calls. |
| [context-compaction](context-compaction/) | Replace old turns with a summary when the history grows. | 1 call per compaction. |
| [semantic-memory](semantic-memory/) | Store facts about the user and reuse them in later sessions. | 1 call per message to extract (often done in the background), 1 to answer. |
| [episodic-memory](episodic-memory/) | Record what happened and recall it for similar tasks. | No calls to recall here; 1 extra reflection call after a failure. |
| [procedural-memory](procedural-memory/) | Save a tool sequence that worked and replay it. | 0 calls on a successful replay; several when planning. |
| [context-offloading](context-offloading/) | Write large tool results to files; keep a short pointer in context. | Often one extra call (the grep); far fewer tokens on every later call. |

## How they relate

- **Improving the search itself:** hybrid-search-rerank, hyde, rag-fusion.
- **Changing what is indexed:** contextual-retrieval, graph-rag.
- **Controlling when and whether to retrieve:** adaptive-rag (before), corrective-rag (after retrieval), self-rag (after generation), agentic-rag (the model drives).
- **Short-term (this conversation):** short-term-window drops, context-compaction condenses, context-offloading moves out and can fetch back.
- **Long-term (across sessions):** semantic = facts, episodic = experiences, procedural = how to do things. In these demos only semantic memory is file-backed; the other two live in memory for one run.

Start with plain RAG (with hybrid search) and add loops only when a measured failure calls for one.

## Layout

```
internal/corpus    document entity and Repository interface (in-memory)
internal/search    hand-written tokenizer, BM25, vector index, rank fusion
internal/history   token estimate and safe trimming units
internal/script    the scripted stand-in model and shared command line
<pattern>/         main.go (wiring and script), agent.go (control flow),
                   repository.go where the pattern owns a store, main_test.go
```

Dependencies point one way: pattern -> group internal/* -> agentkit. Only patterns with their own storage have a repository.go; there are no pass-through layers.

Limits: the vector index is a toy (hashed words, letter trigrams and a small synonym table), token counts are 4-bytes-per-token estimates, and `-live` has not been run. A real model's replies will be less tidy than the scripted ones.
