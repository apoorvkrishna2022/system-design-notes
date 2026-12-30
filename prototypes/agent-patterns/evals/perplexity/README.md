# Eval: perplexity

Perplexity = exp(-average log probability per token): how surprised a language model is by a text. Lower is less surprised. Added because none of the other eval prototypes measures the probabilities themselves.

**A tiny add-k bigram model trained in-process stands in for the log-probabilities an LLM would return.** No model is called and there is no `-live` flag: these metrics score stored outputs, so the demo shows how the measurement behaves, not how good any model is.

```
cd prototypes
go run ./agent-patterns/evals/perplexity
go test -race ./agent-patterns/evals/perplexity/...
```

## Flow

```
training text -> bigram counts -> P(w|prev) = (c(prev,w)+k)/(c(prev)+kV) -> sum log P over held-out tokens -> exp(-sum/N)
```

## Where the naive eval is fooled

A stock phrase that answers nothing scores best. Shrinking the vocabulary until every word is `<unk>` gives the lowest perplexity of all. With near-zero smoothing one unseen bigram ruins the score.

## Use it when / not when

- Use: comparing language models with the same tokenizer and test set, spotting drift or gibberish.
- Avoid: judging correctness or helpfulness, comparing across tokenizers or vocabularies, APIs that do not return log-probabilities.

## Cost in model calls

With a real model: one scoring pass per text, if the API or weights expose per-token log-probabilities.

## Structure

```
main.go                  wiring: repository -> demo
internal/domain/         value types, no imports from other layers
internal/repository/     interface Corpus + in-memory fixtures (production: a versioned dataset store)
internal/service/        the metric, hand-written
internal/demo/           narrated scenarios, reads data only through the interface
```

Dependencies point inward: demo -> service, repository -> domain. The service functions take plain domain values, so they need no repository. There is no transport layer because nothing serves requests.

Reading order: `repository.go`, `service/metric.go`, `demo.go`.

Built from scratch: vocabulary, `<unk>` mapping, bigram counts, add-k smoothing, perplexity. Borrowed from the standard library: `math`, `strings`.

## Real use

- [Hugging Face Transformers: perplexity](https://huggingface.co/docs/transformers/perplexity).
- Add-k smoothing: [Jurafsky and Martin, chapter 3](https://web.stanford.edu/~jurafsky/slp3/3.pdf).

## Try or break

- Train a trigram version.
- Add the held-out sentences to training and watch perplexity fall (test contamination).
