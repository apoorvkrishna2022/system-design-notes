# Contract net (bidding)

**The model is a scripted fake by default.** Its replies are written in advance, so the demo shows control flow, not model intelligence. Tool results, checks, scores and counts are computed by the code.

## Run

From `prototypes/`:

```
go run ./agent-patterns/multi-agent/contract-net
go test -race ./agent-patterns/multi-agent/contract-net/...
```

`-live` (with `ANTHROPIC_API_KEY`) uses a real model and costs money. It has not been run; the scripted failure cases may not happen with a real model.

## Control flow

```
[manager] --announce--> sprinter, careful, poet
          <---bids----
          --award best--> contractor --result--> code check
                 ^ fail: award the next bidder, lower reputation
```

## When to use it

Use: Several agents or models could do a task at different prices and quality, and results can be verified.

Avoid: One obvious specialist exists, or results cannot be checked (reputation then means nothing).

Cost in model calls: One bid per contractor per task, plus one per attempt. The demo makes 9 for two tasks.

## Failure case and handling

The cheap, overconfident bidder wins and fails; the task is re-awarded. On the next task its record outweighs its self-reported confidence. Unparseable or out-of-range bids disqualify the sender. Bids are claims by an untrusted party, and nothing here stops a bidder that lies about cost.

## Code

```
contract-net/
  main.go              wiring only
  internal/domain/      types and errors
  internal/repository/  storage interface + in-memory implementation
  internal/service/     the pattern's control flow
  internal/demo/        scripted scenarios
```

Dependency direction: demo -> service -> repository -> domain. There is no transport layer because nothing is served over a network.

Start reading at `repository.Directory`, `service.Manager`. The basic tool loop shared by the multi-agent patterns is `../internal/agent`; model, tools and budget come from `agent-patterns/internal/agentkit`.

## Where it appears

- [Smith, The Contract Net Protocol (1980)](https://www.cs.ucf.edu/~lboloni/Teaching/EEL6788_2008/papers/The_Contract_Net_Protocol_Dec-1980.pdf)
- [Wikipedia: Contract Net Protocol](https://en.wikipedia.org/wiki/Contract_Net_Protocol)
