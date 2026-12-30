# Self-correction: does reflection actually help?

A paired experiment: every arm starts from the same first answers, then differs only in what it is told before revising. The task is sorting, so truth is computable and a cheap, partial checker exists.

```
same first answer
   |-- no revision
   |-- intrinsic    "review your answer"              (no new information)
   |-- external     checker: sorted? right length?    (no gold answer, partial)
   +-- oracle gated "wrong" only if the gold says so  (cheats)
count wrong->right and right->wrong --> exact McNemar test
```

## Run

From `prototypes/`:

```
go run ./agent-patterns/evals/self-correction
go test -race ./agent-patterns/evals/self-correction/...
```

The default run is offline and free. **The model replies are scripted**, so the demo shows how the measurement behaves, not how good any model is. `-live` (with `ANTHROPIC_API_KEY`) swaps in a real model; this has not been run here.

## Where a naive eval is fooled

The oracle arm looks like pure gain (fixed 2, broke 0) because the gold answer stops it from ever revising a right answer. The intrinsic arm uses the same scripted second answers and breaks as many as it fixes. Counting only how many wrong answers got fixed hides the same damage.

The external checker cannot see a changed number in a sorted list, so one error survives.

**The flips are authored in `demo/demo.go`.** The numbers are not evidence about any model. What the code demonstrates is the experiment design. With `-live`, a current model will probably sort these lists correctly, leaving nothing to fix: use harder problems.

## When to use

Before adding a reflection or critic step to an agent, to see whether it pays for its extra calls.

## When not to use

When there is no way to tell right from wrong. With 12 problems nothing is significant (see the p column); use hundreds.

## Cost in model calls

Over 12 problems: baseline 12, intrinsic 24, external 15, oracle 18, plus a few for the walkthrough. At most 1 + 2 revisions per problem.

## Layout

```
main.go
internal/domain/    problem, feedback kinds, outcome
internal/service/   experiment.go (arms, checker, transitions, McNemar)
internal/demo/      problems and the scripted solver
```

`main.go` -> `demo` -> `service` -> `domain`. There is no repository layer: nothing is stored.

Suggested reading order: `domain/domain.go`, `service/experiment.go`, `demo/demo.go`.

**Built from scratch:** answer parser, checker, paired transition counts, exact McNemar test.
**Borrowed from the standard library:** `math.Pow` and `slices`. The model interface, fake, budget and trace come from `../../internal/agentkit`.

## Things to try

- Make `Check` compare the multiset too and watch the external arm reach 12/12.
- Raise `MaxRevisions` for the intrinsic arm.

## Sources

- Large Language Models Cannot Self-Correct Reasoning Yet: https://arxiv.org/abs/2310.01798
- When Can LLMs Actually Correct Their Own Mistakes? (survey): https://arxiv.org/abs/2406.01297
- Reflexion (reflection driven by task feedback): https://arxiv.org/abs/2303.11366
- Survey on Evaluation of LLM-based Agents: https://arxiv.org/abs/2503.16416
