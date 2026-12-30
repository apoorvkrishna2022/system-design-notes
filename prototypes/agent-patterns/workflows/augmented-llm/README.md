# Augmented LLM (retrieval, tools, memory)

The building block of every other pattern: one model that can search, act through tools, and remember.

```
            memory (code reads it) --> system prompt
                                           |
question ------------------------------> MODEL <---> search_docs --> index
                                           |   <---> remember ----> guard --> memory file
                                         answer
```

## Run (from `prototypes/`)

```sh
go run ./agent-patterns/workflows/augmented-llm
go test -race ./agent-patterns/workflows/augmented-llm/...
# real model, costs money, needs ANTHROPIC_API_KEY:  add -live
```

**The default replies are scripted.** The demo shows control flow, not model intelligence.
With `-live` a real model may not make the scripted mistakes, so the failure cases may not appear.

## What the demo shows

1. A bad argument name comes back as an error and is corrected on the next call.
2. A second conversation sees the saved note, because memory is a file, not model state.
3. A retrieved forum post tells the model to save a sales slogan. Unguarded, it persists.
4. With the provenance guard, only words the user actually wrote can be saved.

## When to use

The answer depends on private or fresh data, or on earlier conversations.

**Not when:** a plain prompt already has all it needs. Every tool and note adds tokens and attack surface.

## Cost in model calls

At least 1; each tool round adds 1 (the demo uses 2 to 4). Capped at 5 per question.

## Where it is used

- [Anthropic: Building effective agents](https://www.anthropic.com/engineering/building-effective-agents) calls this the basic building block.
- [Retrieval-Augmented Generation, Lewis et al.](https://arxiv.org/abs/2005.11401) pairs a generator with a retriever over Wikipedia.

## Code, in reading order

```
internal/repository/docs.go    Documents: a hand-written inverted index
internal/repository/memory.go  Memory: file-backed notes per user
internal/service/assistant.go  the tool loop and the memory guard
internal/demo/demo.go          scenarios
```

Dependencies point inwards: `main -> demo -> service -> repository/domain`. Written here: the pattern itself and everything in the tree above. From the standard library: `os`, `encoding/json`, `math.Log`. The model client, tool registry, budget and trace come from `agent-patterns/internal/agentkit`.

## Try or break

- The guard is crude: it rejects paraphrases, and it would pass a slogan the user pasted in. How would you do better (ask the user to confirm)?
- Make `Search` return everything and watch the token count.
