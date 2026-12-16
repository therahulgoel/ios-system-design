# Numbers to Know - Quick Reference

Fast last-minute reference for modern hardware, database, and message queue baselines. (For full explanations and trade-offs, see [Numbers to Know](numbers-to-know.md).)

```mermaid
flowchart LR
    subgraph Baselines["Quick Reference Baselines"]
        HW["Compute & Storage\nM6i.32xlarge: 512 GiB / 128 vCPU\nX1e: 4 TB | U-24tb1: 24 TB\n60 TB SSD | 336 TB HDD | S3: PB+"]
        NET["Network\n25 Gbps standard | 50-100 Gbps perf\n< 1ms same-AZ | 1-2ms cross-AZ\n50-150ms cross-region"]
        DB["Databases\n64 TiB (256 TiB Aurora)\n1-5ms cached | 5-30ms disk\n50k read / 10-20k write TPS\n5-20k concurrent conns"]
        MQ["Message Queues\nUp to 1M msgs/sec/broker\nScale near 800k / 200k partitions\n1-5ms regional | 1KB-10MB\nUp to 50 TB/broker (weeks-months)"]
    end

    style Baselines fill:#f8fafc,stroke:#94a3b8,color:#0f172a
    style HW fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    style NET fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style DB fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    style MQ fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
```

---

## Modern Baselines

### Compute & Storage Baselines
- **`M6i.32xlarge`**: `512 GiB` RAM and `128` vCPUs.
- **`X1e.32xlarge` and `U-24tb1.metal`**: `X1e.32xlarge` has `4 TB` RAM; `U-24tb1.metal` reaches `24 TB` RAM.
- **`i3en.24xlarge`**: Provides `60 TB` local SSD.
- **`D3en.12xlarge`**: Offers `336 TB` HDD.
- **S3 (Object Storage)**: Effectively unlimited; handles petabyte-scale deployments as standard.

### Network Throughput & Latency by Distance
- **Common tier**: `25 Gbps` | **High-performance tier**: `50-100 Gbps`.
- **Same-AZ**: `< 1ms` | **Cross-AZ**: `1-2ms` | **Cross-region**: `50-150ms`.

---

## Databases - Instance Capacity

```mermaid
flowchart LR
    subgraph DB_Cap["Database Capacity & Throughput"]
        ST["Storage Ceiling & Latency\n64 TiB (256 TiB Aurora)\n1-5ms cached | 5-30ms disk\n5-15ms write commit"]
        WT["Write Throughput\n10-20k TPS writes on\nsingle-node RDS and Aurora"]
        RT["Read Throughput\nUp to 50k TPS reads\n(App / Cache / DB)"]
        CC["Connection Range\nTypically 5-20k concurrent conns\n(varies by DB & instance size)"]
    end

    style DB_Cap fill:#ecfdf5,stroke:#6ee7b7,color:#0f172a
    style ST fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    style WT fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    style RT fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style CC fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
```

- **Single instances**: Handle up to `64 TiB` for most engines (`256 TiB` on Aurora).
- **Read latency**: `1-5ms` cached; `5-30ms` disk in optimized RDS and Aurora.
- **Write commit latency**: `5-15ms` commit latency.
- **Throughput**: `10-20k` TPS writes; up to `50k` TPS reads.
- **Concurrent connections**: `5-20k` concurrent connections (depends on database and instance size).

---

## Queue Limits

```mermaid
flowchart LR
    subgraph Q_Limits["Message Queue Baselines"]
        TP["Throughput Ceiling\nUp to 1 million msgs/sec\n(Per-broker scope)"]
        SC["Scaling Triggers\nPlan scaling near 800k/sec\n~200k partitions/cluster\nLag or cross-region repl"]
        LT["End-to-End Latency\nTypically 1-5ms end-to-end\nWithin a single region"]
        SY["Synchronous Flows\nApp -> DB needs no queue\nwhen no backlog is required"]
        SZ["Message Size\nLower end: 1 KB efficiently\nUpper end: 10 MB efficiently"]
        RET["Storage Retention\nUp to 50 TB per broker\nWeeks to months retention"]
    end

    style Q_Limits fill:#fff7ed,stroke:#fdba74,color:#0f172a
    style TP fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
    style SC fill:#e11d48,stroke:#881337,color:#ffffff,stroke-width:2px
    style LT fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style SY fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    style SZ fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    style RET fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
```

- **Broker Throughput**: Up to `1 million` messages/second per broker.
- **Scaling Triggers**: Plan scaling near `800k` messages/sec per broker, `~200k` partitions per cluster, growing consumer lag, or required cross-region replication.
- **End-to-End Latency**: Typically `1-5ms` end-to-end within a single region.
- **When Not to Queue**: Synchronous `App -> DB` flows need no backlog.
- **Message Size**: Efficiently handles `1 KB` (lower end) up to `10 MB` (upper end).
- **Storage Retention**: Up to `50 TB` per broker; retention window of weeks to months depending on disk and configuration.
