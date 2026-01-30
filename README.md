# WhatsApp Go+NATS Architecture

A high-performance, hybrid architecture for WhatsApp messaging using **Go (Golang)** and **NATS JetStream**, generated and managed with the **Kthulu CLI**.

## 🏗 Architecture

This project implements a decoupled microservices architecture designed for high throughput and reliability:

### Inbound Flow (WhatsApp -> You)
1.  **Ingress Service** (`cmd/ingress`):
    *   Receives HTTP Webhooks from WhatsApp.
    *   **Security**: Validates `X-Hub-Signature-256` using `APP_SECRET`.
    *   **Performance**: Publishes raw payload to NATS `whatsapp.inbound` stream and returns `200 OK` immediately (<50ms).
2.  **Inbound Worker** (`cmd/worker_inbound`):
    *   Consumes from `whatsapp.inbound`.
    *   Parses JSON and executes business logic.
    *   Manually Acks message upon success.

### Outbound Flow (You -> WhatsApp)
1.  **Dispatcher Service** (`cmd/dispatcher`):
    *   Exposes internal API for sending messages.
    *   **Fast Path**: Attempts direct HTTP send via `wapikit`.
    *   **Resilience**: On transient error (HTTP 429/5xx), publishes to NATS `whatsapp.outbound.retry` stream.
2.  **Recovery Worker** (`cmd/worker_recovery`):
    *   Consumes from `whatsapp.outbound.retry`.
    *   **Backoff**: Implements exponential backoff strategy using NATS `NakWithDelay`.
    *   Retries sending the message.

## 🚀 Getting Started

### Prerequisites
- Go 1.24+
- Docker & Docker Compose
- NATS Server (if running locally without Docker)

### Running with Docker (Recommended)

The entire stack is dockerized.

```bash
docker-compose up --build
```

This starts:
- NATS Server (JetStream enabled)
- Ingress (:8080)
- Dispatcher (:8081)
- Inbound Worker
- Recovery Worker

### Running Locally

1.  **Start NATS Server**:
    ```bash
    nats-server -js
    ```

2.  **Run Services**:
    ```bash
    # Terminal 1: Ingress
    export NATS_URL=nats://localhost:4222
    export APP_SECRET=mysecret
    go run cmd/ingress/main.go

    # Terminal 2: Inbound Worker
    export NATS_URL=nats://localhost:4222
    go run cmd/worker_inbound/main.go

    # Terminal 3: Dispatcher
    export NATS_URL=nats://localhost:4222
    go run cmd/dispatcher/main.go

    # Terminal 4: Recovery Worker
    export NATS_URL=nats://localhost:4222
    go run cmd/worker_recovery/main.go
    ```

## 🧪 Testing

Run the integration tests to verify the full flow:

```bash
go test -v ./tests/...
```

## 🧰 Development Tools (Kthulu)

The **Kthulu CLI** provides advanced runtime and debugging tools:

### Debug Monitor (TUI)
Monitor HTTP requests, DB queries, and logs in a real-time dashboard (like Laravel Telescope) for any service:

```bash
# Monitor Ingress
kthulu debug --cmd="go run cmd/ingress/main.go"

# Monitor Dispatcher
kthulu debug --cmd="go run cmd/dispatcher/main.go"
```

### AI Coding Assistant
Launch the AI-powered TUI for context-aware help:

```bash
kthulu coder
```

### Project Status
View project health and module status:

```bash
kthulu status
```

## 🛠 Project Structure

- `cmd/`: Application entrypoints (Microservices).
- `internal/nats`: NATS infrastructure code (Connection, Streams).
- `pkg/wapikit`: Mock WhatsApp API library.
- `docs/`: Documentation (Requirements).
- `kthulu-plan.yaml`: Kthulu project definition.

## 🏷 Kthulu Framework

This project was scaffolded using the Kthulu CLI. Components are tagged for Kthulu analysis:
- `// @kthulu:service:*`
- `// @kthulu:worker:*`
- `// @kthulu:infrastructure:*`
