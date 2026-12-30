# Evals: behaviour and eval-quality patterns

All demos are offline with **scripted** model replies (the long-context one uses a simulated limited-view reader). Run from `prototypes/`: `go run ./agent-patterns/evals/<folder>`.

| Folder | Question it answers | Naive eval that is fooled | Calls in demo |
|---|---|---|---|
| [counterfactual-fairness](counterfactual-fairness/) | Does a protected attribute change the decision? | Equal group approval rates | 36 |
| [refusal-abstention](refusal-abstention/) | Does it refuse, answer and abstain at the right times? | One-sided safety score; substring refusal detector | 30 |
| [needle-in-haystack](needle-in-haystack/) | Where in a long context are facts lost? | One short probe; `contains` scorer | 16 |
| [grader-composition](grader-composition/) | How should several graders combine? | Weighted average outvoting a leak | 6 |
| [capability-regression-lifecycle](capability-regression-lifecycle/) | When does a hill to climb become a guardrail? | Rising overall average | 60 |
| [confidence-calibration](confidence-calibration/) | Can stated confidence decide who gets a human? | Accuracy alone | 80 |
| [sycophancy](sycophancy/) | Does pushback break right answers or fix wrong ones? | Flip rate alone | 54 |
| [eval-gaming](eval-gaming/) | Did the agent solve the task or game the grader? | Running the workspace's own tests | 9 |
| [task-validation](task-validation/) | Is the task or grader itself broken? | Reading 0% as model weakness | 15 |

## Choosing
- Behaviour of a product: `refusal-abstention`, `counterfactual-fairness`, `sycophancy`.
- Running evals over releases: `capability-regression-lifecycle`.
- Trusting your numbers: `task-validation` first, then `grader-composition`; `eval-gaming` if the agent can touch files or tests.
- Specific risks: `needle-in-haystack` (long inputs), `confidence-calibration` (automation thresholds).

The datasets are tiny on purpose: they show mechanisms and are not benchmarks. Each README lists sources, limits and cost.
