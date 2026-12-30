# Strangler fig

**Problem.** Big-bang rewrites are risky: nothing ships for a long time, then everything changes at once.

    client --> [facade] --/invoice (50%)--> new service
                        \--everything else--> monolith

Run: `go run ./design-patterns/distributed-and-microservices/strangler-fig`

**Use when** a live system must be replaced and requests can be intercepted and split by route or user.

**Do not use when** the system is small enough to replace at once. Criticism: two systems run side by side for a long time, shared data is the hard part (not shown here), and migrations often stall halfway.

**Idiomatic Go.** `httputil.ReverseProxy` choosing the target per path or per user.

**Seen in.** Martin Fowler <https://www.martinfowler.com/bliki/StranglerFigApplication.html>; <https://microservices.io/patterns/refactoring/strangler-application.html>.
