# Notification Service

The Notification Service owns in-app notifications and user notification preferences. Task Service writes versioned task and comment events to a MongoDB transactional outbox, publishes them to NATS JetStream, and this service consumes them with durable, idempotent processing.

## Runtime flow

```text
Task mutation -> tasks transaction (task + activity + outbox)
              -> outbox worker -> NATS DOMAIN_EVENTS
              -> notification-service-v1 durable consumer
              -> Task Service recipient access check
              -> notifications transaction (processed marker + notification)
              -> Gateway REST API -> React notification center
```

The consumer handles task assignments, task status changes/completions, and comment mentions. Unsupported low-signal events are recorded as processed without creating notification noise. Recipient access is checked against current workspace membership and project visibility before persistence. Browser reads remain scoped to the authenticated JWT subject.

## Local startup

From the repository root:

```powershell
docker compose up -d --build
docker compose ps
Invoke-WebRequest http://localhost:8082/livez
Invoke-WebRequest http://localhost:8082/readyz
```

The root stack exposes the Gateway on `8088`, Notification Service on loopback `8082`, MongoDB on loopback `27019`, and NATS monitoring on loopback `8222`.

## Public REST API

All browser calls go through the Gateway `/api/v1` prefix and require a valid bearer token.

| Method | Route | Purpose |
| --- | --- | --- |
| `GET` | `/notifications` | Cursor-paginated feed; supports `unread`, `workspaceId`, `type`, `limit`, and `cursor` |
| `GET` | `/notifications/unread-count` | Authoritative unread count |
| `POST` | `/notifications/{id}/read` | Idempotently mark one owned notification read |
| `POST` | `/notifications/read` | Mark current unread notifications read |
| `GET` | `/notification-preferences` | Return saved preferences or secure defaults |
| `PATCH` / `PUT` | `/notification-preferences` | Partially update mention, task-update, or email preference values |

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `HTTP_PORT` | `8082` | HTTP listener |
| `MONGO_URI`, `MONGO_DATABASE` | local replica set / `notifications` | Service-owned persistence |
| `NATS_URL`, `NATS_STREAM` | local NATS / `DOMAIN_EVENTS` | Durable domain-event source |
| `TASK_SERVICE_URL` | `http://localhost:8081` | Current recipient access checks |
| `INTERNAL_SERVICE_TOKEN` | development-only value | Dedicated Task/Notification service credential |
| `JWT_SECRET` or `JWT_KEYS` | development-only value | Browser access-token validation |
| `JWT_ACTIVE_KEY_ID`, `JWT_ISSUER` | `current`, `user-service` | JWT rotation and issuer validation |
| `CONSUMER_ENABLED` | `true` | Durable event processing switch |
| `EVENT_PROCESSING_TIMEOUT` | `30s` | Per-event processing bound |
| `STARTUP_TIMEOUT`, `DEPENDENCY_TIMEOUT`, `SHUTDOWN_TIMEOUT` | `30s`, `5s`, `15s` | Lifecycle bounds |

Replace all development secrets before deployment. Keep NATS and service-internal routes off the public ingress.

## Reliability and security

- Publications are committed in the same MongoDB transaction as task/comment mutations.
- Outbox claims use leases and compare-and-set completion; workers do not consume attempts while NATS is disconnected.
- JetStream uses the stable durable name `notification-service-v1` and explicit acknowledgments.
- Processed-event markers and notification upserts commit atomically; event redelivery cannot create a second logical notification.
- Malformed events are quarantined before acknowledgment with a payload hash and safe error code.
- Notification list/read operations always include the authenticated recipient in their MongoDB filter.
- Notification JSON never exposes internal `eventId` or `sourceKey` values.

## Verification

```powershell
go test ./...
go vet ./...
go build ./...
```

MongoDB integration tests run only when `MONGO_INTEGRATION_URI` points to a disposable replica-set environment. Do not point integration tests at a shared or production database.
