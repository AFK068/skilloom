# Skilloom History

Message persistence service for Skilloom. Consumes conversation events from NATS JetStream, validates payloads, and stores sessions and messages transactionally in PostgreSQL.

## Processing Flow

![History flow](../assets/history-flow.png)

1. **Consume** — Pull message batches from NATS JetStream (`INGEST` stream, `ingest.messages`).
2. **Validate** — Check payload format and required fields; terminate invalid messages (`Term`).
3. **Persist** — Upsert sessions and insert deduplicated messages in one transaction.
4. **Acknowledge** — Confirm processed batches (`Ack`), or `Nak` on error for redelivery.

## Configuration

Loaded from `config.yaml` (override path with `CONFIG_PATH`). Every setting can be overridden via environment variables:

| Key | Env Variable | Default |
|---|---|---|
| `postgres.dsn` | `POSTGRES_DSN` | `postgres://postgres:postgres@127.0.0.1:5432/skilloom?sslmode=disable` |
| `nats.url` | `NATS_URL` | `nats://127.0.0.1:4222` |
