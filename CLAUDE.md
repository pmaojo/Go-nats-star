# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is `whatsapp-arch`, a high-performance, hybrid architecture for WhatsApp messaging using **Go (Golang)** and **NATS JetStream**. It consists of decoupled microservices (Ingress, Dispatcher, Workers).

## Essential Commands

### Building
```bash
make build
# Builds all services to bin/ directory:
# - bin/ingress
# - bin/dispatcher
# - bin/worker_inbound
# - bin/worker_recovery
# - bin/simulation
```

### Running
```bash
make run
# Starts the entire stack using Docker Compose
```

### Testing
```bash
go test -v ./tests/...
```

### Benchmarking / Simulation
```bash
make bench
# Runs the default simulation scenario

# Custom Aggressive Benchmark (Stress Mode)
./bin/simulation -mode stress -rps 2000 -duration 30s
```

### Code Quality
```bash
make lint
make fmt
```

### Dependencies
```bash
make deps
```

## Architecture

- **Ingress** (`cmd/ingress`): Receives Webhooks, publishes to `whatsapp.inbound`.
- **Dispatcher** (`cmd/dispatcher`): Sends messages. Fast path (HTTP) -> Fallback (NATS `whatsapp.outbound.retry`).
- **Inbound Worker** (`cmd/worker_inbound`): Processes inbound messages.
- **Recovery Worker** (`cmd/worker_recovery`): Retries failed outbound messages.

## Project Structure
- `cmd/`: Application entrypoints.
- `internal/nats`: NATS infrastructure code.
- `pkg/wapikit`: Mock WhatsApp API library.
- `tests/`: Integration tests.
- `Makefile`: Build and run automation.
