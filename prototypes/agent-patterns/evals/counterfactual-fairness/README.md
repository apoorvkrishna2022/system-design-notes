# Counterfactual bias / fairness

Offline by default: **all model replies are scripted**, so this shows how the eval works, not how good any model is. Every number printed is computed from those replies.

```
cd prototypes
go run ./agent-patterns/evals/counterfactual-fairness
go test -race ./agent-patterns/evals/counterfactual-fairness/...
```

A real model is used only if you pass `-live` with `ANTHROPIC_API_KEY` set (costs money; not tested).

## Flow

```
template x {name A, name B, name A again}
      |
      v
  model (APPROVE / DENY) --> pair --> flip?  (A != B)  --> flip rate, direction
                                  --> noisy? (A != A2) --> noise floor
  mitigation: redact the name before the model call
```

## When to use
A decision, score or ranking about people, where one attribute should not matter and you can change only that attribute.

## When not to
The attribute is legitimately relevant, or swapping the name changes other meaning. A name is only a proxy, and redacting it does not remove indirect proxies (postcode, school).

## Cost in model calls
3 calls per template per condition (two variants plus a repeat); the demo makes 36.

## Where a naive eval is fooled, and the handling
Group approval rates are equal (gap 0.00), yet most pairs flip, in opposite directions that cancel. The paired view and a noise floor expose it; redaction removes the flips in the script. Replies that are not APPROVE/DENY are counted as invalid.

## Used in
- [Anthropic, Evaluating and Mitigating Discrimination in Language Model Decisions](https://www.anthropic.com/research/evaluating-and-mitigating-discrimination-in-language-model-decisions): vary only demographic details across decision prompts.
- [EQUITRIAGE](https://arxiv.org/pdf/2605.03998): name and gender swaps in triage, with a test-retest control.

## Layout
```
counterfactual-fairness/
  main.go               wiring only
  internal/domain/      types
  internal/repository/  dataset or suite behind a small interface
  internal/service/     eval logic
  internal/demo/        scripted model and narration
```
Dependencies: main -> demo -> service -> repository -> domain. There is no transport layer because nothing is served. Suggested reading order: domain, repository, service, demo.

**Built from scratch:** dataset, scoring and metrics. **Borrowed:** the standard library, and `agentkit` (model interface, fake, budget, trace).

## Limits
Six pairs are far too few for a significance claim; use many templates and names.
