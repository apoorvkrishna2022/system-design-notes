# Multi-agent coordination: follow the facts

A researcher, a writer and a checker produce a release note. The evaluator replays the message log and tracks which agent was actually told which fact.

```
researcher --send--> writer --send--> checker --done--> final note
     |                   |               |
     +--------- event log (Runs repository) ---------+
                         |
   evaluator: milestones, repetition, withholding, unverified or wrongly verified,
              ungrounded claims, turn limit
```

## Run

From `prototypes/`:

```
go run ./agent-patterns/evals/multi-agent-coordination
go test -race ./agent-patterns/evals/multi-agent-coordination/...
```

The default run is offline and free. **The model replies are scripted**, so the demo shows how the measurement behaves, not how good any model is. `-live` (with `ANTHROPIC_API_KEY`) swaps in a real model; this has not been run here.

## Where a naive eval is fooled

`clean` and `lucky` produce the same correct note, so an outcome-only eval cannot separate them. The log shows that in `lucky` the writer stated a date nobody gave it, a tool call was repeated and nothing was verified. For failed runs the log says which hand-off broke.

Failure labels follow the MAST taxonomy where one fits. "Ungrounded claim" is our own label. These detectors are simple rules (facts matched as substrings), not the MAST annotator, and cover only some of its 14 modes.

## When to use

Debugging and regression testing any system where agents hand work to each other.

## When not to use

A single agent. Tasks where the needed facts cannot be listed in advance: the detectors need them, so use trace review or a calibrated judge there.

## Cost in model calls

Evaluation costs **0** calls. A clean run takes 7; the looping team takes 12 and is stopped by the turn limit.

## Layout

```
main.go
internal/domain/       task, events, failures
internal/repository/   runs.go (event log)
internal/service/      team.go (turn-passing team), evaluate.go (detectors)
internal/demo/         four scripted teams
```

`main.go` -> `demo` -> `service` -> `repository` -> `domain`. In production the event log is a tracing backend.

Suggested reading order: `domain/domain.go`, `service/team.go`, `service/evaluate.go`, `demo/demo.go`.

**Built from scratch:** command parser, turn scheduler, fact tracking and every detector.
**Borrowed from the standard library:** a mutex around the in-memory log. The model interface, fake, budget and trace come from `../../internal/agentkit`.

## Things to try

- Let the checker send the note back instead of passing it and watch the milestones.
- Lower `MaxTurns` to 6.

## Sources

- MAST, Why Do Multi-Agent LLM Systems Fail? (14 failure modes): https://arxiv.org/abs/2503.13657
- MultiAgentBench (milestone-based KPIs for collaboration): https://arxiv.org/abs/2503.01935
- Survey on Evaluation of LLM-based Agents: https://arxiv.org/abs/2503.16416
