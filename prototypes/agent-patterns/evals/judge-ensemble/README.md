# Multi-judge ensemble

Ask several judges and combine their votes. It helps only as far as their mistakes differ.

```
cd prototypes
go run ./agent-patterns/evals/judge-ensemble
go test -race ./agent-patterns/evals/judge-ensemble/...
```

**The judge is scripted.** By default no model is called: the judge's replies are written in advance or produced by a small rule, so the demo shows control flow and arithmetic, not model intelligence. The `-live` flag (with `ANTHROPIC_API_KEY`) calls a real model and costs money. It has not been run for this prototype, and live results will differ from the text below.

## Control flow

```
           +-> judge A --+
item ------+-> judge B --+--> votes: defect | clean | abstain
(parallel) +-> judge C --+      |
                       quorum of 2, else escalate
                       majority | any-flag | unanimous
```

## Where the naive eval is fooled

- Three clones give exactly one judge's numbers at three times the price (error correlation 1.00).
- With different blind spots, majority beats every member. Any-flag gains no recall over majority here and adds false alarms. Unanimous is exact on what it decides but escalates many items.
- With one member down, two voters can tie: the panel escalates and does not default to "clean".

The independence of errors is planted in the fixture. Real judges share many mistakes, so expect a much smaller gain and measure the correlation.

## When to use / not

Use when one judge is not accurate enough and you can get genuinely different judges (model family, prompt, evidence). Not when all members are the same model and prompt, or when cost matters more than the gain. Improve the single judge first.

## Cost in model calls

Members x items. Members run concurrently, so latency is that of the slowest.

## Layout

```
judge-ensemble/
  main.go              flags, then demo.Run
  internal/domain/     types (imports no other layer)
  internal/repository/ the labelled items
  internal/service/    the mechanism; takes kit.Model
  internal/demo/       fixtures, the scripted judge, the narrated scenarios
```
Dependencies point inward, towards domain. There is no transport layer because this is a command-line demo. The shared `agentkit` (model interface, fake, budget, trace) is in `../../internal/`.

Suggested reading order: `internal/service/panel.go`, `vote.go`, then `internal/demo/fake.go`.

## Built from scratch vs standard library

Hand-written: concurrent fan-out, voting rules, quorum, phi correlation. Standard library: `sync.WaitGroup`, `encoding/json`.

## Real products and papers

- Verga et al., [Replacing Judges with Juries](https://arxiv.org/abs/2404.18796): a panel of smaller models from different families compared with one large judge.
- Anthropic, [Demystifying evals for AI agents](https://anthropic.com/engineering/demystifying-evals-for-ai-agents): lists multi-judge consensus among model-based graders.

## Try and break

- Give two members the same blind spot.
- Use `Quorum(3, ...)` and count escalations during the outage.
- Add a fourth member: does majority improve, or just tie more?
