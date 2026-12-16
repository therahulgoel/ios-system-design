# Redis

Redis stands out for its versatility and simplicity in system designs. Many features resemble standard programming data structures (hashes, sets, sorted sets, streams) that are easy to reason about in distributed systems. Rather than relying on complex query planners or optimizers, Redis stays deliberately simple and executes simple operations fast.

---

## Redis Basics

Redis is an in-memory "data structure store" written in C. It keeps everything in memory and executes commands one at a time on a single thread, making it fast and easy to reason about without lock contention on command execution. (Newer versions offload I/O and background work to other threads, but the mental model remains one command at a time, in order.)

### Durability Trade-Off
Redis is not designed to give the commit-is-on-disk guarantee of a relational database by default:
- **RDB**: Takes periodic snapshots; a crash loses writes since the last snapshot.
- **AOF (Append-Only File)**: Logs every write, but `fsync`s once per second by default; a crash can lose up to a second of acknowledged writes. (`fsync` on every write is rarely used in production because it sacrifices the speed Redis is chosen for.)
- If strict disk-based durability is required, alternatives like AWS MemoryDB trade some speed for durable storage.

### Logical Model & Core Data Structures

Redis is a key-value store where keys are strings and values can be rich data structures (e.g., `leaderboard:game:123` holding a sorted set of players and scores).

```mermaid
flowchart LR
    subgraph Redis["Redis (In-Memory Key-Value Store)"]
        K1["Key 1"] --> V1["String: Value"]
        K2["Key 2"] --> V2["List: A -> B -> C"]
        K3["Key 3"] --> V3["Hash: { foo: bar, x: y }"]
    end

    classDef key fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    classDef strVal fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    classDef listVal fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
    classDef hashVal fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    style Redis fill:#f8fafc,stroke:#94a3b8,color:#0f172a

    class K1,K2,K3 key
    class V1 strVal
    class V2 listVal
    class V3 hashVal
```

Fundamental data structures supported by Redis:
- **Strings**
- **Hashes** (objects/dictionaries)
- **Lists**
- **Sets**
- **Sorted Sets** (priority queues)
- **Streams** (append-only logs)
- **Geospatial Indexes**
- *(Redis 8 also includes Bloom filters, JSON, and time-series support in core; previously via Redis Stack modules.)*

Redis also supports messaging patterns via **Pub/Sub** and **Streams**. How you structure keys determines how data is partitioned and scaled across cluster nodes.

### Commands (RESP Protocol)
Redis uses the simple **RESP** wire protocol, where CLI commands closely match what travels over the wire:

```redis
SET foo 1
GET foo          # Returns 1
INCR foo         # Returns 2
XADD mystream * name Sara surname OConnor  # Adds an item to a stream
```

Set operations map directly to language-level `Set` operations: `SADD` (add), `SCARD` (cardinality/size), `SMEMBERS` (list elements), and `SISMEMBER` (membership check).

---

## Infrastructure Configurations

Redis can run as a **single node**, with a **high-availability (HA) replica**, or as a **cluster**.

```mermaid
flowchart TB
    subgraph Single["Single-Node"]
        S_Main["Main"]
    end

    subgraph Replicated["Replicated"]
        R_Main["Main"] -->|"async replication"| R_Sec["Secondary"]
    end

    subgraph Cluster["Cluster (16,384 Hash Slots)"]
        C_Client["Client\n(caches slot -> node map)"]
        C_M1["Main (0-100)"] -->|"async"| C_S1["Secondary (0-100)"]
        C_M2["Main (101-200)"] -->|"async"| C_S2["Secondary (101-200)"]
        C_M3["Main (201-300)"] -->|"async"| C_S3["Secondary (201-300)"]
        C_Client --> C_M1
        C_Client --> C_M2
        C_Client --> C_M3
    end

    classDef primary fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    classDef replica fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    classDef client fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    style Single fill:#fff7ed,stroke:#fdba74,color:#0f172a
    style Replicated fill:#eff6ff,stroke:#93c5fd,color:#0f172a
    style Cluster fill:#f0fdf4,stroke:#86efac,color:#0f172a

    class S_Main,R_Main,C_M1,C_M2,C_M3 primary
    class R_Sec,C_S1,C_S2,C_S3 replica
    class C_Client client
```

- **Hash Slots & Sharding**: In cluster mode, every key hashes to one of **16,384 hash slots**, distributed across nodes. Clients cache the slot-to-node map and connect directly to the owning node. If a slot moves during rebalancing or failover, the node replies with `MOVED` (not by forwarding) and the client refreshes its map (e.g., via `CLUSTER SHARDS`). Nodes share cluster state via a gossip protocol.
- **Asynchronous Replication**: A primary acknowledges writes before replicas receive them. If a primary dies and a replica is promoted, recently acknowledged writes can be lost - which is why Redis is not a system of record.
- **Replica Reads**: Clients can enable `READONLY` in cluster mode (or point reads directly at replicas outside cluster mode) to scale reads, accepting replication lag behind the primary.
- **Single-Node Command Scope & Hash Tags**: Redis has no cross-node query router; multi-key commands must reside on the same node/slot. Using **hash tags** (`{braces}`) hashes only the braced substring, ensuring keys like `{user:123}:posts` and `{user:123}:likes` land in the same slot for `MULTI` transactions.

---

## Performance

A single Redis node handles roughly **100k writes per second**, with microsecond command execution and sub-millisecond network reads. Because it is in-memory, patterns that are ruinous in SQL (like firing N+1 individual queries) are often survivable in Redis, and can be optimized further with **pipelining** or `MGET` to pay a single network round trip.

---

## Capabilities

### 1. Redis as a Cache

```mermaid
flowchart LR
    Service["Service"] -->|"1. Check Cache"| Redis[("Redis Cache\n(TTL + allkeys-lru)")]
    Service -->|"2. Query DB (on miss)"| DB[("Database")]

    style Service fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    style Redis fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    style DB fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
```

- Keys map directly to cached values (e.g., `product:123` as a JSON blob or Redis Hash with `name`, `price`, `inventoryCount`).
- **TTL vs. Eviction**: TTL prevents reading stale data after expiration, while memory pressure requires an eviction policy such as `allkeys-lru` (approximated via sampling). Without an eviction policy, Redis rejects writes once memory is full.
- Standard caching does not prevent the **hot key problem**, where one key absorbs disproportionate traffic.

### 2. Redis as a Distributed Lock

Redis is shared across app servers and executes commands atomically:

```redis
SET lock:concert:343 my-token NX EX 30
```

- `NX` succeeds only if the key does not exist; `EX 30` sets a 30-second expiry so a crashed holder does not hold the lock forever; `my-token` uniquely identifies the holder.
- **Safe Release via Lua Script** (atomic check-and-delete so an expired holder cannot delete someone else's lock):
  ```lua
  if redis.call("GET", KEYS[1]) == ARGV[1] then
      return redis.call("DEL", KEYS[1])
  end
  ```
- **Pessimistic vs. Optimistic**: `SET ... NX` is pessimistic locking. Redis also supports optimistic concurrency control via `WATCH` + `MULTI`/`EXEC` (aborting if a watched key changes).
- **Failure Modes & Caveats**:
  - Async replication means a promoted replica can miss a newly granted lock and grant it again.
  - **Redlock** acquires locks across a majority of independent nodes, though paused/slow clients can still act after expiry without **fencing tokens** (monotonically increasing tokens validated by the storage layer, which Redis does not natively provide).
  - Treat Redis locks as an efficiency optimization, not a strict correctness guarantee. Where correctness is critical, enforce invariants in the database (`SELECT ... FOR UPDATE`, conditional `UPDATE ... WHERE version = X`) or use ZooKeeper/etcd.

### 3. Redis for Leaderboards

Sorted sets maintain ordered scores in logarithmic time (`O(log N)`):

```redis
ZADD tiger_posts 500 "SomeId1"
ZADD tiger_posts 1 "SomeId2"
ZREMRANGEBYRANK tiger_posts 0 -6   # Keep only the top 5 posts
```

Re-adding an existing member with `ZADD` updates its score and rank automatically.

### 4. Redis for Rate Limiting

- **Fixed Window**: Increment a counter per window (`INCR`) and set `EXPIRE` **only when `INCR` returns `1`** (running `INCR` + `EXPIRE` atomically in a Lua script so a crash between commands cannot leave a permanent counter). Reject with HTTP `429` + `Retry-After` if over limit `N`.
- **Sliding Window**: Use a sorted set per user with request timestamps as scores. Atomically in a Lua script: `ZREMRANGEBYSCORE` (drop expired entries) -> `ZCARD` (check count < `N`) -> `ZADD` (record new request).

### 5. Redis for Proximity Search

Redis geospatial indexes encode coordinates as **geohashes** inside a sorted set:

```redis
GEOADD key longitude latitude member
GEOSEARCH key FROMLONLAT longitude latitude BYRADIUS radius unit
```

Runs in `O(N + log(M))`, where `N` is the candidates inside grid-aligned geohash bounding boxes and `M` is the items within the exact radius after filtering.

### 6. Redis for Event Sourcing (Streams)

```mermaid
flowchart LR
    Prod["Producers"] -->|"XADD"| Stream["Redis Stream\n(Append-Only Log)"]
    Stream -->|"XREADGROUP"| CG["Consumer Group"]
    CG --> W1["Worker 1"]
    CG --> W2["Worker 2"]
    W1 -.->|"idle timeout -> XCLAIM / XAUTOCLAIM"| W2

    style Prod fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    style Stream fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    style CG fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
    style W1 fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    style W2 fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
```

- Producers append with `XADD`; consumer groups (`XREADGROUP`) track pending items per worker and idle times.
- If a worker stalls or dies, another worker claims its pending entry via `XCLAIM` / `XAUTOCLAIM`. Because a slow worker can look like a dead worker, processing can occur more than once - consumers should be **idempotent**.
- Stream entries inherit Redis persistence tradeoffs. Use **Redis Streams** for modest queues when Redis is already in the stack; use **Kafka** for long retention, multi-consumer replay, and strict durable throughput.

### 7. Redis for Pub/Sub

```mermaid
flowchart LR
    Pub["Publisher"] -->|"PUBLISH / SPUBLISH"| Ch["Channel"]
    Ch -->|"SUBSCRIBE / SSUBSCRIBE"| Sub1["Subscriber 1"]
    Ch --> Sub2["Subscriber 2"]

    style Pub fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    style Ch fill:#ea580c,stroke:#9a3412,color:#ffffff,stroke-width:2px
    style Sub1 fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style Sub2 fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
```

- Ephemeral, real-time, **at-most-once** broadcast: offline subscribers miss messages entirely.
- **Sharded Pub/Sub (Redis 7+)**: `SPUBLISH` / `SSUBSCRIBE` hash channels to cluster slots like keys, avoiding the old cluster-wide broadcast limit and scaling capacity with the cluster.
- Subscribers hold one TCP connection per node (receiving all subscribed channels on that node), not one connection per channel.
- **Why not roll your own Pub/Sub with key lookups?** Homegrown topic-to-server maps add a lookup hop, require opening/maintaining new TCP connections to each target server, and need heartbeat/TTL cleanup for dead servers.
- If offline catch-up or durable delivery is needed, use **Redis Streams**, a queue (e.g., SNS -> SQS, Kafka), or the outbox pattern.

---

## Shortcomings and Remediations

### Hot Key Issues

```mermaid
flowchart LR
    Traffic["Surge on 1 Hot Key\n(e.g., product:123)"] --> N1["Node 1\n(Overloaded)"]
    Normal["Normal Traffic"] --> N2["Node 2"]
    Normal --> N3["Node 3..100"]

    style Traffic fill:#e11d48,stroke:#881337,color:#ffffff,stroke-width:2px
    style N1 fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:3px
    style Normal fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style N2 fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    style N3 fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
```

When one key absorbs disproportionate traffic, the single node owning its hash slot saturates and fails. Remediations and tradeoffs:
1. **Client-Side Caching**: App servers cache the hottest keys locally in memory with a short TTL. Eliminates Redis calls for hot reads, at the cost of bounded staleness.
2. **Key Copies**: Duplicate the hot key across slots (`product:123:1` through `product:123:10`) and have readers pick a suffix randomly. Requires tracking hot keys and fanning out writes to all copies.
3. **Read Replicas**: Multiplies read capacity if clients explicitly enable replica reads (`READONLY`), though writes still hit the single primary owning the slot.

### When Not to Use Redis
- **As a system of record**: Async replication and RDB/AOF loss windows mean acknowledged writes can be lost.
- **When working sets do not fit in RAM**: Memory is expensive compared to disk.
- **When rich queries are needed**: No joins, no cross-key queries, and cluster multi-key ops are restricted to a single slot.
- **When durable, long-retention, replayable streams are required**: Use Kafka.

---

## Summary

Redis is fast, simple, and versatile because its core capabilities map directly to standard data structures in memory, making throughput, latency, and scaling tradeoffs straightforward to reason about in system design interviews.
