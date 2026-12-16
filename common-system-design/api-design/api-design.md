# API Design

In system design interviews, you define how clients interact with your system during the API / System Interface step. Most interviewers do not expect perfection here; they want to see that you can design a reasonable, clean API and move on to the deeper architectural challenges (unless you are interviewing for frontend, product, or junior roles where API details carry more weight).

---

## API Types

You typically choose between three main API protocols:

1. **REST (Representational State Transfer)**: Uses standard HTTP methods (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`) to manipulate resources identified by URLs. Maps naturally to CRUD operations and HTTP semantics. **Default to REST** unless you have a specific reason not to.
2. **GraphQL**: Uses a single endpoint with a query language so clients specify the exact shape of data they need. Useful when diverse clients (e.g., mobile app vs. web dashboard) face over-fetching or under-fetching with fixed REST endpoints.
3. **RPC (Remote Procedure Call)**: Action-oriented protocols like **gRPC** (using Protocol Buffers and HTTP/2) or Apache Thrift. Ideal for high-performance, type-safe, internal service-to-service communication (e.g., `checkPermission(userId, resource)`).

*(For real-time features like notifications, chat, or live updates, use persistent/streaming protocols like WebSockets or Server-Sent Events (SSE) rather than standard request/response APIs.)*

```mermaid
flowchart TD
    Q1{"Is the API client-facing\nor internal?"}
    Q1 -->|"Internal"| RPC["RPC (gRPC / Protobuf)"]
    Q1 -->|"Client facing"| Q2{"Is over- or under-fetching\na concern?"}
    Q2 -->|"Yes"| GQL["GraphQL"]
    Q2 -->|"No"| REST["REST (Default)"]

    classDef client fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    classDef gateway fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    classDef service fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    classDef worker fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    classDef cache fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    classDef db fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    classDef queue fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
    classDef success fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    classDef alert fill:#e11d48,stroke:#881337,color:#ffffff,stroke-width:2px
    class Q1 client
    class RPC,Q2,GQL,REST service
```

---

## REST

### Resource Modeling
- Model **things (nouns)** in your system, not actions (e.g., `/events`, `/venues`, `/tickets`, `/bookings`, not `/bookTicket`).
- Use **plural nouns** (`events`, `bookings`, `tickets`).
- Example (Ticketmaster):
  - `GET /events` - Get all events
  - `GET /events/{id}` - Get a specific event
  - `GET /venues/{id}` - Get a specific venue
  - `GET /events/{id}/tickets` - Get available tickets for an event
  - `POST /events/{id}/bookings` - Create a new booking for an event
  - `GET /bookings/{id}` - Get a specific booking
- **Nested path vs. query parameter**:
  - Use **path parameters** / nested resources when the parent relationship is **required** (`/events/{id}/tickets`).
  - Use **query parameters** when filtering is **optional** (`/tickets?event_id=123&section=VIP`).

### HTTP Methods & Idempotency
- **`GET`**: Retrieve data without modifying state. Safe and **idempotent**.
- **`POST`**: Create a new resource. **Neither safe nor idempotent** (retrying creates duplicates unless guarded with an idempotency key).
- **`PUT`**: Replace an entire resource (or create if absent). **Idempotent** by contract.
- **`PATCH`**: Partially update a resource. **Not guaranteed idempotent** (e.g., "set email to X" is idempotent; "append to list" is not).
- **`DELETE`**: Remove a resource. **Idempotent** by contract (repeated calls leave the resource deleted, even if the first returns `204` and subsequent calls return `404`).

### Passing Data to APIs
- **Path parameters** (`/events/123`): Structural; required to identify the target resource.
- **Query parameters** (`/events?city=NYC&date=2024-01-01&page=2&limit=20`): Modifiers; optional filtering, sorting, and pagination.
- **Request body**: Core payload for creating/updating complex or sensitive data (`POST /events/123/bookings?notify=true` with `{ "tickets": [...], "payment_method": "credit_card" }`).

### Returning Data
- **Status codes**: `200` (OK), `201` (Created), `204` (No Content), `400` (Bad Request), `401` (Unauthorized / auth required), `403` (Forbidden), `404` (Not Found), `429` (Too Many Requests), `500` (Server Error). Understanding `4xx` (client error) vs. `5xx` (server error) matters most.

---

## GraphQL

GraphQL solves over-fetching and under-fetching by consolidating endpoints into a single `/graphql` endpoint where the client specifies exact fields:

```graphql
query {
  event(id: "123") {
    name
    date
    venue {
      name
      address
    }
    tickets {
      section
      price
      available
    }
  }
}
```

### Schema Design & Trade-offs
```graphql
type Event {
  id: ID!
  name: String!
  date: DateTime!
  venue: Venue!
  tickets: [Ticket!]!
}

type Venue {
  id: ID!
  name: String!
  address: String!
}

type Query {
  event(id: ID!): Event
  events(limit: Int, after: String): [Event!]!
}
```
- **When to use**: Diverse clients (mobile vs. web) with different data needs, or frontend teams iterating rapidly without backend endpoint changes.
- **Gotchas**:
  - **N+1 Query Problem**: Querying 100 events and resolving `venue` per event can trigger `1 + 100 = 101` DB queries unless solved with batching / **DataLoader** patterns.
  - **Field-level Authorization**: Auth must be enforced at the resolver/field level rather than only at the endpoint level.
  - Added complexity in query parsing, validation, and HTTP caching compared to REST.

---

## RPC (gRPC / Protobuf)

RPC is action-oriented rather than resource-oriented:

```protobuf
service TicketService {
  rpc GetEvent(GetEventRequest) returns (Event);
  rpc CreateBooking(CreateBookingRequest) returns (Booking);
  rpc GetAvailableTickets(GetTicketsRequest) returns (TicketList);
}

message GetEventRequest {
  string event_id = 1;
}

message Event {
  string id = 1;
  string name = 2;
  int64 date = 3;
  Venue venue = 4;
}
```

- **Why use gRPC**: Binary serialization (Protobuf) + HTTP/2 multiplexing makes it faster than JSON-over-HTTP, provides compile-time type safety across polyglot services, and supports bidirectional streaming.
- **When to use in interviews**: Keep public client-facing APIs in REST (or GraphQL) and note that internal microservice-to-microservice calls communicate over gRPC.

---

## Nine API Design Principles

1. **Design around resources, not actions**: Use `GET /users/{id}/bookings` and `POST /payments`, not `/getUserBookings` or `/processPayment`.
2. **Be consistent everywhere**: Keep naming, query parameters (`status` vs. `state`), and response shapes uniform across endpoints.
3. **Follow the principle of least surprise**: Honor HTTP semantics (`GET` never mutates; `200` does not wrap `"success": false`).
4. **Keep the API stateless**: Carry auth tokens, parameters, and payloads on each request so any stateless server can handle it.
5. **Make retries safe**: Use idempotency keys on non-idempotent `POST` operations like payments and bookings.
6. **Paginate anything that can grow**: Paginate every collection endpoint from day one and enforce a max `limit`.
7. **Secure every endpoint by default**: Require authentication by default, verify resource-level authorization, and apply rate limiting.
8. **Evolve without breaking clients**: Adding fields is safe; renaming/removing fields requires versioning (mobile clients stay on old versions for years).
9. **Make errors actionable**: Return proper `4xx`/`5xx` status codes with a machine-readable error code and human-readable message.

---

## Common API Patterns

### Pagination
- **Offset-based** (`/events?offset=20&limit=10`): Simple, supports jumping to arbitrary pages, but suffers from duplicates/skipped rows when new records are inserted mid-pagination.
- **Cursor-based** (`/events?cursor=cmd9atj3p000007ky19w1dpy2&limit=10`): Uses an encoded pointer (ID or timestamp) to the last seen record. Stable under real-time inserts and scales cleanly on large datasets.

### Filtering and Sorting
- Use consistent query parameters: `/events?city=NYC&status=upcoming&sort=-date` (leading `-` for descending).

### Idempotency Keys
- Prevent duplicate writes when clients retry timed-out `POST` requests:
  ```http
  POST /events/123/bookings
  Idempotency-Key: 8e03978e-740c-4c2e-abd1-52f427d5c177

  { "tickets": [{"section": "VIP", "quantity": 2}] }
  ```
- The server stores the `Idempotency-Key` alongside the first response; retries with the same key return the stored response without re-executing the booking or double-charging.

### Consistent Error Responses
- Use a uniform error envelope across all endpoints so clients handle errors once:
  ```json
  {
    "error": {
      "code": "SEAT_UNAVAILABLE",
      "message": "Section VIP has only 1 seat remaining"
    }
  }
  ```

### Versioning Strategies
- **URL Versioning** (`/v1/events`, `/v2/events`): Explicit, easy to test and route. Preferred default in interviews.
- **Header Versioning** (`Accept-Version: v2`): Cleaner URLs, harder to inspect/test quickly.

---

## Security Considerations

- **Authentication (AuthN) vs. Authorization (AuthZ)**:
  - **AuthN**: Verifies who the caller is (e.g., valid JWT).
  - **AuthZ**: Verifies whether that authenticated caller owns or can act on the target resource (e.g., John can cancel his own booking, not someone else's).
- **API Keys vs. JWT**:
  - **API Keys** (`Authorization: Bearer sk_live_...`): Best for server-to-server or 3rd-party developer access.
  - **JWT (JSON Web Tokens)**: Signed stateless tokens (`user_id`, `role`, `exp`) ideal for web/mobile user sessions without requiring a session DB lookup on every gateway hop.
- **Role-Based Access Control (RBAC)**: Assign permissions to roles (`customer`, `venue_manager`, `admin`) and enforce both valid JWT and role/ownership on protected routes.
- **Rate Limiting & Throttling**: Enforce per-user, per-IP, and endpoint-specific limits at the API Gateway or middleware; return `429 Too Many Requests` (with `Retry-After`) when exceeded.
