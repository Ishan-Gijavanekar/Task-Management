<div align="center">

  <h1>Task Management</h1>

  <p>
    A modern, scalable, workspace-based task management platform
    built with a microservices architecture.
  </p>

  <p>
    <a href="https://github.com/Ishan-Gijavanekar/Task-Management/actions/workflows/ci.yml">
      <img src="https://github.com/Ishan-Gijavanekar/Task-Management/actions/workflows/ci.yml/badge.svg" alt="Go CI" />
    </a>
    <a href="https://go.dev/">
      <img src="https://img.shields.io/badge/Go-1.26.11-00ADD8?logo=go&logoColor=white" alt="Go" />
    </a>
    <a href="https://react.dev/">
      <img src="https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black" alt="React" />
    </a>
    <a href="https://www.typescriptlang.org/">
      <img src="https://img.shields.io/badge/TypeScript-3178C6?logo=typescript&logoColor=white" alt="TypeScript" />
    </a>
    <a href="https://www.mongodb.com/">
      <img src="https://img.shields.io/badge/MongoDB-47A248?logo=mongodb&logoColor=white" alt="MongoDB" />
    </a>
    <a href="https://grpc.io/">
      <img src="https://img.shields.io/badge/gRPC-244C5A" alt="gRPC" />
    </a>
    <a href="https://nats.io/">
      <img src="https://img.shields.io/badge/NATS-JetStream-27AAE1?logo=natsdotio&logoColor=white" alt="NATS JetStream" />
    </a>
    <a href="LICENSE">
      <img src="https://img.shields.io/badge/License-MIT-green.svg" alt="MIT License" />
    </a>
  </p>

  <p>
    Collaborative project management, configurable workflows,
    role-based authorization, reliable task processing, and
    event-driven notifications — unified through a versioned API gateway.
  </p>

  <p>
    <a href="#features"><strong>Features</strong></a>
    &nbsp;·&nbsp;
    <a href="#architecture"><strong>Architecture</strong></a>
    &nbsp;·&nbsp;
    <a href="#getting-started"><strong>Getting Started</strong></a>
    &nbsp;·&nbsp;
    <a href="#documentation"><strong>Documentation</strong></a>
    &nbsp;·&nbsp;
    <a href="#roadmap"><strong>Roadmap</strong></a>
  </p>

</div>

---

## Table of contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Services](#services)
- [Technology stack](#technology-stack)
- [Repository structure](#repository-structure)
- [Getting started](#getting-started)
- [Local endpoints](#local-endpoints)
- [API overview](#api-overview)
- [Configuration](#configuration)
- [Development and testing](#development-and-testing)
- [Continuous integration](#continuous-integration)
- [Security and reliability](#security-and-reliability)
- [Observability and troubleshooting](#observability-and-troubleshooting)
- [Roadmap](#roadmap)
- [Contributing](#contributing)
- [Documentation](#documentation)
- [License](#license)

## Overview

Task Management is designed for individuals and teams to organize work across workspaces and projects. Its architecture separates identity management, task-domain operations, notification processing, and public API routing into independently maintained Go services.

The repository is a monorepo with four backend services and one React web application. Each backend service has its own Go module. Domain services own their business rules and persistence; the API Gateway provides the public HTTP boundary. Asynchronous task events are published through a transactional outbox and NATS JetStream to decouple task mutations from notification processing.

The project is actively developed with an emphasis on maintainability, explicit API contracts, secure access control, data consistency, and operational readiness. The bundled Docker Compose environment is intended for local development, not as a production deployment configuration.

## Features

| Area | Capabilities |
| --- | --- |
| Authentication | Registration, login, JWT access tokens, rotating refresh sessions, email verification, and password recovery |
| Workspaces | Creation, settings, archival, ownership transfer, member management, and invitations |
| Authorization | Workspace roles: owner, admin, member, and viewer; project visibility and resource-level permission checks |
| Projects | Workspace-scoped projects, configurable workflow statuses, visibility settings, and archival |
| Tasks | Creation, updates, assignment, priorities, due dates, estimates, labels, checklists, dependencies, archive/restore, and batch updates |
| Collaboration | Task comments, mentions, activity history, and workspace audit events |
| Productivity | Board and list views, drag-and-drop ordering, search, sorting, filters, saved filters, and pagination |
| Notifications | In-app notification feed, unread counts, read actions, preferences, and event-driven assignment/status/mention notifications |
| Consistency | Optimistic concurrency, idempotency keys, MongoDB transactions, and durable event processing |
| Developer experience | OpenAPI contracts, generated TypeScript models, protobuf definitions, automated tests, and Docker-based local setup |

## Architecture

### System overview

```mermaid
flowchart TD
    Web[React and TypeScript Web Application] -->|REST /api/v1| Gateway[API Gateway :8088]
    Gateway -->|HTTP| User[User Service :8080]
    Gateway -->|HTTP| Task[Task Service :8081]
    Gateway -->|HTTP| Notification[Notification Service :8082]

    subgraph Persistence[MongoDB replica set]
        UsersDB[(users database)]
        TasksDB[(tasks database)]
        NotificationsDB[(notifications database)]
    end

    User --> UsersDB
    Task --> TasksDB
    Notification --> NotificationsDB
    Task -->|Outbox publisher| NATS[NATS JetStream / DOMAIN_EVENTS]
    NATS -->|Durable consumer| Notification
    Notification -->|Internal recipient access check| Task
```

### Communication model

- **Browser to gateway:** Versioned REST API over HTTP, with bearer-token authentication and refresh-session cookies.
- **Gateway to services:** HTTP forwarding with request policies, bounded timeouts, and authentication checks. The gateway does not use gRPC for its upstream routing.
- **Internal RPC:** User and Task services provide versioned gRPC interfaces with Protocol Buffer contracts.
- **Event-driven communication:** Task Service publishes versioned domain events to NATS JetStream. Notification Service consumes them asynchronously.
- **Persistence:** The local stack uses one MongoDB replica set with separate logical databases for users, tasks, and notifications. Services own their respective data models.

### Event-driven notification lifecycle

```mermaid
sequenceDiagram
    participant Client as Web application
    participant Gateway as API Gateway
    participant Task as Task Service
    participant DB as Tasks database
    participant Bus as NATS JetStream
    participant Notification as Notification Service
    participant NDB as Notifications database

    Client->>Gateway: Perform task mutation
    Gateway->>Task: Forward authorized request
    Task->>DB: Commit domain change, activity and outbox event
    DB-->>Task: Transaction committed
    Task-->>Gateway: Mutation response
    Gateway-->>Client: Success
    Task->>DB: Outbox worker claims pending event
    Task->>Bus: Publish versioned domain event
    Bus-->>Task: Publish acknowledgment
    Task->>DB: Mark outbox event published
    Bus->>Notification: Deliver event to durable consumer
    Notification->>Task: Check current recipient access
    Notification->>NDB: Commit processed marker and notification, if eligible
    Notification-->>Bus: Acknowledge processing
    Client->>Gateway: Fetch notification feed
    Gateway->>Notification: Read recipient-scoped notifications
    Notification-->>Gateway: Notification response
    Gateway-->>Client: Updated feed
```

The outbox and consumer provide retryable, at-least-once processing with idempotent notification persistence. Notification creation is asynchronous and may lag behind a successful task mutation. Duplicate deliveries are handled using processed-event markers and notification upserts; the system does not rely on exactly-once message delivery.

## Services

| Component | Responsibility | Documentation |
| --- | --- | --- |
| API Gateway | Public REST API, routing, JWT validation, CORS, rate limits, API contracts, and telemetry | [Gateway Service](gateway-service/README.md) |
| User Service | User accounts, authentication, token issuance, refresh sessions, email verification, and password recovery | [User Service](user-service/README.md) |
| Task Service | Workspaces, projects, memberships, invitations, tasks, comments, audit records, and domain event publication | [Task Service](task-service/README.md) |
| Notification Service | Durable event consumption, recipient access checks, in-app notification persistence, read state, and preferences | [Notification Service](notification-service/README.md) |
| Web Application | Account, workspace, project, task, and notification workflows through the public API | [Web Application](webapp/README.md) |

The Notification Service currently handles task assignments, task status changes/completions, and comment mentions. Unsupported low-signal events are processed without producing notification noise. Email preferences are represented in the API; external notification delivery channels are not presented as implemented features.

## Technology stack

| Layer | Technology |
| --- | --- |
| Backend | Go 1.26.11, Fiber v2 |
| Internal RPC | gRPC, Protocol Buffers |
| Public API | REST, OpenAPI 3.1 |
| Database | MongoDB 7.0, replica-set transactions |
| Messaging | NATS 2.11, JetStream |
| Frontend | React 19, TypeScript, Vite 8 |
| Routing and server state | React Router 7, TanStack Query 5 |
| Authentication | JWT, rotating refresh sessions, HttpOnly cookies |
| Observability | Structured diagnostics, Prometheus-format metrics, OpenTelemetry/OTLP tracing where configured |
| Testing | Go testing, race detector, Vitest, Testing Library, Playwright, axe-core |
| Code quality and security | gofmt, go vet, ESLint, Prettier, govulncheck, Gitleaks, Trivy |
| Infrastructure | Docker, Docker Compose |
| CI | GitHub Actions |

## Repository structure

```text
Task-Management/
├── .github/
│   └── workflows/
│       └── ci.yml
├── gateway-service/
│   ├── api/                 # Public OpenAPI contract and generated types
│   ├── cmd/                 # Server and contract tooling
│   ├── docs/
│   └── internal/
├── user-service/            # Identity and authentication
├── task-service/            # Workspace and task domain, event publisher
├── notification-service/    # Event consumer and notification domain
├── webapp/                  # React and TypeScript client
│   ├── src/
│   └── scripts/
├── docker-compose.yml       # Integrated development backend
├── LICENSE
└── README.md
```

Service-level source layouts and standalone development instructions are documented in the individual READMEs.

## Getting started

### Prerequisites

- Docker Engine or Docker Desktop with Docker Compose v2.
- Node.js 22 and npm for the frontend (use a Node 22 release supported by the installed Vite version).
- Go 1.26.11 or a compatible toolchain satisfying each service's `go.mod`, for native backend development.
- Make for service-specific quality and generation commands.
- Git for cloning and contributing.

MongoDB and NATS are provided by Docker Compose. Separate local installations are not required for the integrated workflow.

### 1. Clone the repository

```bash
git clone https://github.com/Ishan-Gijavanekar/Task-Management.git
cd Task-Management
```

### 2. Start the backend

```bash
docker compose up -d --build
docker compose ps
```

The stack includes MongoDB, NATS with JetStream enabled, User Service, Task Service, Notification Service, and API Gateway. MongoDB runs as a single-node replica set for transactional operations. The `mongo_data` and `nats_data` volumes retain database and broker data between normal restarts.

Check readiness before using the application:

```bash
curl --fail http://localhost:8088/readyz
curl --fail http://localhost:8082/readyz
```

On Windows PowerShell, use `Invoke-WebRequest` or `curl.exe` instead of the `curl` alias where applicable.

### 3. Start the frontend

In a separate terminal, from the repository root:

```bash
cd webapp
npm ci
npm run dev
```

Open [http://localhost:5173](http://localhost:5173). Register or sign in, create or open a workspace, create a project, and begin managing tasks. The web application runs separately from the root Docker Compose stack.

Vite proxies development API requests to the gateway at `http://localhost:8088`. For another API origin, configure `VITE_API_URL` with the complete public API base, including `/api/v1`.

### 4. Verify the notification workflow

Create a workspace and project with an eligible second member. Assign a task to that member or mention them in a task comment. Sign in as the recipient and check the notification feed after asynchronous processing. Confirm that opening or marking notifications read updates their read state. Use service logs and NATS monitoring if notifications do not appear.

### 5. Stop the environment

From the repository root:

```bash
docker compose down
```

For an intentionally clean reset:

```bash
docker compose down -v
```

**Warning:** The second command deletes both persistent volumes, including local MongoDB data and JetStream state. Do not use it when you need to preserve development data.

## Local endpoints

| Endpoint | Purpose | Host access |
| --- | --- | --- |
| `http://localhost:5173` | Vite web application | Yes, after starting Vite |
| `http://localhost:8088/api/v1` | Public REST API | Yes |
| `http://localhost:8088/openapi.json` | Public OpenAPI specification | Yes |
| `http://localhost:8088/livez` | Gateway liveness | Yes |
| `http://localhost:8088/readyz` | Gateway readiness | Yes |
| `http://localhost:8088/metrics` | Gateway Prometheus-format metrics | Yes |
| `http://localhost:8082/livez` | Notification Service liveness | Loopback only |
| `http://localhost:8082/readyz` | Notification Service readiness | Loopback only |
| `localhost:27019` | MongoDB development port | Loopback only |
| `nats://localhost:4222` | NATS client endpoint | Loopback only |
| `http://localhost:8222` | NATS monitoring | Loopback only |
| `user-service:8080` / `:50051` | User HTTP / gRPC | Compose network |
| `task-service:8081` / `:50052` | Task HTTP / gRPC | Compose network |

The gateway is the supported browser-facing backend entry point. The notification HTTP port is additionally published on loopback for development diagnostics. Internal service endpoints are not a substitute for the versioned public API.

## API overview

The public API uses the `/api/v1` prefix. The following routes are illustrative; consult the [OpenAPI specification](gateway-service/api/openapi.json) for exact operations, payloads, query parameters, errors, and compatibility guarantees.

| Method | Route | Purpose |
| --- | --- | --- |
| POST | `/auth/register` | Register an account |
| POST | `/auth/login` | Authenticate |
| POST | `/auth/refresh` | Rotate the refresh session |
| POST | `/auth/logout` | End the session |
| POST | `/auth/forgot-password` | Start account recovery |
| POST | `/auth/reset-password` | Reset a password |
| POST | `/auth/verify-email` | Verify email ownership |
| GET | `/me` | Read the authenticated account |
| GET | `/users` | List users |
| POST | `/workspaces` | Create a workspace |
| GET / PATCH | `/workspaces/{workspaceId}` | Read or update a workspace |
| GET / POST | `/workspaces/{workspaceId}/projects` | List or create projects |
| GET / POST | `/workspaces/{workspaceId}/tasks` | List or create tasks |
| GET / PATCH / DELETE | `/workspaces/{workspaceId}/tasks/{taskId}` | Task operations |
| GET / POST | `/workspaces/{workspaceId}/tasks/{taskId}/comments` | Task comments |
| GET | `/workspaces/{workspaceId}/audit-events` | Workspace audit history |
| GET | `/notifications` | Notification feed |
| POST | `/notifications/{notificationId}/read` | Mark one owned notification read |
| POST | `/notifications/read` | Mark notifications read |
| GET / PATCH / PUT | `/notification-preferences` | Read or update preferences (see contract for supported methods) |

Notification Service documentation also describes `GET /notifications/unread-count` as the authoritative unread count endpoint. This operation is not yet listed in the inspected gateway OpenAPI specification; consult the service implementation when integrating it.

Protected operations require the access token:

```http
Authorization: Bearer <access_token>
```

Browser refresh sessions use an HttpOnly cookie. Never commit tokens or real credentials.

### API contracts

- Public contract: [`gateway-service/api/openapi.json`](gateway-service/api/openapi.json).
- Generated frontend models: [`gateway-service/api/generated.ts`](gateway-service/api/generated.ts).
- Compatibility baseline: [`gateway-service/api/compatibility-baseline.json`](gateway-service/api/compatibility-baseline.json).
- API conventions: [`gateway-service/docs/api-policy.md`](gateway-service/docs/api-policy.md).
- Internal protobuf definitions are maintained within the User and Task services.

The frontend currently remembers workspaces created or explicitly opened in that browser. A general server-backed workspace-list endpoint is not part of the current public API contract.

## Configuration

The root Compose file supplies local development defaults. For standalone service development, use the service-specific `.env.example` files and configure reachable dependency addresses.

| Component | Configuration reference | Key settings |
| --- | --- | --- |
| Gateway | [Environment example](gateway-service/.env.example) | `PUBLIC_ORIGIN`, `USER_SERVICE_URL`, `TASK_SERVICE_URL`, `NOTIFICATION_SERVICE_URL`, JWT settings |
| User | [Environment example](user-service/.env.example) | MongoDB, JWT, refresh cookies, SMTP, frontend URL |
| Task | [Environment example](task-service/.env.example) | MongoDB, JWT, NATS, internal service token, timeouts |
| Notification | [Environment example](notification-service/.env.example) | MongoDB, NATS, Task Service URL, internal token, JWT, consumer and lifecycle settings |
| Web | [Web README](webapp/README.md) | `VITE_API_URL` |

### Shared configuration

| Variable | Local Compose value or behavior |
| --- | --- |
| `MONGO_URI` | `mongodb://mongo:27017/?replicaSet=rs0` inside Compose |
| `MONGO_DATABASE` | `users`, `tasks`, or `notifications`, according to service |
| `NATS_URL` | `nats://nats:4222` inside Compose |
| `NATS_STREAM` | `DOMAIN_EVENTS` |
| `JWT_SECRET` | Development-only shared signing/verification secret |
| `JWT_ACTIVE_KEY_ID` | `current` |
| `JWT_ISSUER` | `user-service` |
| `INTERNAL_SERVICE_TOKEN` | Development-only credential shared by Task and Notification services |
| `PUBLIC_ORIGIN` | `http://localhost:5173` |
| `TASK_SERVICE_URL` | `http://task-service:8081` inside Compose |
| `NOTIFICATION_SERVICE_URL` | `http://notification-service:8082` inside Compose |
| `CONSUMER_ENABLED` | `true` by default in Notification Service |
| `EVENT_PROCESSING_TIMEOUT` | `30s` by default in Notification Service |

Use consistent JWT settings across the backend. For shared or production environments, replace all development secrets, configure SMTP, enforce HTTPS and secure cookies, protect internal networking, and secure database/broker credentials. Never place secrets in Vite variables; they are bundled into client assets.

## Development and testing

Each backend service is a separate Go module. Run its commands from the corresponding directory. From the repository root, this Bash loop runs the common checks for all four services:

```bash
for service in gateway-service user-service task-service notification-service; do
  (cd "$service" && go vet ./... && go test -race ./... && go build ./...) || exit 1
done
```

Alternatively, run `go vet ./...`, `go test -race ./...`, and `go build ./...` individually inside each service directory.

### Gateway contract checks

From `gateway-service/`:

```bash
make contract
make types-check
# After an intentional compatible OpenAPI change:
make generate
```

### User Service quality checks

From `user-service/`:

```bash
make quality
make test-race
make test-cover
make coverage-check
```

### Notification Service checks

From `notification-service/`:

```bash
go test ./...
go vet ./...
go build ./...
```

Optional MongoDB integration tests require `MONGO_INTEGRATION_URI` to point to an appropriate disposable test instance. Notification tests require replica-set support for transactional persistence. Do not run destructive integration tests against a shared or production database.

### Frontend quality checks

From `webapp/`:

```bash
npm ci
npm run format:check
npm run lint
npm test
npm run build
npx playwright install chromium
npm run test:e2e
```

Frontend tests cover application behavior and browser journeys. The build also enforces compressed asset-size budgets. Refer to the [web application documentation](webapp/README.md) for more details.

## Continuous integration

The repository uses [GitHub Actions](.github/workflows/ci.yml) for push and pull-request verification.

| Area | Current workflow coverage |
| --- | --- |
| Gateway | Formatting, vet, race tests, API compatibility, generated types, and image build |
| User Service | Formatting, vet, race tests, coverage checks, MongoDB integration tests, and vulnerability scanning |
| Task Service | Formatting, vet, race tests, and image build |
| Frontend | Formatting, linting, unit tests, build budgets, and Playwright E2E tests |
| Security | Repository secret scanning with Gitleaks and image vulnerability scanning with Trivy for User, Task, and Gateway images |
| Notification Service | Local verification commands are documented; dedicated CI and image scanning are recommended additions |

The CI badge indicates workflow status, not a guarantee that every service or deployment configuration has been verified.

## Security and reliability

### Authentication and authorization

- Short-lived JWT access tokens and rotating server-side refresh sessions.
- HttpOnly refresh cookies, refresh-token reuse detection, and token-family revocation.
- Role-based workspace access control and project-level visibility checks in domain services.
- Recipient-scoped notification reads and updates, with current resource-access validation before notification persistence.
- Dedicated internal service credential for Task/Notification access checks.
- Request limits, CORS restrictions, rate limits, and bounded upstream calls at the gateway.

### Data consistency

- Entity versions prevent silent overwrites; stale updates return conflict errors.
- Documented write operations accept idempotency keys to guard against duplicate effects.
- Task mutations, activity records, and outbox events commit together in MongoDB transactions.
- Outbox workers use leases and compare-and-set completion for publication claims.
- JetStream durable consumer `notification-service-v1` uses explicit acknowledgments.
- Processed-event markers and notification upserts commit atomically; redelivery does not create another logical notification.
- Malformed events are quarantined with safe error information before acknowledgment.

### Production considerations

The local stack uses a single-node MongoDB replica set, a single NATS instance, and development credentials. Before a production deployment, configure TLS, authenticated/private infrastructure, secret management, backup and restore procedures, resilient service deployment, monitoring and alerting, and verified integration/load tests. The local Compose setup is not a high-availability configuration.

## Observability and troubleshooting

Use service logs and dependency checks to diagnose the integrated environment:

```bash
docker compose ps
docker compose logs --tail=100 api-gateway
docker compose logs --tail=100 task-service
docker compose logs --tail=100 notification-service
docker compose logs --tail=100 nats
```

| Symptom | Checks |
| --- | --- |
| Gateway not ready | Inspect gateway and upstream logs; verify configured service URLs and dependency readiness |
| MongoDB transaction errors | Verify replica-set initialization and the service's MongoDB connection string |
| Notification feed not updating | Check Task outbox publishing, JetStream connectivity, consumer logs, recipient access, and notification preferences |
| Login or authorization failures | Check JWT issuer/key settings, refresh cookie configuration, and frontend origin |
| Frontend API requests fail | Confirm gateway readiness, Vite proxy, `VITE_API_URL`, and CORS configuration |
| Email verification/recovery messages missing | Check User Service SMTP settings; development links may be logged |

The gateway exposes liveness, readiness, metrics, and request IDs. W3C trace context is propagated through HTTP upstream calls, and OTLP tracing can be configured with `OTEL_EXPORTER_OTLP_ENDPOINT` where supported. NATS monitoring is available locally at port `8222`. A successful liveness check only confirms process availability, not full dependency readiness.

## Roadmap

The following are proposed improvements, not claims of currently implemented functionality. New services should be introduced when their independent scaling, ownership, or operational requirements justify a separate boundary.

| Priority | Initiative | Objective |
| --- | --- | --- |
| P0 | Notification Service CI and contract alignment | Add dedicated build, tests, security scans, and complete notification API contract coverage |
| P0 | Integrated testing and production hardening | Validate full event flows, failure recovery, secrets, backups, and deployment readiness |
| P0 | Workspace discovery | Add server-backed workspace listing and reliable cross-device workspace navigation |
| P1 | Realtime updates | Push task and notification changes through SSE or WebSockets |
| P1 | Notification delivery expansion | Add email delivery, templates, delivery attempts, retry policies, and channel preferences |
| P1 | Search | Introduce workspace-scoped full-text search across projects, tasks, and comments |
| P1 | File and attachment management | Support object storage, authorized uploads/downloads, and attachment lifecycle management |
| P1 | Scheduling and automation | Add recurring tasks, due-date reminders, and configurable workflow triggers |
| P2 | Reporting and analytics | Project progress, team workload, throughput, and historical reporting |
| P2 | Integration and webhook support | Signed outgoing webhooks and external developer integrations |
| P2 | Operational platform | Distributed metrics dashboards, alerting, deployment automation, and load testing |

## Contributing

1. Fork or clone the repository and create a focused feature branch.
2. Keep changes within the owning service and preserve domain boundaries.
3. Update relevant tests and documentation alongside behavior changes.
4. For public API changes, update the OpenAPI contract, regenerate types, and verify compatibility.
5. For event contract changes, preserve version compatibility and verify publisher/consumer behavior under retry and redelivery.
6. Run the applicable formatting, test, lint, and build checks before opening a pull request.
7. Describe the change, testing performed, and any migration or configuration impact in the pull request.

Report bugs and propose enhancements through [GitHub Issues](https://github.com/Ishan-Gijavanekar/Task-Management/issues). Do not include credentials, tokens, private data, or sensitive logs in public reports.

## Documentation

| Document | Description |
| --- | --- |
| [API Gateway](gateway-service/README.md) | Public API, proxy policies, contract tooling, and gateway configuration |
| [User Service](user-service/README.md) | Identity, authentication, sessions, and user data |
| [Task Service](task-service/README.md) | Workspace and task domain, permissions, persistence, and RPC |
| [Notification Service](notification-service/README.md) | Event processing, notification APIs, configuration, and reliability |
| [Web Application](webapp/README.md) | Frontend architecture, development commands, and deployment |
| [Public OpenAPI contract](gateway-service/api/openapi.json) | Canonical HTTP API definitions |
| [API policy](gateway-service/docs/api-policy.md) | Compatibility, pagination, retries, and error conventions |
| [Authorization matrix](task-service/docs/authorization.md) | Workspace and task permission rules |

## License

Licensed under the [MIT License](LICENSE).

Copyright (c) 2026 Ishan Gijavanekar.
