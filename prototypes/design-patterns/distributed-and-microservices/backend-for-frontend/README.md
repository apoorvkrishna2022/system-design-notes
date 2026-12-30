# Backend for frontend (BFF)

**Problem.** One general API must please phone, web and partners: over-fetching for one, extra calls for another, and every UI change queues behind one backend team.

    phone   --> mobile BFF --\
                              >--> catalog, reviews, ...
    browser --> web BFF    --/

Run: `go run ./design-patterns/distributed-and-microservices/backend-for-frontend`

**Use when** clients differ a lot and have separate teams. Each BFF is owned by the UI team.

**Do not use when** clients need nearly the same data. Criticism: duplicated logic across BFFs, more services to run. GraphQL is the usual competing answer.

**Idiomatic Go.** A separate small `main` per client (or separate muxes) sharing internal client packages.

**Seen in.** SoundCloud's write-up <https://developers.soundcloud.com/blog/service-architecture-1>; Sam Newman <https://samnewman.io/patterns/architectural/bff/>.
