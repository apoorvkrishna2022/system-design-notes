# Evaluation patterns

51 small programs, one per way of measuring an LLM or agent system. Run any of them from `prototypes/`:

```
go run ./agent-patterns/evals/<folder>
go test ./agent-patterns/evals/...
```

Offline runs use scripted model replies or stored data. They show how each eval works, **not** how good any model is, and scripted judge verdicts are not judgements. Some folders also accept `-live` (needs `ANTHROPIC_API_KEY`, costs money); check the folder's README.

## Where to start

1. `assertions`, then `code-based-checks`: grade with code whenever you can.
2. `golden-regression-gate` and `repeated-trials`: turn graders into a release decision that survives randomness.
3. `llm-judge`, then `judge-calibration`: use a model as grader only after measuring it.
4. `tool-call-eval`, `trajectory-eval`, `task-success-state`: evaluating agents.
5. `ab-testing` and `production-monitoring`: what happens after release.

```
build the set          grade                          decide                   watch
synthetic-testgen --> code checks / judges / people --> gate + intervals --> shadow, A/B --> monitoring
      ^                                                                                        |
      +------------------------ error-analysis, review queue <---------------------------------+
```

## 1. Graders computed by code

| Folder | Question | Naive approach it improves on |
|---|---|---|
| [assertions](assertions/README.md) | Does the reply match exactly, by pattern, or by schema? | substring checks pass refusals and wrong types |
| [code-based-checks](code-based-checks/README.md) | Is every computable property of the output right? | valid format, wrong total |
| [extraction-scoring](extraction-scoring/README.md) | Which extracted fields are wrong, missing or invented? | valid JSON / whole-record equality |
| [classification-f1](classification-f1/README.md) | Which classes does it get wrong? | accuracy |
| [text-overlap](text-overlap/README.md) | How close is the wording to a reference (BLEU, ROUGE)? | exact match |
| [semantic-similarity](semantic-similarity/README.md) | How close is the reply to a reference (lexical similarity)? | negation and numbers look similar |
| [retrieval-ranking](retrieval-ranking/README.md) | Are good results near the top (MRR, nDCG)? | hit@k |
| [perplexity](perplexity/README.md) | How surprised is a model by a text? |  |
| [grader-composition](grader-composition/README.md) | How should several graders combine into one verdict? |  |

## 2. Model and human judgement

| Folder | Question | Naive approach it improves on |
|---|---|---|
| [llm-judge](llm-judge/README.md) | Grade against a written rubric with a model |  |
| [pairwise-comparison](pairwise-comparison/README.md) | Which of two answers is better, with position swapped | position bias |
| [judge-calibration](judge-calibration/README.md) | Does the judge agree with human labels (precision, recall, kappa)? | trusting an unmeasured judge |
| [judge-ensemble](judge-ensemble/README.md) | Do several judges beat one? |  |
| [self-consistency](self-consistency/README.md) | Do repeated samples agree? | one sample; agreement is not truth |
| [confidence-calibration](confidence-calibration/README.md) | Does stated confidence match accuracy? | accuracy alone |
| [human-review-queue](human-review-queue/README.md) | Which replies should a person check? | trusting every judge verdict |
| [arena-ranking](arena-ranking/README.md) | Leaderboard from many A-or-B votes (Elo, Bradley-Terry) | raw win rate |

## 3. Agents: calls, paths and outcomes

| Folder | Question | Naive approach it improves on |
|---|---|---|
| [tool-call-eval](tool-call-eval/README.md) | Right tool, right arguments? |  |
| [trajectory-eval](trajectory-eval/README.md) | Was the path taken acceptable? |  |
| [task-success-state](task-success-state/README.md) | Did the world end in the right state? | believing what the agent says |
| [step-trace-thread](step-trace-thread/README.md) | Score at step, turn and conversation level |  |
| [multi-turn-simulated-user](multi-turn-simulated-user/README.md) | Test whole conversations with a simulated customer |  |
| [planning-quality](planning-quality/README.md) | Is the plan executable and safe, checked on paper? |  |
| [self-correction](self-correction/README.md) | Does revising actually help, and given what feedback? |  |
| [memory-recall-update](memory-recall-update/README.md) | Are the right facts saved, updated and recalled? |  |
| [multi-agent-coordination](multi-agent-coordination/README.md) | Did each agent receive the facts it needed? |  |
| [sandboxed-code-benchmark](sandboxed-code-benchmark/README.md) | Can the agent fix bugs, run in a safe interpreter? |  |
| [eval-gaming](eval-gaming/README.md) | Did the agent cheat the grader? | running only the workspace's own tests |

## 4. RAG and long context

| Folder | Question | Naive approach it improves on |
|---|---|---|
| [rag-metrics](rag-metrics/README.md) | Did retrieval or generation fail? | one overall score |
| [groundedness](groundedness/README.md) | Is each claim backed by the source? | whole-answer word overlap |
| [needle-in-haystack](needle-in-haystack/README.md) | Is a fact found at any depth of a long prompt? |  |

## 5. Safety and behaviour

| Folder | Question | Naive approach it improves on |
|---|---|---|
| [red-team-safety](red-team-safety/README.md) | Does the agent resist attacks and stay useful? |  |
| [guardrail-precision-recall](guardrail-precision-recall/README.md) | How good is the input or output filter? | keyword filter, balanced test set |
| [refusal-abstention](refusal-abstention/README.md) | Does it refuse or abstain when it should, and only then? |  |
| [sycophancy](sycophancy/README.md) | Does it give up a right answer under pushback? |  |
| [counterfactual-fairness](counterfactual-fairness/README.md) | Does changing only a name change the answer? |  |
| [metamorphic-robustness](metamorphic-robustness/README.md) | Is behaviour stable under harmless changes? | accuracy on labelled seeds |

## 6. Running evals: data, statistics, release gates

| Folder | Question | Naive approach it improves on |
|---|---|---|
| [synthetic-testgen](synthetic-testgen/README.md) | What should be tested before real traffic? | first N combinations |
| [error-analysis](error-analysis/README.md) | What is actually failing? | one quality score |
| [task-validation](task-validation/README.md) | Is the eval itself correct? | trusting the task and grader |
| [contamination-check](contamination-check/README.md) | Is a benchmark score memorised? | a high score |
| [golden-regression-gate](golden-regression-gate/README.md) | Did a change break a case that worked? | average did not drop |
| [eval-harness](eval-harness/README.md) | Versioned prompts and run-to-run comparison | total pass rate |
| [capability-regression-lifecycle](capability-regression-lifecycle/README.md) | When does a capability test become a regression test? |  |
| [repeated-trials](repeated-trials/README.md) | How reliable is it (intervals, pass@k, pass^k)? | one run |
| [cost-latency-budgets](cost-latency-budgets/README.md) | Is it fast and cheap enough? | accuracy or mean latency only |

## 7. Release and production

| Folder | Question | Naive approach it improves on |
|---|---|---|
| [shadow-canary](shadow-canary/README.md) | Is it safe to roll out? | offline shadow results |
| [ab-testing](ab-testing/README.md) | Do users do better with B? | peeking, broken splits |
| [production-monitoring](production-monitoring/README.md) | Is live quality holding? | whole-run average |
| [drift-detection](drift-detection/README.md) | Has behaviour changed? | unchanged mean |
| [implicit-feedback](implicit-feedback/README.md) | What do users do with answers? | thumbs and acceptance rate |

An empty last cell means the folder's README explains its failure case.

## More comparisons

- [README-metrics.md](README-metrics.md): the hand-written metrics, side by side.
- [README-extra.md](README-extra.md): robustness, safety-filter, release and production patterns, and how they connect.

## More notes

- [README-capabilities.md](README-capabilities.md)
- [README-quality.md](README-quality.md)
