# API Design End-to-End Hands-On Lab (Staff / EM Full-Stack)

Zero-dependency, runnable local lab in **Go (`go` 1.27.5 - primary service language)** and **Python 3 + SQLite (`server.py`)**. No Docker, Postgres, or Redis setup required.

---

## 0. Storage & Software Needed on Your Mac M4 Mini (Verified on This Machine)

Verified local specs:
- **Chip & Memory**: `Apple M4`, `24 GB` RAM (`25,769,803,776` bytes) - plenty of RAM for running backend services locally.
- **OS**: `macOS 27.0.1` (`Build 26A434`).
- **Disk (`/System/Volumes/Data`)**: `460 Gi` total, `423 Gi` used, **`12 Gi` available (`98%` capacity)**.

Because only **`12 Gi`** is currently free, choose your setup tier carefully:

| Setup Tier | Extra Disk Needed | RAM Used | Software Status on Your Mac | Best For |
| :--- | :--- | :--- | :--- | :--- |
| **Tier 1: This Lab (Go + Python, Zero Docker)** | **~240 MB** (`go` 1.27.5) + ~0 MB (`python3`) | **< 50 MB** | **Installed**: `go` (`/opt/homebrew/bin/go`), `python3`, `sqlite3`, `node`, `npm`, `swift`, `curl`, `git` | Practicing production-style Go services (goroutines, `sync.Mutex`, `net/http`, race detector `-race`), REST, pagination, `Idempotency-Key`, JWT, RBAC, `429` rate limiting, GraphQL N+1 vs. DataLoader, and Swift `URLSession`. |
| **Tier 2: Native Homebrew (Optional)** | **~300-600 MB** total | **< 500 MB** | **Not yet installed**: `redis-server`, `psql` (Postgres), `protoc`, `grpcurl` (install via `/opt/homebrew/bin/brew`) | Practicing real Redis `XADD`/`XREAD`, real Postgres transactions/indexes, and real `.proto` gRPC calls without VM disk overhead. |
| **Tier 3: Containers (Docker / OrbStack + Kafka)** | **Free 25-40 GiB first** | **2-6 GB** | **Not installed**: `docker`, `orbctl` | Only needed if you want multi-container Kafka/Flink clusters. Do **not** install Docker Desktop while `/System/Volumes/Data` has only `12 Gi` free (98% full). |

### Exact Commands for Tier 2 (Optional, Only If You Want Real Redis / Postgres / gRPC)
```bash
# 1. Real Redis + Postgres (no Docker VM overhead)
brew install redis postgresql@17

# 2. Real gRPC / Protobuf inspection tools
brew install protobuf grpcurl
```

---

## Tool Basics & Interview Purpose (Quick Reference)

Simple, realistic summary of what each tool does, the basic command to use it, and **why you bring it up in an interview**:

| Tool | What It Is (Simple) | Basic Local Command | Why Mention It in Interviews |
| :--- | :--- | :--- | :--- |
| **`go` (Golang 1.27.5)** | #1 language for cloud-native microservices, API gateways, and gRPC backends. | `go run server.go` / `go test -race -v ./...` | Fast, compiled, goroutine concurrency, `sync.Mutex`, `context` timeouts, single binary deployment. |
| **`python3` / `node`** | Lightweight backend runtime to build REST, GraphQL, or SSE APIs fast. | `/opt/homebrew/bin/python3 server.py` | Stateless API / service tier that scales horizontally behind an API Gateway. |
| **`sqlite3`** | Single-file relational SQL database built into macOS & Python. | `sqlite3 ticketmaster.db ".tables"` | Great for local testing of schemas, indexes, and ACID transactions without DB server setup. |
| **`curl`** | CLI HTTP client to send `GET`/`POST`/`DELETE` requests with headers & JSON. | `curl -i -H "Authorization: Bearer $TOKEN" http://127.0.0.1:8080/v1/events` | Proves exact HTTP status codes (`201`, `401`, `403`, `409`, `429`), headers (`Idempotency-Key`), and payloads. |
| **`swift` (`URLSession`)** | Native iOS networking stack for REST, SSE, and JWT-authenticated calls. | `swift run` (or Xcode app) | Shows full-stack ownership: client generates `Idempotency-Key` once per tap and honors `Retry-After` on `429`. |
| **`postgresql@17` (`psql`)** | Production relational database (ACID, joins, foreign keys, row locks). | `psql -d mydb -c "SELECT * FROM bookings;"` | Default system of record for structured entities (`users`, `events`, `bookings`, `chats`, `messages`). |
| **`redis` (`redis-server` / `redis-cli`)** | Ultra-fast in-memory key-value, counter, and stream store (`< 1ms`). | `redis-cli SET key val EX 60` / `XADD` / `XREAD` | Used for `Idempotency-Key` cache, sliding-window rate limiting (`429`), cardinality sets, and SSE token stream buffers (`Redis Streams`). |
| **`protobuf` (`protoc`) + `grpcurl`** | Binary schema compiler (`protoc`) + CLI client for gRPC (`grpcurl`, like `curl` for gRPC). | `grpcurl -plaintext localhost:50051 list` | Internal microservice-to-microservice calls over HTTP/2 + binary Protobuf (faster & type-safe vs. JSON REST). |
| **`docker` / `orbctl`** | Runs isolated containers (Postgres, Redis, Kafka) reproducibly. | `docker compose up -d` | Reproduces multi-service distributed systems locally (only use after freeing 25-40 GiB disk). |
| **`kafka`** | Durable, partitioned distributed event log for high-throughput writes. | *(Runs via Docker/Homebrew)* | Buffers massive write spikes (e.g., 5M metrics/sec) and decouples ingestion from consumers / Flink. |

### 3-Sentence Interview Cheat Sheet
- **Client <-> API Gateway**: Use **REST + JSON** (`curl` / `URLSession`) with **JWT**, **cursor pagination**, and **Idempotency-Key**; switch to **GraphQL** only if mobile vs. web over/under-fetching hurts, and use **DataLoader** to prevent N+1 queries.
- **Data & Speed**: Use **Postgres** as the durable source of truth and **Redis** in front for `< 1ms` rate limiting, idempotency cache, or **Redis Streams** (`XADD`/`XREAD`) for resumable SSE.
- **Internal & Async**: Use **gRPC + Protobuf** for fast internal service-to-service calls, and **Kafka** when you need to absorb bursty high-volume writes asynchronously.

---

## 1. Run Automated Verification First (10 Seconds)

**Option A - Go (Primary Service Language, with Race Detector):**
```bash
cd common-system-design/api-design/hands-on/go
/opt/homebrew/bin/go test -race -v ./...
```

**Option B - Python 3 + SQLite:**
```bash
/opt/homebrew/bin/python3 common-system-design/api-design/hands-on/verify_all.py
```

Both suites run 8 end-to-end tests covering:
1. REST filtering & sorting (`/v1/events?city=NYC&sort=-date`)
2. Cursor-based pagination stability
3. URL versioning (`/v1/events` vs. `/v2/events`)
4. `Idempotency-Key` preventing double-bookings on `POST` retries
5. Consistent error envelope (`409 SEAT_UNAVAILABLE`)
6. AuthN (`401`) vs. AuthZ ownership & RBAC (`403`) + idempotent `DELETE` (`204 -> 404`)
7. Rate limiting (`429 RATE_LIMITED` + `Retry-After`)
8. GraphQL N+1 (`9` SQL queries) vs. DataLoader batching (`2` SQL queries)

---

## 2. Start the Interactive Local Server

**Go server (recommended):**
```bash
cd common-system-design/api-design/hands-on/go
/opt/homebrew/bin/go run server.go
```

**Or Python server:**
```bash
API_LAB_VERBOSE=1 /opt/homebrew/bin/python3 common-system-design/api-design/hands-on/server.py
```

Server listens on `http://127.0.0.1:8080` (same endpoints & `curl` walkthrough below work on both).

---

## 3. Step-by-Step `curl` Walkthrough (Basics -> Staff/EM)

### Step A: REST Resource Modeling, Filtering & Sorting
```bash
# 1. List upcoming events in NYC sorted newest-first
curl -s "http://127.0.0.1:8080/v1/events?city=NYC&sort=-date&limit=3" | python3 -m json.tool

# 2. Nested required resource + optional filter
curl -s "http://127.0.0.1:8080/v1/events/1/tickets?section=VIP" | python3 -m json.tool
```

### Step B: Cursor-Based Pagination vs. Offset
```bash
# Page 1
curl -s "http://127.0.0.1:8080/v1/events?limit=3" | python3 -m json.tool

# Page 2 (pass next_cursor from Page 1)
curl -s "http://127.0.0.1:8080/v1/events?cursor=<NEXT_CURSOR>&limit=3" | python3 -m json.tool
```

### Step C: URL Versioning Without Breaking Old Clients
```bash
curl -s "http://127.0.0.1:8080/v1/events?limit=2" | python3 -m json.tool
curl -s "http://127.0.0.1:8080/v2/events?limit=2" | python3 -m json.tool
```

### Step D: JWT Authentication (AuthN) & RBAC (AuthZ)
```bash
# Get JWT for a customer
TOKEN=$(curl -s -X POST http://127.0.0.1:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"user_id":"user_1","role":"customer"}' | python3 -c "import sys,json; print(json.load(sys.stdin)['token'])")

# Customer tries to create an event -> 403 FORBIDDEN (RBAC)
curl -i -X POST http://127.0.0.1:8080/v1/events \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Secret Show","city":"NYC"}'
```

### Step E: Idempotency-Key & Consistent Error Envelopes
```bash
# First booking attempt -> 201 Created
curl -i -X POST http://127.0.0.1:8080/v1/events/1/bookings \
  -H "Authorization: Bearer $TOKEN" \
  -H "Idempotency-Key: tap-1111-2222" \
  -H "Content-Type: application/json" \
  -d '{"section":"VIP","quantity":2}'

# Exact retry with same Idempotency-Key -> 201 + X-Idempotent-Replay: true (NO double booking)
curl -i -X POST http://127.0.0.1:8080/v1/events/1/bookings \
  -H "Authorization: Bearer $TOKEN" \
  -H "Idempotency-Key: tap-1111-2222" \
  -H "Content-Type: application/json" \
  -d '{"section":"VIP","quantity":2}'

# Trigger SEAT_UNAVAILABLE error envelope
curl -i -X POST http://127.0.0.1:8080/v1/events/1/bookings \
  -H "Authorization: Bearer $TOKEN" \
  -H "Idempotency-Key: tap-3333-4444" \
  -H "Content-Type: application/json" \
  -d '{"section":"VIP","quantity":99}'
```

### Step F: GraphQL N+1 Problem vs. DataLoader Batching
```bash
# Naive resolver: executes 1 + 8 = 9 SQL queries
curl -s -X POST http://127.0.0.1:8080/graphql \
  -H "Content-Type: application/json" \
  -d '{"mode":"naive","limit":8}' | python3 -m json.tool

# DataLoader batched resolver: executes 2 SQL queries total
curl -s -X POST http://127.0.0.1:8080/graphql \
  -H "Content-Type: application/json" \
  -d '{"mode":"dataloader","limit":8}' | python3 -m json.tool
```

---

## 4. iOS Client Pairing (`URLSession` + `Idempotency-Key` + `429` Retry)

How your iOS app pairs with this backend in production:

```swift
import Foundation

struct APIErrorEnvelope: Decodable {
    struct Body: Decodable {
        let code: String
        let message: String
    }
    let error: Body
}

final class BookingAPIClient {
    private let baseURL = URL(string: "http://127.0.0.1:8080")!
    private let session: URLSession = .shared

    // Generate idempotencyKey ONCE per user tap, and reuse it across automatic retries
    func createBooking(
        eventId: Int,
        section: String,
        quantity: Int,
        jwt: String,
        idempotencyKey: String = UUID().uuidString,
        attempt: Int = 1
    ) async throws -> Data {
        var req = URLRequest(url: baseURL.appendingPathComponent("v1/events/\(eventId)/bookings"))
        req.httpMethod = "POST"
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        req.setValue("Bearer \(jwt)", forHTTPHeaderField: "Authorization")
        req.setValue(idempotencyKey, forHTTPHeaderField: "Idempotency-Key")
        req.httpBody = try JSONSerialization.data(withJSONObject: [
            "section": section,
            "quantity": quantity
        ])

        let (data, response) = try await session.data(for: req)
        guard let http = response as? HTTPURLResponse else { throw URLError(.badServerResponse) }

        if http.statusCode == 429, attempt < 3 {
            let retryAfter = TimeInterval(http.value(forHTTPHeaderField: "Retry-After") ?? "1") ?? 1
            try await Task.sleep(nanoseconds: UInt64(retryAfter * 1_000_000_000))
            return try await createBooking(
                eventId: eventId,
                section: section,
                quantity: quantity,
                jwt: jwt,
                idempotencyKey: idempotencyKey,
                attempt: attempt + 1
            )
        }

        if (400...599).contains(http.statusCode) {
            let envelope = try? JSONDecoder().decode(APIErrorEnvelope.self, from: data)
            throw NSError(
                domain: "BookingAPI",
                code: http.statusCode,
                userInfo: [NSLocalizedDescriptionKey: envelope?.error.code ?? "HTTP_\(http.statusCode)"]
            )
        }

        return data
    }
}
```
