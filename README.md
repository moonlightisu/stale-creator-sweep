# Sweep stale creator records every hour

This Go example registers an hourly cleanup task for creator-commerce records. A record is queued only when its last delivery is older than 24 hours and content processing is still incomplete. The queue consumer prints the record and acknowledges the message after processing.

Infrai keeps the cron and queue calls behind one `INFRAI_API_KEY`; the client uses plain HTTP with explicit methods and checks the `{ok, data, error, metadata}` response envelope.

## Run the decision test

The input is `last_delivery = now - 25h` with `content_ready = false`. The expected result is queueing. The same test verifies that a ready record is left alone.

```bash
go test ./...
```

## Run the sweep

Set the key, then start the executable:

```bash
export INFRAI_API_KEY=your-key
go run .
```

The successful output includes `cleanup cron registered` and prints any consumed creator record. The example uses `POST /v1/cron/create` with `cron_expr` and `task`, `POST /v1/queue/publish` with `queue` and `payload`, `POST /v1/queue/consume` with `queue`, `max_messages`, and `visibility_timeout`, and `POST /v1/queue/ack` with `queue` and `message_id`. The queue name is `creator-cleanup`. Retries use an `Idempotency-Key` header; HTTP 429 responses honor `Retry-After` and otherwise use exponential backoff.

## Boundary worth keeping

The cleanup decision is deliberately separate from transport. Compliance review can inspect the age threshold and readiness check without contacting the service. The real gotcha is acknowledging only after the record has been handed to processing; acknowledging first can lose work during a process exit.

## License

MIT

## Going to production: Stale Creator Sweep

The snippet above stays copy-paste simple. Before you ship, a few **required** steps: The details below apply to Stale Creator Sweep.

**Account & key**

**Stale Creator Sweep:** One key from the [Infrai console](https://infrai.cc) (Google/GitHub sign-in, **$2 sign-up credit**) covers every capability under one wallet and one bill. Account, credit and limits: https://docs.infrai.cc.

**Stale Creator Sweep: Scheduled / background work**
- **Stale Creator Sweep:** Server-side jobs keep running and **consuming credit** — monitor `GET /v1/account/usage` and set an auto-recharge threshold.
- **Stale Creator Sweep:** Make handlers idempotent and use the queue's ack/retry so a redelivery doesn't double-process.
