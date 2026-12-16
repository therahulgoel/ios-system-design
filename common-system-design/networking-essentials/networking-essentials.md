# Networking Essentials

Networking is the foundation that connects independent devices and services in distributed systems. While infrastructure and distributed-systems interviews probe deeper into networking, full-stack and product interviews still benefit from understanding these fundamentals so you can make sound protocol, load-balancing, and reliability decisions.

---

## Networking 101

Networks use a layered architecture (the **OSI model**) so application developers can reason about communication without worrying about physical signaling on the wire.

### Networking Layers

Three layers come up most often in system design interviews:

```mermaid
flowchart TB
    L7["Layer 7: Application (DNS, HTTP, WebSockets, WebRTC)"]
    L6["Layer 6: Presentation"]
    L5["Layer 5: Session"]
    L4["Layer 4: Transport (TCP, UDP, QUIC)"]
    L3["Layer 3: Network (IP, InfiniBand)"]
    L2["Layer 2: Data Link"]
    L1["Layer 1: Physical"]

    L7 --> L6 --> L5 --> L4 --> L3 --> L2 --> L1

    classDef keyLayer fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    classDef otherLayer fill:#e2e8f0,stroke:#94a3b8,color:#334155,stroke-width:1px

    class L7,L4,L3 keyLayer
    class L6,L5,L2,L1 otherLayer
```

- **Network Layer (Layer 3)**: Dominated by **IP**, handling addressing, breaking data into packets, forwarding across networks, and best-effort delivery. (Specialized interconnects like InfiniBand are used in massive ML training workloads.)
- **Transport Layer (Layer 4)**: **TCP**, **UDP**, and **QUIC** provide end-to-end communication semantics (reliability, ordering, flow control) on top of IP.
- **Application Layer (Layer 7)**: **DNS**, **HTTP**, **WebSockets**, and **WebRTC** build on TCP (or UDP for WebRTC) to support application workflows.

### Example: A Simple Web Request

When you type a URL (e.g., `example.com`) into a browser, **DNS** resolves the domain to an IP address (e.g., `32.42.52.62`), then TCP sets up a connection, HTTP exchanges request/response, and TCP tears down:

```mermaid
%%{init: {"theme": "base", "themeVariables": {"actorBkg": "#4f46e5", "actorTextColor": "#ffffff", "actorBorder": "#312e81", "signalColor": "#1e293b", "labelBoxBkgColor": "#eff6ff", "labelBoxBorderColor": "#93c5fd", "noteBkgColor": "#fef3c7", "noteTextColor": "#78350f", "noteBorderColor": "#f59e0b"}}}%%
sequenceDiagram
    participant Client
    participant DNS
    participant Server

    Client->>DNS: Resolve example.com
    DNS-->>Client: 32.42.52.62
    Note over Client,Server: TCP 3-Way Handshake
    Client->>Server: SYN
    Server-->>Client: SYN-ACK
    Client->>Server: ACK
    Note over Client,Server: TCP Connection Established
    Client->>Server: HTTP GET
    Server-->>Client: HTTP Response
    Note over Client,Server: TCP 4-Way Teardown
    Client->>Server: FIN
    Server-->>Client: ACK
    Server->>Client: FIN
    Client-->>Server: ACK
```

Key takeaways:
1. Application developers get reliability and ordering from TCP and global routing from DNS + IP.
2. Every conceptual HTTP request involves multiple underlying packets; higher stack layers add processing and latency.
3. Without **HTTP keep-alive** or **HTTP/2 multiplexing**, each request repeats connection setup overhead.

---

## Network Layer Protocols

- **IP** handles addressing and routing. Private networks can use arbitrary private IPs, whereas internet-routable traffic uses **public IPs** allocated by Regional Internet Registries (RIRs) - e.g., `17.0.0.0/8` belongs to Apple. Local nodes typically receive IPs via **DHCP** on boot.

---

## Transport Layer Protocols

The primary interview choice is **TCP vs. UDP** (**QUIC** modernizes TCP-like reliability and encryption on top of UDP, powering HTTP/3, though TCP remains the baseline default).

### UDP: Fast but Unreliable
- **Connectionless**: No handshake or connection setup.
- **No delivery or ordering guarantees**: Packets may be lost or arrive out of order.
- **Lower latency**: Small 8-byte header, minimal overhead.
- **Best for**: Live video streaming, online gaming, VoIP, and DNS lookups where occasional loss is preferable to retransmission stalls. *(Note: browsers lack general UDP access outside WebRTC, so browser clients often fall back to batched HTTP/SSE.)*

### TCP: Reliable but with Overhead
- **Connection-oriented**: Establishes a stateful stream via 3-way handshake.
- **Reliable & ordered**: Guarantees in-order delivery via ACKs and retransmissions.
- **Flow & congestion control**: Prevents overwhelming receivers or the network.
- **Best for**: Everything where data integrity matters (the default in interviews unless you explicitly justify UDP).

### TCP vs. UDP Comparison

| Feature | UDP | TCP |
| :--- | :--- | :--- |
| **Connection** | Connectionless | Connection-oriented |
| **Reliability** | Best-effort delivery | Guaranteed delivery |
| **Ordering** | No ordering guarantees | Maintains order |
| **Flow Control** | No | Yes |
| **Congestion Control** | No | Yes |
| **Header Size** | 8 bytes | 20-60 bytes |
| **Speed** | Faster | Slower due to overhead |
| **Use Cases** | Streaming, gaming, VoIP | Everything else |

---

## Application Layer Protocols

Application-layer protocols run in **User Space** (flexible, easy to modify), while lower layers run in **Kernel Space** (fast, harder to change).

### HTTP / HTTPS
Stateless request-response protocol with **methods** (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`), **status codes** (`200`, `201`, `301`, `302`, `401`, `403`, `404`, `429`, `500`, `502`), **headers** (e.g., `Accept-Encoding` / `Content-Encoding` for `gzip`/`br`), and **body**.
- **HTTPS** adds TLS/SSL encryption in transit, but never trust unvalidated client request bodies (e.g., never trust a `userId` sent in the body without server-side auth verification).

### REST: Simple and Flexible
- Resource-oriented APIs built on HTTP verbs (`GET /users/{id}`, `PUT /users/{id}`, `POST /users`, `GET /users/{id}/posts`).
- **Default choice** in system design interviews unless you specifically need GraphQL, gRPC, SSE, or WebSockets.

### GraphQL: Flexible Data Fetching
- Single query endpoint allowing clients to request exact fields, solving **under-fetching** (multiple round trips) and **over-fetching** (downloading unused fields).
- Best when diverse frontends iterate rapidly with changing data shapes; less useful in interviews when query patterns are fixed and backend optimization matters most.

### gRPC: Efficient Service Communication
- Uses **HTTP/2** and **Protocol Buffers** (compact binary schema vs. verbose JSON, strong compile-time typing, streaming, deadlines, client-side load balancing).

```mermaid
flowchart LR
    Client["Web / Mobile Client"] -->|"External: REST / JSON over HTTPS"| GW["API Gateway"]
    GW -->|"Internal: gRPC / Protobuf over HTTP/2"| S1["User Service"]
    GW -->|"Internal: gRPC / Protobuf over HTTP/2"| S2["Order Service"]

    style Client fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    style GW fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style S1 fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    style S2 fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
```

- **Interview rule**: Use **REST** for public/external APIs and **gRPC** for internal microservice-to-microservice communication.

### Server-Sent Events (SSE): Real-Time Push
- Streams multiple `data: ...` chunks from server to client over a single persistent HTTP response.
- Native `EventSource` automatically reconnects using the last received event ID so servers can replay missed events.
- Watch out for proxies/middleboxes closing long-lived connections or buffering chunks. Great for one-way server-to-client push (e.g., live auction bids, LLM token streaming).

### WebSockets: Real-Time Bidirectional Communication
- Upgrades an HTTP/TCP connection to a persistent, full-duplex binary/text channel.
- Requires infrastructure support (proxies, firewalls, load balancers) and introduces stateful connection overhead at scale. Use only when you truly need high-frequency bidirectional updates (chat, live collaboration, games).

### WebRTC: Peer-to-Peer Communication
- The only application-layer protocol here built on **UDP**, enabling direct peer-to-peer media/data exchange.

```mermaid
flowchart TB
    P1["Peer A"] <-->|"1. Discover peers & exchange SDP/ICE"| Sig["Signaling Server"]
    P2["Peer B"] <-->|"1. Discover peers & exchange SDP/ICE"| Sig
    P1 -->|"2. Get public IP/port"| STUN["STUN Server"]
    P2 -->|"2. Get public IP/port"| STUN
    P1 <-->|"3. Direct P2P (UDP)"| P2
    P1 <-.->|"4. Fallback relay if NAT blocks P2P"| TURN["TURN Server"]
    TURN <-.-> P2

    style P1 fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    style P2 fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    style Sig fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    style STUN fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    style TURN fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
```

- **STUN**: Discovers public IP/port for NAT traversal ("hole punching").
- **TURN**: Central relay fallback when direct P2P fails behind strict NATs/firewalls.
- **Interview rule**: Stick to WebRTC for **audio/video calling and conferencing**; avoid over-engineering general systems as P2P.

---

## Load Balancing

Horizontal scaling requires routing traffic across servers:

### Client-Side Load Balancing
- Clients obtain server/shard maps from a registry or cluster gossip and connect directly (e.g., **Redis Cluster** hash slots + `MOVED`, **gRPC** internal client-side LB, **DNS** rotated IP lists with TTL).
- Fast (no extra hop), works best when you control a small set of clients or can tolerate DNS TTL update lag.

### Dedicated Load Balancers (L4 vs. L7)

```mermaid
flowchart LR
    C["Client"] --> LB{"Load Balancer"}
    LB -->|"L4 (TCP/UDP): IP + Port pass-through\nBest for WebSockets"| S1["Backend Server 1"]
    LB -->|"L7 (HTTP): Terminates TLS, inspects URL/Headers\nBest for REST / HTTP"| S2["Backend Server 2"]

    style C fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    style LB fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style S1 fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    style S2 fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
```

- **Layer 4 (Transport)**: Routes by IP and port without inspecting payloads; maintains persistent TCP pass-through. Ideal for **WebSockets** and raw throughput.
- **Layer 7 (Application)**: Terminates connections and inspects HTTP URLs, headers, and cookies to route intelligently (similar to an API Gateway). Ideal for **HTTP/REST** traffic.
- **Health Checks & Algorithms**: TCP or HTTP `/health` checks enable automatic failover. Common algorithms: **Round Robin**, **Random**, **Least Connections** (best for persistent SSE/WebSockets), **Least Response Time**, and **IP Hash**.
- **Implementations**: Hardware (F5 BIG-IP), Software (HAProxy, NGINX, Envoy), Cloud (AWS ELB/ALB/NLB, GCP Load Balancing, Azure Load Balancer).

---

## Common Deep Dives & Challenges

### Regionalization and Latency
- **Physics limit**: Light in fiber travels at ~200,000 km/s (~2/3 speed of light in vacuum), so a New York <-> London (~5,600 km) round trip has a ~56ms physical floor before any processing.
- **Data locality** fixes this:
  - **Content Delivery Networks (CDNs)**: Cache static or cacheable responses at global edge locations close to users.
  - **Regional Partitioning**: Keep regional services co-located with regional databases (e.g., Uber matching Miami riders only against Southeast US servers/DBs).

### Handling Failures and Fault Modes
Never assume "the network is reliable."

1. **Timeouts & Retries with Exponential Backoff + Jitter**: Always set timeouts, wait progressively longer between retries, and add random **jitter** so clients do not synchronize into a retry storm.
2. **Idempotency Keys**: Guard non-idempotent writes (like payments) with a unique client-generated key so retries never double-charge.
3. **Circuit Breakers**: Prevent cascading failures and thundering herds when a downstream service is down:

```mermaid
%%{init: {"theme": "base", "themeVariables": {"primaryColor": "#4f46e5", "primaryTextColor": "#ffffff", "primaryBorderColor": "#312e81", "lineColor": "#0284c7", "secondaryColor": "#0d9488", "tertiaryColor": "#fef3c7"}}}%%
stateDiagram-v2
    [*] --> Closed
    Closed --> Open : Failures exceed threshold
    Open --> HalfOpen : Cooldown timeout expires
    HalfOpen --> Closed : Test request succeeds
    HalfOpen --> Open : Test request fails
```

- **Fail Fast**: Immediately reject calls while `Open` instead of hanging on timeouts.
- **Self-Healing**: Probe recovery safely via `HalfOpen` before restoring full traffic.

---

## Hands-On Practice Ideas
- **Wireshark**: Capture local packets to inspect DNS, TCP handshakes, and HTTP headers in action.
- **macOS Network Link Conditioner** (Xcode Additional Tools): Simulate high latency and packet loss to see how apps behave on poor cellular networks.
