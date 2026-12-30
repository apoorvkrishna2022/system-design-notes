# Parlor: a chat system (chapter 12)

A small WhatsApp/Discord-like chat: several chat servers, 1:1 and group rooms,
several devices per user, online presence, and recovery when a server dies.
It speaks real WebSocket (RFC 6455), implemented here by hand.

**Real systems it takes ideas from**
- Discord stores messages keyed by [channel id and a time-sortable message id](https://discord.com/blog/how-discord-stores-billions-of-messages).
- Discord's [gateway](https://docs.discord.com/developers/events/gateway) uses heartbeats, and resumes a dropped connection by replaying events after the last sequence number the client saw.
- The wire format is [RFC 6455](https://www.rfc-editor.org/rfc/rfc6455).

## Run

From `prototypes/`:

```sh
go run ./12-chat-system           # narrated demo, about 10 s
go run ./12-chat-system -serve    # open http://127.0.0.1:8012 in two tabs
go test -race ./12-chat-system/...
```

## Words you need first

- **WebSocket:** one long-lived connection on which both sides can send at any time.
- **Stateful server:** it holds your connection, so it matters which one you are on.
- **Inbox / sync queue:** every user's own numbered list of messages.
- **Cursor:** "I have everything up to number N".
- **Heartbeat:** a small "still here" message sent every few seconds.

## How it fits together

```
 app --1. /login--> API server (stateless) --> service discovery: "use chat-2"
 app ==2. WebSocket==> chat-2 (stateful)

 send --> chat-2 --> per-channel lock: next id -> history (permanent)
                                     -> inbox of every member
                     --3. "wake" via pub/sub--> whichever servers hold members
                     --   no connection? push notification
 chat-1 --> pump: inbox entries after the cursor --> app --ack--> cursor
```

The key idea: live delivery and catching up are **the same code**
(`Session.Pump`). Pub/sub only says "look again", so losing a nudge loses no
message.

## Folders

```
main.go                 wiring only
internal/domain/        Message, Entry, Room, wire Frame (imports no other layer)
internal/repository/    history (memory | file), inbox, cursors, rooms
internal/service/       send, sync pump, presence (depends on repository interfaces)
internal/transport/     chat server (WebSocket), API server, web page
internal/websocket/     RFC 6455 framing and handshake
internal/pubsub/        topic bus between chat servers
internal/discovery/     leases, like ZooKeeper ephemeral nodes
internal/sequencer/     one lock per channel
internal/client/        a headless chat app used by the demo and tests
internal/demo/          cluster setup and scenarios
```

Dependency direction: `main -> demo, transport -> service -> repository -> domain`.

## Chapter concept -> code

| Chapter concept | Where |
|---|---|
| WebSocket vs polling | `websocket/` |
| Stateless vs stateful services | `transport/api.go`, `transport/chatserver.go` |
| Service discovery | `discovery/registry.go` |
| 1:1 and group flow, group limit 100 | `Chat.Send` in `service/chat.go` |
| Key-value history, (channel, message id) | `repository/messages.go` |
| Local message ids per channel | `MemoryMessages.Append`, `sequencer/` |
| Inbox per recipient | `repository/inbox.go` |
| Multi-device sync, `cur_max_message_id` | `service/session.go`, `MemoryCursors` |
| Heartbeat presence, publish/subscribe fan-out | `service/presence.go`, `pubsub/bus.go` |
| Push notification when offline | `Pusher` in `service/chat.go` (see chapter 10's prototype) |
| Server failure and reconnect | `ChatServer.Kill`, demo scenario 6 |

One difference from the chapter: it describes a single `cur_max_message_id`
per device while also using per-channel message ids. Those cannot be compared
across channels, so here each inbox has its own numbering (`Entry.Seq`) and the
cursor uses that.

## Try the server

In the browser, connect one tab as `ann` and another as `bob`. From a terminal:

```sh
curl -s http://127.0.0.1:8012/servers
TOKEN=$(curl -s 'http://127.0.0.1:8012/login?user=ann' | sed 's/.*"token":"\([^"]*\)".*/\1/')
curl -s "http://127.0.0.1:8012/history?channel=team&token=$TOKEN"
curl -s -X POST http://127.0.0.1:8012/servers/chat-1/kill   # watch the tabs move
```

If you restart the server, open new tabs. A tab remembers its cursor, but the
new server's inboxes start again at 1, so an old tab would skip messages.

`/login` needs no password and `kill` needs no authentication: both are for
experiments on your own machine only.

## Built from scratch vs borrowed

**Built here:** WebSocket handshake and framing (masking, fragmentation,
ping/pong, close codes), pub/sub, service discovery with leases, per-channel
sequencing, message store with a file log, inbox, cursors, presence.

**Borrowed:** `net` and `net/http` for TCP and the HTTP handshake request,
`encoding/json`, `sync`, `crypto/sha1` (required by the WebSocket RFC, not used
for security) and `crypto/hmac` for tokens.

**Reading order:** `domain` -> `service/chat.go` -> `service/session.go` ->
`repository/inbox.go` -> `service/presence.go` -> `discovery` ->
`transport/chatserver.go` -> `websocket/frame.go`, `conn.go`, `handshake.go`.

## What real production does differently

- History, inboxes and cursors are in replicated stores. Here only history is written to disk, so after a restart inboxes, cursors and rooms start empty.
- Pub/sub and discovery are separate clusters; here they are in one process, so "another server" is another port.
- Large groups and channels are not copied into every inbox; readers pull from the channel instead.
- Presence for users with many friends is fetched on demand rather than pushed on every change.
- TLS, real logins, rate limits, media upload and end-to-end encryption are all missing.

## Try to break it

1. In `service/chat.go` remove the channel lock and run the service tests: does everyone still see one order?
2. In `service/session.go` subscribe after reading the inbox. Which message can be delayed?
3. Set the demo's `Timeout` below `Heartbeat` and watch presence flicker.
