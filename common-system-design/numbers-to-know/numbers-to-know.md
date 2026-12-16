# Numbers to Know (2026)

A common giveaway that a candidate has book knowledge without hands-on experience in a system design interview is relying on outdated hardware limits from 2015 or 2020 (such as sharding a database at 100 GB or assuming small RAM ceilings). Knowing what modern hardware handles in 2026 prevents premature optimization and over-engineered designs.

---

## Modern Hardware Limits

- **Compute & Memory**:
  - General-purpose AWS `M6i.32xlarge`: **512 GiB RAM**, **128 vCPUs**.
  - Memory-optimized `X1e.32xlarge`: **4 TB RAM**; `U-24tb1.metal`: **24 TB RAM**.
  - Many workloads that once required distributed clusters now fit comfortably on a single machine.
- **Storage**:
  - Local SSD (`i3en.24xlarge`): **60 TB**.
  - High-capacity HDD (`D3en.12xlarge`): **336 TB**.
  - Object storage (S3): Effectively unlimited (petabyte scale is standard).
- **Network**:
  - Bandwidth: **25 Gbps** standard within a datacenter, **50-100 Gbps+** on high-performance instances.
  - Latency: **`< 1ms`** within a single AZ, **`1-2ms`** cross-AZ (same region), **`50-150ms`** cross-region.

```mermaid
flowchart LR
    subgraph Hardware["2026 Single-Node Capabilities"]
        Cache["In-Memory Cache\nUp to 1 TB RAM\n100k-200k+ ops/sec\n< 1ms latency"]
        DB["Single Primary DB\n64-256 TiB storage\n50k read / 10-20k write TPS\n1-5ms cached read"]
        App["App Server\n100k+ concurrent conns\n8-64 cores | 64-512 GB RAM\n25-100 Gbps network"]
        MQ["Message Queue (Kafka)\nUp to 1M msgs/sec/broker\n1-5ms regional latency\nUp to 50 TB/broker"]
    end

    style Hardware fill:#f8fafc,stroke:#94a3b8,color:#0f172a
    style Cache fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    style DB fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    style App fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    style MQ fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
```

---

## Applying These Numbers in Interviews

### 1. Caching
- **Memory**: Up to **1 TB** on memory-optimized instances (and higher for specialized setups).
- **Latency**: **`< 1ms`** same-region reads; **`< 1ms`** same-AZ writes (`1-2ms` cross-AZ).
- **Throughput**: **100k-200k+ ops/sec** per instance (e.g., ElastiCache Redis on Graviton).
- **When to scale**: Dataset approaching **1 TB**, sustained **100k+ ops/sec**, or consistent read latency `< 0.5ms`.
- **Design implication**: Caching an entire working dataset in memory (even hundreds of GB) is often simpler and cheaper than complex partial-caching logic. Bottlenecks are usually ops/sec or network bandwidth rather than RAM size.

### 2. Databases
- **Storage**: Single instances handle up to **64 TiB** (up to **256 TiB** on Aurora).
- **Latency**: **1-5ms** cached reads, **5-30ms** disk reads; **5-15ms** commit writes.
- **Throughput**: Up to **50k read TPS** and **10-20k write TPS** on a single primary (RDS/Aurora); **5-20k** concurrent connections.
- **When to shard**: Dataset approaching/exceeding **50 TiB**, sustained writes **> 10k TPS**, uncached read latency `< 5ms`, geographic distribution needs, or multi-hour backup/recovery windows.
- **Design implication**: Single primary + read replicas (HA) is not sharding. For millions or tens of millions of users, a well-tuned single database often handles the load without horizontal partitioning.

### 3. Application Servers
- **Concurrency & Compute**: **100k+ concurrent connections** per instance, **8-64 cores**, **hundreds of GB RAM** (multi-TB available), **25-100 Gbps** network, **tens of seconds to minutes** container startup.
- **When to scale horizontally**: CPU consistently **> 70-80%**, SLA latency breaches, memory **> 70-80%**, or network saturation.
- **Design implication**: **CPU** is almost always the first bottleneck, not memory - leaving plenty of room for local in-memory caching and optimizations.

### 4. Message Queues (Kafka)
- **Throughput & Latency**: Up to **1M messages/sec per broker**, **1-5ms** end-to-end regional latency, **1 KB - 10 MB** message sizes, up to **50 TB** per broker (weeks to months of retention).
- **When to scale**: Nearing **800k msgs/sec** per broker, **~200k partitions** per cluster, growing consumer lag, or cross-region replication.
- **Design implication**: Sub-5ms latency means queues can even sit inside synchronous flows for durability/decoupling without forcing APIs to be async.

---

## Cheat Sheet (2026)

| Component | Key Metrics | Scale Triggers |
| :--- | :--- | :--- |
| **Caching** | `~1ms` latency, `100k+` ops/sec, up to `1 TB` memory | Hit rate `< 80%`, latency `> 1ms`, memory `> 80%`, cache churn |
| **Databases** | Up to `50k` TPS, `< 5ms` cached reads, `64 TiB+` storage | Writes `> 10k` TPS, uncached reads `> 5ms`, geo-distribution |
| **App Servers** | `100k+` concurrent conns, `8-64` cores, `64-512 GB` RAM (up to `2 TB`) | CPU `> 70%`, latency `> SLA`, conns near `100k`/instance, memory `> 80%` |
| **Message Queues** | Up to `1M` msgs/sec/broker, `< 5ms` latency, up to `50 TB` storage | Near `800k` msgs/sec, `~200k` partitions/cluster, growing consumer lag |

---

## Common Mistakes in Interviews

```mermaid
flowchart TD
    Q1{"Data < 50 TiB &\nWrites < 10k TPS?"}
    Q1 -->|"Yes"| S1["Keep Single Primary DB + Replicas\n(Avoid Premature Sharding)"]
    Q1 -->|"No"| S2["Shard / Partition Horizontally"]

    Q2{"Simple Indexed\nRow Lookup?"}
    Q2 -->|"Yes"| C1["DB SSD Lookup is 1-5ms\n(Skip Unnecessary Cache)"]
    Q2 -->|"No (Expensive Query)"| C2["Add In-Memory Cache"]

    Q3{"Writes <= 5k WPS\nwith Simple Inserts?"}
    Q3 -->|"Yes"| M1["Direct DB + Batching / Pooling\n(Skip Unnecessary Queue)"]
    Q3 -->|"No (> 20k WPS / Spikes / Async)"| M2["Add Message Queue (Kafka)"]

    style Q1 fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style Q2 fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style Q3 fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style S1 fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    style C1 fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    style M1 fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    style S2 fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    style C2 fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    style M2 fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
```

1. **Premature Sharding**:
   - Example (Yelp): 10M businesses * 1 KB = **10 GB** (100 GB with reviews) -> fits easily on a single DB without sharding.
   - Example (LeetCode leaderboard): 100k competitions * 100k users * 40 B = **400 GB** -> fits on a single large cache without sharding.
2. **Overestimating Latency**:
   - Indexed SSD row lookups take sub-millisecond to a few milliseconds; you do not need an extra caching layer for simple indexed key lookups (save caching for expensive queries or extreme hot traffic).
3. **Over-Engineering Moderate Write Throughput**:
   - At **5k writes/sec** of simple indexed inserts/updates, a well-tuned Postgres instance (which handles **20k+ WPS**) needs batching, connection pooling, and clean indexes - not a Kafka cluster. Add queues when you need guaranteed async delivery, event sourcing, or spike buffering above single-DB capacity.
4. **Over-Focusing on Exact Dollar Costs**:
   - Interviews test order-of-magnitude cost sense (do not deploy 100 machines when 1 suffices), not memorized AWS pricing tables.

---

## Conclusion

- Single databases handle tens of terabytes and tens of thousands of TPS.
- In-memory caches can hold entire working datasets (hundreds of GB to 1 TB).
- Modern message queues are fast enough (`< 5ms`) for synchronous flows when unqueued.
- App servers have ample memory for local optimization; know the real hardware limits so you keep designs simple and avoid premature complexity.
