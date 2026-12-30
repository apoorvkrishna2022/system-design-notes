# Eval: text overlap (BLEU and ROUGE)

Score a candidate answer by the words and word sequences it shares with reference answers. BLEU is precision-oriented (with clipping and a brevity penalty); ROUGE-N is n-gram overlap usually read as recall; ROUGE-L uses the longest common subsequence.

**The candidate answers are hand-written stand-ins for model replies.** No model is called and there is no `-live` flag: these metrics score stored outputs, so the demo shows how the measurement behaves, not how good any model is.

```
cd prototypes
go run ./agent-patterns/evals/text-overlap
go test -race ./agent-patterns/evals/text-overlap/...
```

## Flow

```
candidate + references -> tokenize -> count n-grams -> clip -> pool over corpus -> geometric mean x brevity penalty = BLEU
                                  \-> matches / reference n-grams = ROUGE-N;  LCS = ROUGE-L
```

## Where the naive eval is fooled

A reply that drops the word "not" (opposite meaning) scores far above a correct paraphrase, which scores BLEU 0. The demo adds a narrow code-based check for that one fact; it is not a general negation detector.

## Use it when / not when

- Use: tasks with a fairly fixed wording (translation, some summarisation), cheap regression signals on the same test set.
- Avoid: open-ended answers, factual correctness, or comparing numbers produced with different tokenizers or smoothing. Sentence-level BLEU without smoothing is often 0.

## Cost in model calls

Zero for scoring. Producing the candidates costs one call per case; references are written by people.

## Structure

```
main.go                  wiring: repository -> demo
internal/domain/         value types, no imports from other layers
internal/repository/     interface Cases + in-memory fixtures (production: a versioned dataset store)
internal/service/        the metric, hand-written
internal/demo/           narrated scenarios, reads data only through the interface
```

Dependencies point inward: demo -> service, repository -> domain. The service functions take plain domain values, so they need no repository. There is no transport layer because nothing serves requests.

Reading order: `domain.go`, `repository.go`, `service/metric.go`, `demo.go`.

Built from scratch: tokenizer, n-gram counting, clipping, brevity penalty, LCS dynamic program. Borrowed from the standard library: `strings`, `unicode`, `math`.

## Real use

- BLEU was introduced for machine translation evaluation: [Papineni et al. 2002](https://aclanthology.org/P02-1040.pdf). The test `the the the ...` = 2/7 is the paper's example.
- ROUGE was introduced for summarisation: [Lin 2004](https://aclanthology.org/W04-1013.pdf). The "police killed the gunman" test values are from that paper.
- A widely used implementation: [NLTK BLEU](https://www.nltk.org/_modules/nltk/translate/bleu_score.html).

Simplified: no BLEU smoothing, ROUGE takes one reference, no stemming.

## Try or break

- Add a second reference containing the paraphrase and watch BLEU change.
- Remove the `min` in `Clipped` and run the tests.
