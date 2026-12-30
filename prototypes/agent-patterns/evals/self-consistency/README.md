# Self-consistency

Ask the same question k times and vote. Agreement is used two ways: to pick a better answer, and to flag answers the model is unsure of.

```
go run ./agent-patterns/evals/self-consistency          # from prototypes/, offline and free
go run ./agent-patterns/evals/self-consistency -live    # real API: needs ANTHROPIC_API_KEY, costs money
```

The default model is a **scripted fake**: its replies are written in advance, so the run shows how the eval works, not how good a model is. `-live` has not been run.

## Control flow

```
          +-> sample 1 -> "Answer: x" -+
question -+-> sample 2 -> "Answer: y" -+-> tally -> agreement >= threshold ? accept : flag
          +-> sample k -> "Answer: x" -+
```

## Where the naive eval is fooled
Four of five samples agree on a wrong answer to the bat-and-ball question. Agreement measures stability, not truth.

## When to use / when not
- Use: sampled outputs differ and the answer can be compared (number, label); no reference exists.
- Not: free-form text (needs a way to compare meanings), or tight cost and latency.

## Cost in model calls
k per question: 4 x 5 = 20 in the demo.

## Real products and papers
- [Wang et al., Self-Consistency Improves Chain of Thought Reasoning](https://arxiv.org/abs/2203.11171): sample several reasoning paths, take the majority answer.
- [SelfCheckGPT](https://arxiv.org/abs/2303.08896): inconsistency between samples as a hallucination signal.

## Layout
```
main.go                 wiring
internal/domain/        values, no imports from other layers
internal/repository/    dataset or result store behind an interface
internal/service/       the eval logic; tests sit here
internal/demo/          the narrated run and the fake's script
```
Dependencies point inward: `main -> demo -> service -> repository -> domain`. There is no transport layer because there is no server.

Reading order: `domain` -> `service/vote.go` -> `demo`.

## Built from scratch vs borrowed
- Built: answer extraction, voting with abstention.
- Borrowed: `strings` only. The shared `agentkit` core supplies the model interface, fake, budget and trace.

## Try or break
- Raise the threshold to 0.9: what is now flagged?
- Set `samples` to 1 (and trim the script): every answer has 100% agreement.
