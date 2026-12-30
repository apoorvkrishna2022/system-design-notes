# Reactor (event loop)

**Problem.** Thousands of mostly idle connections, each tying up a thread waiting on `read`.

    sockets -> kqueue/epoll (wait) -> loop -> accept / read / write handler
                      ^_______________________________________|

Run: `go run ./design-patterns/concurrency/reactor`. Unix only: `poller_kqueue.go` (macOS/BSD), `poller_epoll.go` (Linux). Commands: `SET k v`, `GET k`, `INCR k`, `SLOW`.

Read in order: the poller for your OS, then `reactor.go` (`loop`, `read`, `flush`).

**Use when** you have very many connections and short, non-blocking handlers.
**Avoid when** handlers do CPU-heavy or blocking work (the demo's `SLOW`). Criticism: state machines and callbacks are harder to read than straight-line code, and one loop uses one core.
**Idiomatic Go.** Do NOT write this in real services: `net` already runs epoll/kqueue inside the runtime, so goroutine-per-connection gets the scalability with straight-line code. This exists to show what is underneath.
**vs actor:** both process one thing at a time, but a reactor reacts to I/O readiness, an actor to messages.
**Simplified:** level-triggered, IPv4 loopback only, one 1 KB read per event, line protocol rather than RESP.
**Seen in** [nginx](https://blog.nginx.org/blog/inside-nginx-how-we-designed-for-performance-scale) (single-threaded workers, non-blocking I/O) and [Redis](https://redis.io/docs/latest/operate/oss_and_stack/management/optimization/latency/) (mostly single-threaded, multiplexing).
