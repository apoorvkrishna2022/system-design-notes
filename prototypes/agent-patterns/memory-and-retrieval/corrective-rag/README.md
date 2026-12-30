# Corrective RAG (CRAG)

Grade what was retrieved and fall back when it is bad.

The default run uses a **scripted model**: its replies come from fixed rules written for this demo. It shows control flow, not model intelligence.

```
cd prototypes
go run ./agent-patterns/memory-and-retrieval/corrective-rag          # offline
go run ./agent-patterns/memory-and-retrieval/corrective-rag -live    # real API: needs ANTHROPIC_API_KEY, costs money, not tested
go test ./agent-patterns/memory-and-retrieval/corrective-rag
```

```
local top-3 -> grade each
   any "yes"          -> CORRECT:   use local
   only "partial"     -> AMBIGUOUS: local + web
   all "no" / nothing -> INCORRECT: web
                      -> keep on-topic sentences -> model
```

- **Use when:** The local corpus has gaps and a second source exists.
- **Avoid when:** No fallback source, or grading each document costs too much.
- **Cost in model calls:** One call per retrieved document plus 1.
- **Failure case shown:** A grader that answers in prose counts as "partial". Web text is untrusted. Here "web search" is an in-process repository, and the paper's trained evaluator is a prompted call.
- **Files:** agent.go (control flow), main.go (scripted model and wiring), main_test.go.
- **Papers and products:** [Yan et al., Corrective RAG](https://arxiv.org/abs/2401.15884); [authors' code](https://github.com/HuskyInSalt/CRAG).
