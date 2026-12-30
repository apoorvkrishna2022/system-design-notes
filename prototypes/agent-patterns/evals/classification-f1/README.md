# Eval: precision, recall, F1 and the confusion matrix

For tasks with a fixed label set (routing, intent, moderation). Each class gets precision, recall and F1; macro, micro and weighted averages answer different questions.

**The classifier replies are scripted by fixed rules.** No model is called and there is no `-live` flag: these metrics score stored outputs, so the demo shows how the measurement behaves, not how good any model is.

```
cd prototypes
go run ./agent-patterns/evals/classification-f1
go test -race ./agent-patterns/evals/classification-f1/...
```

## Flow

```
reply (untrusted) -> parse to a known label or "(invalid)" -> confusion matrix [truth][predicted] -> per-class TP/FP/FN -> macro | micro | weighted
```

## Where the naive eval is fooled

On 90/8/2 imbalanced tickets, "always billing" has higher accuracy (and micro F1) than a classifier that catches every security ticket. Macro F1 orders them correctly. Unparseable replies are kept in their own column so they count against recall instead of vanishing.

## Use it when / not when

- Use: labels are discrete and you know the gold answer; class imbalance matters.
- Avoid: free-text answers; a single averaged number when one class (security) has a much higher cost, so read that class's recall directly. Tiny classes (support 2 here) give very noisy figures.

## Cost in model calls

One call per example to produce replies; scoring is free.

## Structure

```
main.go                  wiring: repository -> demo
internal/domain/         value types, no imports from other layers
internal/repository/     interface Tickets + in-memory fixtures (production: a versioned dataset store)
internal/service/        the metric, hand-written
internal/demo/           narrated scenarios, reads data only through the interface
```

Dependencies point inward: demo -> service, repository -> domain. The service functions take plain domain values, so they need no repository. There is no transport layer because nothing serves requests.

Reading order: `repository.go`, `service/metric.go`, `demo.go`.

Built from scratch: label parsing, confusion matrix, all averages. Borrowed from the standard library: `strings`.

## Real use

- [scikit-learn metrics guide](https://scikit-learn.org/stable/modules/model_evaluation.html): same rows-are-truth convention and macro/micro definitions; its confusion matrix example is a test here.
- [precision_recall_fscore_support](https://scikit-learn.org/stable/modules/generated/sklearn.metrics.precision_recall_fscore_support.html): 0/0 handling is configurable there; here it is always 0.

Note: micro precision differs from accuracy (which equals micro recall) here only because invalid replies are not a class: they are false negatives with no matching false positive.

## Try or break

- Make `lazy` answer `security` and compare macro F1.
- Delete the invalid column handling and see which number improves unfairly.
