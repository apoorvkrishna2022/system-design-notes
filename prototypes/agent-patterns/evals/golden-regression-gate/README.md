# Golden dataset and regression gate

A small hand-labelled set, an accepted baseline on disk, and a rule for whether a changed prompt may ship. Like a test suite in CI.

```
go run ./agent-patterns/evals/golden-regression-gate          # from prototypes/, offline and free
go run ./agent-patterns/evals/golden-regression-gate -live    # real API: needs ANTHROPIC_API_KEY, costs money
```

The default model is a **scripted fake**: its replies are written in advance, so the run shows how the eval works, not how good a model is. `-live` has not been run.

## Control flow

```
golden set (content-hashed) -> run candidate prompt -> compare case by case with baseline
   critical case fails | too many broken | average down | other dataset -> BLOCK
   otherwise -> save as new baseline
```

## Where the naive eval is fooled
Prompt v2 raises the average, so "average did not drop" ships it, while it now files an account-takeover report as a bug. v3 passes the gate.

## When to use / when not
- Use: every change to a prompt, model or tool that already works.
- Not: exploring a new ability where almost everything still fails; track that as a capability eval.

## Cost in model calls
Examples x prompt versions: 8 x 3 = 24 in the demo.

## Real products and papers
- [Anthropic, Demystifying evals for AI agents](https://anthropic.com/engineering/demystifying-evals-for-ai-agents): regression evals should pass nearly 100%; a drop signals breakage.
- [promptfoo assertions](https://promptfoo.dev/docs/configuration/expected-outputs/): thresholds over groups of checks.

## Layout
```
main.go                 wiring
internal/domain/        values, no imports from other layers
internal/repository/    dataset or result store behind an interface
internal/service/       the eval logic; tests sit here
internal/demo/          the narrated run and the fake's script
```
Dependencies point inward: `main -> demo -> service -> repository -> domain`. There is no transport layer because there is no server.

Reading order: `domain` -> `repository` -> `service/gate.go` -> `demo`.

## Built from scratch vs borrowed
- Built: the gate, dataset versioning, atomic baseline file.
- Borrowed: `crypto/sha256` for the content hash, `os` for the file. The shared `agentkit` core supplies the model interface, fake, budget and trace.

## Try or break
- Edit one example's label: the old baseline is now refused.
- Real outputs vary between runs. Combine this with `repeated-trials` before blocking on a single flipped case.
