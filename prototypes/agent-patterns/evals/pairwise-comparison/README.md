# Pairwise comparison with position swap

Ask the judge which of two answers is better, then ask again with the order swapped. Count a win only if the same system wins both times.

```
cd prototypes
go run ./agent-patterns/evals/pairwise-comparison
go test -race ./agent-patterns/evals/pairwise-comparison/...
```

**The judge is scripted.** By default no model is called: the judge's replies are written in advance or produced by a small rule, so the demo shows control flow and arithmetic, not model intelligence. The `-live` flag (with `ANTHROPIC_API_KEY`) calls a real model and costs money. It has not been run for this prototype, and live results will differ from the text below.

## Control flow

```
pair (old, new)
  call 1: A=new B=old  -> winner as a SYSTEM
  call 2: A=old B=new  -> winner as a SYSTEM
  same -> count it;  different -> tie;  unreadable -> invalid
  -> wins / losses / ties, order consistency, exact sign test
```

## Where the naive eval is fooled

- A/A test (both answers identical): with the new system always shown first it "wins" every pair with a tiny p value. A small p value rules out luck, not judge bias.
- With real differences, the fixed order reports a clear win for the new system although the fixture makes it worse more often than better. Swapping removes the illusion. Random order also removes the bias on average but leaves each verdict noisy.
- Swapping does not remove verbosity bias: padded copies of the same answers win in both orders.

## When to use / not

Use to choose between two prompts or models when "which is better" is easier to judge than an absolute score. It does not say whether either is good enough to ship. Many systems need many pairs.

## Cost in model calls

1 per pair for fixed or random order, 2 per pair swapped.

## Layout

```
pairwise-comparison/
  main.go              flags, then demo.Run
  internal/domain/     types (imports no other layer)
  internal/repository/ the answer pairs
  internal/service/    the mechanism; takes kit.Model
  internal/demo/       fixtures, the scripted judge, the narrated scenarios
```
Dependencies point inward, towards domain. There is no transport layer because this is a command-line demo. The shared `agentkit` (model interface, fake, budget, trace) is in `../../internal/`.

Suggested reading order: `internal/service/compare.go`, `signtest.go`, then `internal/demo/fake.go` to see the planted biases.

## Built from scratch vs standard library

Hand-written: order swapping, tie rules, exact binomial sign test. Standard library: `math.Lgamma`, seeded `math/rand/v2`.

## Real products and papers

- Zheng et al., [Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena](https://arxiv.org/html/2306.05685v4): measures position and verbosity bias; its conservative fix is the swap used here.
- LangSmith has pairwise [annotation queues](https://docs.langchain.com/langsmith/annotation-queues), the human version of this comparison.

## Try and break

- In `fake.go` widen the position bias from a gap of 1 to 2.
- Remove the verbosity bonus and rerun section 4.
- Use 6 pairs instead of 40: how large a lead can still be luck?
