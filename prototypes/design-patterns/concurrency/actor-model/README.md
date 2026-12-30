# Actor model

**Problem.** Check-then-debit on a shared balance lets ten requests spend the same dollar.

    senders -> [ mailbox ] -> actor goroutine (owns balance)
    reply  <------------------/        supervisor restarts it on a crash

Run: `go run ./design-patterns/concurrency/actor-model`.

**Use when** there are many independent stateful entities (accounts, chat rooms, devices, game sessions).
**Avoid when** an operation spans two actors (a transfer needs a saga or a single owner), or the state is a plain counter. Criticism: mailboxes can grow or block, two actors asking each other deadlock, and request-reply through messages is verbose.
**Idiomatic Go.** A goroutine owning state and reading a channel; for simple cases, a mutex held across check AND act is clearer.
**vs monitor / mutex:** actors share nothing and send messages. **vs producer-consumer:** an actor is a single consumer that owns state.
**Simplified:** one process, in-memory journal. Real actor systems add addressing, distribution, and supervision trees.
**Seen in** [Erlang processes](https://www.erlang.org/doc/system/ref_man_processes.html) (asynchronous messages, mailboxes, links) and Akka on the JVM.
