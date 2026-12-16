# API Gateway

## What Is an API Gateway?

Think of an API Gateway as the front desk at a luxury hotel. Just as hotel guests do not need to know where the housekeeping office or maintenance room is located, clients should not need to know about the internal structure of your microservices.

An API Gateway serves as a single entry point for all client requests, managing and routing them to appropriate backend services. As monolithic applications were broken down into smaller, specialized microservices, a centralized point of control became necessary so clients do not have to track and communicate with multiple internal services directly.

API gateways are thin, relatively simple components that serve a clear purpose.

---

## Core Responsibilities

- **Primary function**: **Request routing** - determining which backend service should handle each incoming request.
- **Cross-cutting middleware**: Authentication, rate limiting, caching, SSL termination, and related edge concerns.

---

## Tracing a Request

Incoming requests arrive at the API Gateway (usually over HTTP, or gRPC/other protocols), pass through configured middleware, and are routed to the appropriate backend service:

```mermaid
flowchart LR
    Client["Client\n(HTTP / gRPC)"] -->|"1. Request"| GW["API Gateway\nValidate + Middleware\n(Auth, Rate Limit, SSL)"]
    GW -->|"2. Check Cache\n(Optional)"| Cache[("Cache\n(Memory / Redis)")]
    GW -->|"3. Route (/users/*, /orders/*)"| SvcA["User Service\n:8080"]
    GW -->|"3. Route"| SvcB["Order Service\n:8081"]
    GW -->|"3. Route (gRPC / HTTP)"| SvcC["Payment Service\n:8082"]
    SvcA -->|"4. Response + Transform"| GW
    GW -->|"5. JSON Response"| Client

    style Client fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    style GW fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style Cache fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    style SvcA fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    style SvcB fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    style SvcC fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
```

### Step-by-Step Request Flow

1. **Request Validation**: Checks that the request URL is valid, required headers (such as an API key) are present, and the request body matches the expected format. Rejecting malformed requests early saves backend services from wasted work.
2. **Middleware**: Common middleware tasks include:
   - Authenticate requests using JWT tokens
   - Limit request rates to prevent abuse
   - Terminate SSL connections
   - Log and monitor traffic
   - Compress responses
   - Handle CORS headers
   - Whitelist/blacklist IPs
   - Validate request sizes
   - Handle response timeouts
   - Version APIs
   - Throttle traffic
   - Integrate with service discovery
   *(In system design interviews, authentication, rate limiting, and IP filtering are the most relevant. Simply note: "I'll add an API Gateway to handle routing and basic middleware" and move on.)*
3. **Routing**: Maps incoming requests to backend services using URL paths, HTTP methods, query parameters, and headers:
   ```yaml
   routes:
     - path: /users/*
       service: user-service
       port: 8080
     - path: /orders/*
       service: order-service
       port: 8081
     - path: /payments/*
       service: payment-service
       port: 8082
   ```
4. **Backend Communication**: Translates protocols when needed (e.g., external HTTP to internal gRPC), allowing internal services to use efficient binary formats without exposing that to clients.
5. **Response Transformation**: Converts internal backend responses into the format requested by the client:
   ```text
   Client sends HTTP GET /users/123/profile
   -> API Gateway translates to internal gRPC: userService.getProfile({ userId: "123" })
   -> API Gateway returns JSON over HTTP: { "userId": "123", "name": "John Doe", "email": "john@example.com" }
   ```
6. **Caching (Optional)**: Caches responses for frequently accessed, non-user-specific endpoints that change infrequently:
   - **Full Response Caching**: Cache entire responses for hot endpoints.
   - **Partial Caching**: Cache infrequently changing parts of responses.
   - **Cache Invalidation**: TTL-based or event-based invalidation, stored in memory or a distributed cache like Redis.

---

## Scaling an API Gateway

```mermaid
flowchart TB
    Users["Global Users"] -->|"GeoDNS"| LB["Load Balancer\n(AWS ELB / NGINX)"]
    LB --> GW1["API Gateway 1\n(Stateless)"]
    LB --> GW2["API Gateway 2\n(Stateless)"]
    GW1 --> Svc1["Backend Instances"]
    GW2 --> Svc1

    style Users fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    style LB fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style GW1 fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    style GW2 fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    style Svc1 fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
```

### Horizontal Scaling
- API Gateways are stateless, so you scale them horizontally behind a load balancer:
  - **Client-to-Gateway Load Balancing**: Dedicated load balancer in front of gateway instances (e.g., AWS ELB or NGINX).
  - **Gateway-to-Service Load Balancing**: The API Gateway itself balances traffic across backend service instances.
- In interviews, drawing a single "API Gateway / Load Balancer" box is usually sufficient rather than getting bogged down in entry-point details.

### Global Distribution
- **Regional Deployments**: Deploy gateway instances across multiple geographic regions closer to users.
- **DNS-based Routing**: Use GeoDNS to route users to the nearest gateway.
- **Configuration Synchronization**: Keep routing rules and policies consistent across regions.

---

## Popular API Gateways

### Managed Services
- **AWS API Gateway**: Seamless AWS integration (Lambda, CloudWatch), supports REST and WebSocket APIs, request throttling, API keys, and usage plans.
- **Azure API Management**: Strong OAuth / OpenID Connect support, policy-based configuration, and developer portal.
- **Google Cloud Endpoints**: Deep GCP integration, strong gRPC support, and automatic OpenAPI documentation.

### Open Source Solutions
- **Kong**: Built on NGINX with an extensive plugin ecosystem; supports traditional and service-mesh deployments.
- **Tyk**: Native GraphQL support, built-in API analytics, and multi-data-center capabilities.
- **Express Gateway**: JavaScript/Node.js-based, lightweight, good for Node.js microservices.

---

## When to Propose an API Gateway

- **Use it** when you have a **microservices architecture**, so clients are decoupled from internal service boundaries and endpoints.
- **Skip it** for a **simple client-server or monolithic application** with a single client type, where a gateway adds unnecessary complexity.
- **Interview rule of thumb**: Do not spend too much time on the API Gateway. Put it on the board, state that it handles routing and basic middleware, and move on to the core architecture.
