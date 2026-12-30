# Prototypes

Runnable, from-scratch Go programs (standard library only). Run every command from this folder.

    go run ./10-notification-system    # narrated demo
    go test ./...                      # all tests

Infrastructure (databases, queues, networks, model replies) is simulated in-process, so timings and scores illustrate behaviour, not real capacity or model quality.

## System design (chapters 1-28)

| Chapters | Prototype |
|---|---|
| 01-03 | [01-03-scaled-webapp](01-03-scaled-webapp/README.md) |
| 04 | [04-rate-limiter](04-rate-limiter/README.md) |
| 05 | [05-consistent-hashing](05-consistent-hashing/README.md) |
| 06 | [06-kv-store](06-kv-store/README.md) |
| 07 | [07-unique-id](07-unique-id/README.md) |
| 08 | [08-url-shortener](08-url-shortener/README.md) |
| 09 | [09-web-crawler](09-web-crawler/README.md) |
| 10 | [10-notification-system](10-notification-system/README.md) |
| 11 | [11-news-feed](11-news-feed/README.md) |
| 12 | [12-chat-system](12-chat-system/README.md) |
| 13 | [13-search-autocomplete](13-search-autocomplete/README.md) |
| 14 | [14-video-platform](14-video-platform/README.md) |
| 15 | [15-file-sync](15-file-sync/README.md) |
| 16 | [16-proximity-service](16-proximity-service/README.md) |
| 17 | [17-nearby-friends](17-nearby-friends/README.md) |
| 18 | [18-maps-navigation](18-maps-navigation/README.md) |
| 19 | [19-message-queue](19-message-queue/README.md) |
| 20 | [20-metrics-monitoring](20-metrics-monitoring/README.md) |
| 21 | [21-ad-click-aggregation](21-ad-click-aggregation/README.md) |
| 22 | [22-hotel-reservation](22-hotel-reservation/README.md) |
| 23 | [23-email-service](23-email-service/README.md) |
| 24 | [24-object-storage](24-object-storage/README.md) |
| 25 | [25-game-leaderboard](25-game-leaderboard/README.md) |
| 26 | [26-payment-system](26-payment-system/README.md) |
| 27 | [27-digital-wallet](27-digital-wallet/README.md) |
| 28 | [28-stock-exchange](28-stock-exchange/README.md) |

## Patterns

- [Backend design patterns](design-patterns/README.md)
- [AI agent patterns and evals](agent-patterns/README.md)
