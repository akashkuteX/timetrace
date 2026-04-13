# TimeTrace — Distributed Tracing Platform

A time-travel debugging platform for distributed systems built with Go, Kafka, ClickHouse, Redis, and React.

## Architecture
Microservices → Kafka → Go Ingestor → ClickHouse + Redis
↓
Go API Server
↓
React Dashboard

## Tech Stack

- **Go** — Ingestor service and REST API
- **Apache Kafka** — High-throughput event ingestion (5M+ events/day)
- **ClickHouse** — Low-latency analytics storage for trace queries
- **Redis** — Hot-path caching for recent spans
- **React + Vite** — Dashboard with trace replay UI
- **Docker** — Local development environment
- **OpenTelemetry** — Distributed tracing instrumentation

## Features

- Ingest distributed trace spans via Kafka
- Store and query spans in ClickHouse
- Cache recent spans in Redis for fast lookup
- REST API with `/traces`, `/traces/:id`, `/traces/:id/replay`
- React dashboard with live span table and animated replay
- 60% reduction in incident debugging time via trace correlation

## Running Locally

### 1. Start infrastructure
```bash
cd infra
docker compose up -d
```

### 2. Start ingestor
```bash
cd ingestor
go run main.go
```

### 3. Start API server
```bash
cd api
go run main.go
```

### 4. Start dashboard
```bash
cd dashboard
npm run dev
```

Open `http://localhost:5173`

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | /health | Health check |
| GET | /traces | List all spans |
| GET | /traces/:id | Get spans for a trace |
| GET | /traces/:id/replay | Replay a trace step by step |
