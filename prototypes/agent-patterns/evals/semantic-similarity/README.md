# Semantic similarity (hand-written)

Score how close a reply is to a reference answer, with three word and character overlap metrics, then calibrate the threshold against human labels.

```
go run ./agent-patterns/evals/semantic-similarity          # from prototypes/, offline and free
go run ./agent-patterns/evals/semantic-similarity -live    # real API: needs ANTHROPIC_API_KEY, costs money
```

The default model is a **scripted fake**: its replies are written in advance, so the run shows how the eval works, not how good a model is. `-live` has not been run.

## Control flow

```
labelled pairs -> metric -> sweep thresholds -> accuracy / precision / recall
model reply + reference -> guard (negation, numbers) -> metric >= threshold?
```

## Where the naive eval is fooled
"Refunds are not allowed" scores close to "Refunds are allowed", and "Alice manages Bob" equals "Bob manages Alice" for a bag of words. Correct paraphrases score near zero. The guard fixes negation and numbers only, by crude rules; it also rejects a correct paraphrase that uses "not". The thresholds are chosen on the same pairs they are measured on, so the accuracies are optimistic.

These are lexical metrics, not embeddings. Embeddings handle paraphrase far better, but negation remains a documented weakness of many sentence encoders.

## When to use / when not
- Use: a cheap, rough filter, or ranking replies for a person to look at.
- Not: judging facts. Use it to route, not to decide.

## Cost in model calls
One per question. Metrics are free. (With a real embedding model, each text would also cost an embedding call.)

## Real products and papers
- [HEROS: the blind spot of sentence encoder evaluation](https://arxiv.org/pdf/2306.05083): most unsupervised sentence encoders studied are insensitive to negation.

## Layout
```
main.go                 wiring
internal/domain/        values, no imports from other layers
internal/repository/    dataset or result store behind an interface
internal/service/       the eval logic; tests sit here
internal/demo/          the narrated run and the fake's script
```
Dependencies point inward: `main -> demo -> service -> repository -> domain`. There is no transport layer because there is no server.

Reading order: `repository` -> `service/similarity.go` -> `service/evaluate.go` -> `demo`.

## Built from scratch vs borrowed
- Built: cosine, TF-IDF, character trigrams, token F1, the threshold sweep.
- Borrowed: `math`, `strings`, `unicode`. The shared `agentkit` core supplies the model interface, fake, budget and trace.

## Try or break
- Add your own trap pair to `repository` and see which metric survives.
- Split the pairs into a calibration half and a test half.
