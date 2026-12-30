# Code-based checks

When correctness can be computed, compute it. An invoice is graded against the order and catalogue the program already holds: completeness, nothing invented, prices and total.

```
go run ./agent-patterns/evals/code-based-checks          # from prototypes/, offline and free
go run ./agent-patterns/evals/code-based-checks -live    # real API: needs ANTHROPIC_API_KEY, costs money
```

The default model is a **scripted fake**: its replies are written in advance, so the run shows how the eval works, not how good a model is. `-live` has not been run.

## Control flow

```
order (ground truth) --+
                       v
model -> invoice -> schema gate -> independent checks -> report (all must pass)
```

## Where the naive eval is fooled
A format-only grader passes all three invoices; the property checks pass one. Recomputing the total from the catalogue, not from the model's own lines, matters because wrong lines and a wrong total can agree.

The checks are only as strong as what they look at. Studies of SWE-bench found that patches passing its tests can still be wrong.

## When to use / when not
- Use: you can state properties of a right answer: sums, constraints, tests, database state.
- Not: quality is a matter of taste (tone, helpfulness); use a judge or a person.

## Cost in model calls
One per order. Grading is free.

## Real products and papers
- [Are "Solved Issues" in SWE-bench Really Solved Correctly?](https://arxiv.org/abs/2503.15223) and [UTBoost](https://arxiv.org/html/2506.09289v1): weak tests let wrong patches pass.
- [Anthropic, Demystifying evals for AI agents](https://anthropic.com/engineering/demystifying-evals-for-ai-agents).

## Layout
```
main.go                 wiring
internal/domain/        values, no imports from other layers
internal/repository/    dataset or result store behind an interface
internal/service/       the eval logic; tests sit here
internal/demo/          the narrated run and the fake's script
```
Dependencies point inward: `main -> demo -> service -> repository -> domain`. There is no transport layer because there is no server.

Reading order: `domain` -> `repository` -> `service/checks.go` -> `service/runner.go` -> `demo`.

## Built from scratch vs borrowed
- Built: the checks and the report.
- Borrowed: `encoding/json`; `agentkit.Schema` for the format gate. The shared `agentkit` core supplies the model interface, fake, budget and trace.

## Try or break
- Delete the `arithmetic` check: which bad invoice now passes?
- Add a check that no SKU appears on two lines, and see that the split-line test disagrees. Which behaviour do you want?
