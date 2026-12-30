# Human review queue

Route the replies a judge cannot be trusted on to people, and keep their answers as golden data.

```
cd prototypes
go run ./agent-patterns/evals/human-review-queue
go test -race ./agent-patterns/evals/human-review-queue/...
```

**The judge is scripted.** By default no model is called: the judge's replies are written in advance or produced by a small rule, so the demo shows control flow and arithmetic, not model intelligence. The `-live` flag (with `ANTHROPIC_API_KEY`) calls a real model and costs money. It has not been run for this prototype, and live results will differ from the text below.

## Control flow

```
reply -> judge x3 -> router: high risk (p=1) | samples disagree (p=1)
                             | flagged (p=1)   | clean: audit with p=0.10
      -> priority heap -> lease (10 min, token) -> reviewer(s)
      -> disagreement? adjudicator -> golden.jsonl
      -> estimated defects = sum over reviewed defects of 1/p
```

## Where the naive eval is fooled

- Reviewing only what the judge flags or wavers on misses every confident false pass, here two thirds of all defects.
- A random audit makes them visible. Weighting each audited defect by 1/0.10 estimates the total; the estimate is noisy.
- A reviewer who walks away does not strand a task: the lease expires and the late answer is refused. After three expiries the task is dead-lettered.

## When to use / not

Use for high-stakes outputs, to get labels for calibrating judges, and to watch production quality. Not as a gate on every request at high volume, and not without a written labelling guide: the demo's disagreements come from one reviewer applying a different standard.

## Cost in model calls

3 judge calls per reply (disagreement between samples is the signal). The scarce cost is human labels, which the demo counts.

## Layout

```
human-review-queue/
  main.go              flags, then demo.Run
  internal/domain/     types (imports no other layer)
  internal/repository/ lease queue and file-backed golden set
  internal/pqueue/     hand-written binary heap used by the queue
  internal/service/    the mechanism; takes kit.Model and repository interfaces
  internal/demo/       fixtures, the scripted judge, the narrated scenarios
```
Dependencies point inward, towards domain. There is no transport layer because this is a command-line demo. The shared `agentkit` (model interface, fake, budget, trace) is in `../../internal/`.

Suggested reading order: `internal/pqueue/heap.go`, `internal/repository/queue.go`, `golden.go`, `internal/service/router.go`, `review.go`, then the demo.

## Built from scratch vs standard library

Hand-written: binary heap (not `container/heap`), leases with fencing tokens and lazy expiry, append-only JSON Lines store that tolerates a torn last line, audit sampling and the inverse-probability (Horvitz-Thompson) estimate. Standard library: `sync`, `os`, `encoding/json`. The queue is in memory and is lost on restart; only labels are written to disk (a temp dir the demo removes).

## Real products and papers

- LangSmith [annotation queues](https://docs.langchain.com/langsmith/annotation-queues): reservations, a set number of reviewers per run, rubrics, adding to a dataset.
- Langfuse [annotation queues](https://langfuse.com/docs/evaluation/evaluation-methods/annotation-queues).
- Anthropic, [Demystifying evals for AI agents](https://anthropic.com/engineering/demystifying-evals-for-ai-agents): human review to calibrate LLM graders, and reading transcripts.

## Try and break

- Set the audit rate to 0.01 and to 0.5: compare labels spent with the estimate.
- Make the judge unsure about the subtle error and watch the queue change.
- Remove the reviewer check in `Lease` so one person can give both opinions.
