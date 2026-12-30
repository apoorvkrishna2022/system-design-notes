# Memory: recall, update, temporal, abstention, forget

An agent memory is a write path (what to save), a store (what a new fact does to old ones) and a read path. Score each ability separately. Three stores sit behind one interface.

```
sessions --> writer model --> set/forget ops --> Memory store --> retrieve --> reader model
              (precision,                        append-only          |          (answer)
               recall vs gold)                   overwrite      retrieval right?
                                                 versioned      answer right? stale?
```

## Run

From `prototypes/`:

```
go run ./agent-patterns/evals/memory-recall-update
go test -race ./agent-patterns/evals/memory-recall-update/...
```

The default run is offline and free. **The model replies are scripted**, so the demo shows how the measurement behaves, not how good any model is. `-live` (with `ANTHROPIC_API_KEY`) swaps in a real model; this has not been run here.

## Where a naive eval is fooled

Asking only about a fact that never changed scores every store 1/1. Splitting by ability shows append-only serving stale values and ignoring a delete request (3/7), overwrite losing history (6/7) and versioned passing this small set (7/7). Append-only also gets the temporal question right by luck.

Append-only is modelled as returning the oldest matching record, standing in for a similarity search with no notion of time. The scripted reader only repeats what it is given, so differences come from the stores.

## When to use

Any agent that keeps facts between sessions: assistants, support bots, coding agents with notes.

## When not to use

Single-session agents whose whole history fits in the prompt. Seven questions is a teaching set, far too small to compare real systems.

## Cost in model calls

Writer: 1 call per session (4). Reader: 1 call per question per store (21). Total **25**. Retrieval checks cost no calls.

## Layout

```
main.go
internal/domain/       facts, sessions, questions
internal/repository/   store.go (Memory: AppendOnly, Overwrite, Versioned), dataset.go
internal/service/      eval.go (parse ops, write score, ask, accuracy)
internal/demo/         scripted writer and reader
```

`main.go` -> `demo` -> `service` -> `repository` -> `domain`. In production the store is a vector index or database.

Suggested reading order: `domain/domain.go`, `repository/store.go`, `service/eval.go`, `demo/demo.go`.

**Built from scratch:** the three stores, operation parsing, write precision and recall, per-ability accuracy.
**Borrowed from the standard library:** maps and strings only. The model interface, fake, budget and trace come from `../../internal/agentkit`.

## Things to try

- Make the writer miss the `forget` line and see which metric catches it.
- Give `Versioned` timestamps and ask what was true at a date.

## Sources

- LongMemEval (the five abilities used here, plus our own forget check): https://arxiv.org/abs/2410.10813
- Survey on Evaluation of LLM-based Agents: https://arxiv.org/abs/2503.16416
