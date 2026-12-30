# Eval: arena ranking (Elo and Bradley-Terry)

Turn many "A or B?" votes into a leaderboard. Elo updates ratings one vote at a time; Bradley-Terry fits P(i beats j) = p_i/(p_i+p_j) to all votes at once.

**Votes come from a seeded simulator with known hidden strengths, so rankings can be checked. They are not real votes.** No model is called and there is no `-live` flag: these metrics score stored outputs, so the demo shows how the measurement behaves, not how good any model is.

```
cd prototypes
go run ./agent-patterns/evals/arena-ranking
go test -race ./agent-patterns/evals/arena-ranking/...
```

## Flow

```
votes (A, B, score) -> win rate (naive)
                    -> Elo: r += K x (score - expected), in order
                    -> connectivity check -> Bradley-Terry iteration -> 400 log10(p) + 1500 -> bootstrap 95% interval
```

## Where the naive eval is fooled

Win rate ignores opponent strength, so a model that mostly meets a weak opponent ranks too high. Elo K=32 swings widely when the same votes are shuffled. An undefeated newcomer has no maximum-likelihood rating, and the code says so instead of inventing one.

## Use it when / not when

- Use: no single correct answer, many models, preferences from people or a judge.
- Avoid: absolute quality claims (ratings are only relative), very few votes, or strongly non-transitive preferences. Bootstrap assumes votes are independent.

## Cost in model calls

Each comparison needs two generations, plus one judge call if a model votes (two with position swap, see `../pairwise-comparison`).

## Structure

```
main.go                  wiring: repository -> demo
internal/domain/         value types, no imports from other layers
internal/repository/     interface Votes + in-memory fixtures (production: a versioned dataset store)
internal/service/        the metric, hand-written
internal/demo/           narrated scenarios, reads data only through the interface
```

Dependencies point inward: demo -> service, repository -> domain. The service functions take plain domain values, so they need no repository. There is no transport layer because nothing serves requests.

Reading order: `domain.go`, `repository.go` (simulator), `service/metric.go`, `demo.go`.

Built from scratch: Elo update, Zermelo iteration, strong-connectivity check, bootstrap percentiles. Borrowed from the standard library: `math/rand/v2` (seeded), `sort`.

## Real use

- [Chatbot Arena paper](https://arxiv.org/pdf/2403.04132) and the [LMSYS post on moving from Elo to Bradley-Terry](https://lmsys.org/blog/2023-12-07-leaderboard).
- [Elo rating system](https://en.wikipedia.org/wiki/Elo_rating_system); [Bradley-Terry model](https://en.wikipedia.org/wiki/Bradley%E2%80%93Terry_model), whose four-team example is a test.

Simplified: ties count as half a win to each side.

## Try or break

- Change the schedule in `repository.go` to a balanced one and watch win rate start to agree.
- Lower K to 4 and compare the shuffle range.
