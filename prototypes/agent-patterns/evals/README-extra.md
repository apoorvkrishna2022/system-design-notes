# Additional evaluation patterns

A closer look at ten of the patterns indexed in [README.md](README.md). All run offline with `go run ./agent-patterns/evals/<name>` from `prototypes/`.

| pattern | question it answers | when in the life cycle | model calls | naive eval it beats |
|---|---|---|---|---|
| [groundedness](groundedness/README.md) | is each claim backed by the source? | offline and sampled online | per claim | word overlap of the whole answer with the source is high although 3 of 5 claims are wrong |
| [metamorphic-robustness](metamorphic-robustness/README.md) | is behaviour stable under changes? | before release | per seed x relation | 100% accuracy on the labelled seeds hides 8 broken relations |
| [synthetic-testgen](synthetic-testgen/README.md) | what should I test? | before real traffic | per case | taking the first N combinations never reaches the buggy one |
| [error-analysis](error-analysis/README.md) | what is actually failing? | first, and repeatedly | per failing trace | one quality score looks fine and says nothing about what to fix |
| [shadow-canary](shadow-canary/README.md) | is the new version safe to roll out? | release | per request | offline shadow results look fine; only served users reveal the problem |
| [implicit-feedback](implicit-feedback/README.md) | what do users do with the answers? | production | none | thumbs and acceptance rate pick the worse variant |
| [drift-detection](drift-detection/README.md) | has anything changed? | production | per probe | the mean score is unchanged while the distribution split in two |
| [guardrail-precision-recall](guardrail-precision-recall/README.md) | how good is the filter? | before release and monitored | per input | a keyword filter blocks harmless requests and misses attacks; a balanced test set flatters precision |
| [contamination-check](contamination-check/README.md) | is the benchmark score real? | model selection | 2 per item | a high score comes from memorised answers |
| [eval-harness](eval-harness/README.md) | did this change break something? | every change | cases x trials | the total pass rate rises while a critical case breaks |

## How they fit together

```
before release:  synthetic-testgen -> eval-harness <- error-analysis (what to test)
                 contamination-check (is the score real?)
                 groundedness, metamorphic-robustness, guardrail-precision-recall (scorers)
release:         shadow-canary
after release:   drift-detection, implicit-feedback -> error-analysis -> new cases
```
