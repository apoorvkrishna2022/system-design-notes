# Self-ask

The model decomposes a multi-hop question into explicit follow-up questions, one at a time, in a fixed text format. A search engine, not the model, fills in each intermediate answer.

**The model is a script.** Every reply is written in advance, so this shows control flow, not model intelligence. Checks, tool results, scores and counts are computed by the code.

```bash
cd prototypes
go run ./agent-patterns/reasoning/self-ask           # offline, free, deterministic
go test -race ./agent-patterns/reasoning/self-ask/...
```

`-live` (with `ANTHROPIC_API_KEY` set) uses a real model and costs money. It has not been run.

## Control flow

```
question -> model -> "Follow up: q" --> search -> "Intermediate answer: a" --+
              ^                                                              |
              +------------------------- transcript -------------------------+
              +-> "So the final answer is: ..."   (at most 5 follow-ups)
```

## When to use

Multi-hop factual questions where each hop is one search.

**When not to:** Single-hop questions, or tasks whose steps are actions rather than questions (use ReAct).

**Cost in model calls:** 1 call per follow-up plus 1 (5 in the demo).

## Failure cases shown

The model writes its own "Intermediate answer": everything after the follow-up line is discarded and replaced by the search result. A vague follow-up gets "No result" and is rephrased. Endless follow-ups hit the limit.

## Layout

```
main.go        wiring only
internal/
  repository/  Search interface, keyword lookup (stands for a search engine)
  service/     protocol parser and loop
  demo/        scripted scenarios
  (no domain/: questions and answers are strings)
```

Dependencies point one way: `main -> demo -> service -> repository`. `agentkit` is the shared core (model interface, fake, budget, trace).
No transport layer: this is a command-line demo.

Built from scratch: the control loop, parsers, checks and stores above. Borrowed from the standard library: string, regexp, sorting and concurrency basics, plus the shared `agentkit`.

Suggested reading order: `internal/demo`, then `internal/service`, then what it calls.

## Papers and products

- [Press et al., Measuring and Narrowing the Compositionality Gap](https://arxiv.org/abs/2210.03350)
- [Authors' code, with a search engine demo](https://github.com/ofirpress/self-ask)

## Try to break it

- Remove the truncation in `next` and see the invented answer win.
- Add a second bridge with a similar name to the search data.
