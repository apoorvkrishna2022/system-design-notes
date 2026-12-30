# Judge calibration against human labels

A judge is a classifier. Measure it against human labels, on data its prompt was not built from.

```
cd prototypes
go run ./agent-patterns/evals/judge-calibration
go test -race ./agent-patterns/evals/judge-calibration/...
```

**The judge is scripted.** By default no model is called: the judge's replies are written in advance or produced by a small rule, so the demo shows control flow and arithmetic, not model intelligence. The `-live` flag (with `ANTHROPIC_API_KEY`) calls a real model and costs money. It has not been run for this prototype, and live results will differ from the text below.

## Control flow

```
human labels --stratified split--> train (few-shot) | dev (iterate) | test (once)
   judge v1, v2, v3 -> confusion matrix on dev -> pick by kappa
                       read disagreements, fix the prompt
   frozen judge -> test: precision, recall, TNR, F1, kappa, Wilson intervals
                -> unlabelled traffic: rate = (flagged - FPR) / (TPR - FPR)
```

## Where the naive eval is fooled

- A judge that never flags anything has 90% accuracy, zero recall and zero kappa.
- v2 catches more defects than v1 but raises many false alarms; reading only recall would hide that.
- The chosen prompt scores lower on test than on dev.
- The raw flag rate on new traffic understates the defect rate and the correction moves it back. It assumes traffic errs like the test set. It looks exact here because the synthetic traffic comes from the same generator; do not expect that in real life.

## When to use / not

Use whenever a judge's score will drive a decision, and again when the judge model, prompt or product changes. Unnecessary if a code check answers the question exactly. With few failures in the test set the intervals are too wide to conclude much.

## Cost in model calls

(judge versions x dev size) + test size + production sample, plus one more dev pass to list disagreements. `-live` shrinks the data.

## Layout

```
judge-calibration/
  main.go              flags, then demo.Run
  internal/domain/     types (imports no other layer)
  internal/repository/ labelled examples and the stratified split
  internal/service/    the mechanism; takes kit.Model
  internal/demo/       fixtures, the scripted judge, the narrated scenarios
```
Dependencies point inward, towards domain. There is no transport layer because this is a command-line demo. The shared `agentkit` (model interface, fake, budget, trace) is in `../../internal/`.

Suggested reading order: `internal/service/metrics.go`, `judge.go`, `internal/repository/repository.go`, then the demo.

## Built from scratch vs standard library

Hand-written: confusion matrix, all metrics, Cohen's kappa, Wilson interval, Rogan-Gladen correction, stratified split. Standard library: `math`, `math/rand/v2`.

## Real products and papers

- Hamel Husain, [Using LLM-as-a-Judge](https://hamel.dev/blog/posts/llm-judge/): train/dev/test split for judges, and true positive and true negative rates in place of raw agreement.
- [Why Cohen's Kappa should be avoided as performance measure in classification](https://www.ncbi.nlm.nih.gov/pmc/articles/PMC6762152/): kappa has its own problems with imbalanced classes, so read it next to TPR and TNR.
- [A paper on judge error rates](https://arxiv.org/pdf/2510.11822.pdf) reports high true positive but low true negative rates (its "positive" is a valid output, the reverse of this demo).

## Try and break

- Make 1 in 2 replies defective and compare accuracy with kappa.
- Put test items into the few-shot examples and see which test fails.
- Shrink the data to 100 and read the intervals.
