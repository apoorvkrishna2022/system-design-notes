# Metric evals

Hand-written metrics over stored outputs. Each demo shows a case where a simpler number misleads. Run from `prototypes/`: `go run ./agent-patterns/evals/<folder>`.

| Folder | Question it answers | Needs | Naive number it replaces | Main blind spot |
|---|---|---|---|---|
| [text-overlap](text-overlap) | How close is the wording to a reference? (BLEU, ROUGE) | reference text | exact match | meaning, negation |
| [classification-f1](classification-f1) | Which classes does it get wrong? (P/R/F1, confusion matrix) | gold labels | accuracy | label noise, tiny classes |
| [extraction-scoring](extraction-scoring) | Which fields are wrong, missing or invented? | gold records | valid JSON / whole-record equality | nested alignment |
| [retrieval-ranking](retrieval-ranking) | Are the good results near the top? (MRR, nDCG) | relevance judgments | hit@k | unjudged documents |
| [arena-ranking](arena-ranking) | Which model is preferred overall? (Elo, Bradley-Terry) | pairwise votes | raw win rate | only relative ratings |
| [confidence-calibration](confidence-calibration) | Does "90% sure" mean 90%? (reliability table, ECE, Brier) | confidence + correctness | accuracy | depends on binning |
| [perplexity](perplexity) | How surprised is a model by this text? | token probabilities | (none) | correctness; not comparable across vocabularies |

## Choosing

- One known right answer: exact or schema assertions first (`assertions`), then F1 for labels or field scoring for records.
- Many acceptable wordings: overlap is only a cheap regression signal; use `semantic-similarity` or `llm-judge`.
- A ranked list: retrieval-ranking; whole RAG pipelines: `rag-metrics`.
- No ground truth, only preference: `pairwise-comparison` feeding arena-ranking.
- A score used to automate decisions: check confidence-calibration before trusting a threshold.

The six folders other than confidence-calibration need no model and have no `-live` flag. confidence-calibration was built separately with the shared agent kit: it asks a scripted model and also accepts `-live` (see its README).

The ECE definition follows [Guo et al. 2017](https://arxiv.org/html/1706.04599). Sources for the other metrics are in each folder's README.
