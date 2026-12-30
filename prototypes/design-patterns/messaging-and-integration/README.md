# Messaging and Integration Patterns

Run any one from `prototypes/`: `go run ./design-patterns/messaging-and-integration/<folder>`

Suggested order: delivery basics first, then reliability, routing, and API integration.

| Folder | One line to tell it apart |
|---|---|
| [publish-subscribe](publish-subscribe) | One message, EVERY subscriber gets a copy. |
| [competing-consumers](competing-consumers) | One message, exactly ONE of many identical workers takes it. |
| [dead-letter-queue](dead-letter-queue) | Where a message goes when processing it keeps FAILING. |
| [idempotent-consumer](idempotent-consumer) | Makes a REPEATED delivery harmless. |
| [priority-queue](priority-queue) | Changes WHICH message is taken next, by urgency. |
| [resequencer](resequencer) | Restores the ORIGINAL order, by sequence number. |
| [request-reply](request-reply) | Gets an ANSWER over one-way queues, matched by correlation ID. |
| [claim-check](claim-check) | Moves the big BODY out of the message and sends a ticket. |
| [content-based-router](content-based-router) | Reads a message to choose WHERE it goes; does not change it. |
| [message-translator](message-translator) | Changes its SHAPE; does not choose where it goes. |
| [splitter-aggregator](splitter-aggregator) | One message into many parts, then many results back into one. |
| [webhooks](webhooks) | PUSH across organisations over HTTP, authenticated by signature. |
| [pagination](pagination) | PULL a long list in pieces: offset (by position) or cursor (by last key). |

Layout: these are single-package programs, one mechanism per file. `claim-check` and `pagination` have storage and expose it through a repository interface; the others would gain only ceremony from `internal/` layers. Brokers and stores are in-memory stand-ins.

Not covered here: message filter, recipient list, scatter-gather, routing slip, wire tap, messaging bridge and others in the [EIP catalog](https://www.enterpriseintegrationpatterns.com/patterns/messaging/). The [Azure catalog](https://learn.microsoft.com/en-us/azure/architecture/patterns/) also lists queue-based load leveling, sequential convoy, saga and pipes-and-filters. The transactional outbox, the usual partner of idempotent consumer on the producer side, is not in this folder either.
