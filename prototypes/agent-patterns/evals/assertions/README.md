# Exact, regex and schema assertions

The cheapest graders: compare the reply with a string, a pattern or a JSON contract. Modelled on the deterministic assertions that eval runners offer.

```
go run ./agent-patterns/evals/assertions          # from prototypes/, offline and free
go run ./agent-patterns/evals/assertions -live    # real API: needs ANTHROPIC_API_KEY, costs money
```

The default model is a **scripted fake**: its replies are written in advance, so the run shows how the eval works, not how good a model is. `-live` has not been run.

## Control flow

```
case -> model -> reply --+--> naive check   (contains / unanchored / "looks like JSON")
                         +--> strict check  (normalised equality / anchored / schema)
                                              -> compare verdicts
```

## Where the naive eval is fooled
`contains("no")` passes "I do not know"; an unanchored regex passes a reply that refuses but quotes an example id; "looks like JSON" passes `"total": "12.50"` where a number is required. The demo prints both scores.

## When to use / when not
- Use: the output has one right form: labels, ids, structured extraction.
- Not: many phrasings are correct; you will reject good replies (false negatives).

## Cost in model calls
One per case for the model under test. Grading is free.

## Real products and papers
- [promptfoo deterministic assertions](https://promptfoo.dev/docs/configuration/expected-outputs/deterministic): `regex`, `is-json` with optional schema.
- [Anthropic, Demystifying evals for AI agents](https://anthropic.com/engineering/demystifying-evals-for-ai-agents): code-based graders are fast, cheap and reproducible, but brittle to valid variations.

## Layout
```
main.go                 wiring
internal/domain/        values, no imports from other layers
internal/repository/    dataset or result store behind an interface
internal/service/       the eval logic; tests sit here
internal/demo/          the narrated run and the fake's script
```
Dependencies point inward: `main -> demo -> service -> repository -> domain`. There is no transport layer because there is no server.

Reading order: `domain` -> `repository` -> `service/graders.go` -> `service/runner.go` -> `demo`.

## Built from scratch vs borrowed
- Built: the three graders and the reply normalisation.
- Borrowed: `regexp`, `encoding/json`; schema checking is `agentkit.Schema`, a hand-written subset of JSON Schema. The shared `agentkit` core supplies the model interface, fake, budget and trace.

## Try or break
- Remove the `\A...\z` anchors in `Strict` and watch the ticket case pass.
- Make the fake answer `The capital is Paris.`: is rejecting it right? Decide whether to fix the prompt or the grader.
