# Metrics Monitoring Platform System Design

## Understanding the Problem

A metrics monitoring platform collects performance data (CPU, memory, throughput, latency) from servers and services, stores it as time-series data, visualizes it on dashboards, and triggers alerts when thresholds are breached (e.g., Datadog, Prometheus/Grafana, or AWS CloudWatch). Engineers rely on this infrastructure to understand system health and respond to incidents.

### Functional Requirements

#### Core Requirements
1. The platform should be able to ingest metrics (CPU, memory, latency, custom counters) from services.
2. Users should be able to query and visualize metrics on dashboards with filters, aggregations, and time ranges.
3. Users should be able to define alert rules with thresholds over time windows (e.g., "alert if p99 latency > 500ms for 5 minutes").
4. Users should receive notifications when alerts fire (email, Slack, PagerDuty).

#### Below the Line (Out of Scope)
- Log aggregation and full-text search (separate concern).
- Distributed tracing (spans, traces).
- Anomaly detection via ML.

### Non-Functional Requirements

Assume we are designing for monitoring **500k servers**. If each server emits 100 metric data points every 10 seconds, that is **5 million metrics per second** at peak. Each data point is small (timestamp, value, labels) at roughly 100-200 bytes, which equals ~1 GB/sec of raw ingestion.

#### Core Requirements
- **Scale**: Ingest 5M metrics per second from 500k servers.
- **Query Latency**: Dashboard queries should return within seconds, even for queries spanning days or weeks.
- **Alert Latency**: Alerts should evaluate with low latency (`< 1 minute` from metric emission to alert firing).
- **High Availability**: Tolerate eventual consistency for dashboards, while keeping alert evaluation reliable.
- **Late / Out-of-Order Data**: Handle late or out-of-order data gracefully (network delays are common).

#### Below the Line (Out of Scope)
- Multi-region replication (adds complexity).
- Strong consistency guarantees.

---

## Defining the Core Entities

- **Label**: A key-value pair attached to a metric that lets you slice and filter (e.g., `host="server-1"` or `region="us-east"`).
- **Metric**: A named measurement with labels and a value at a point in time (e.g., `cpu_usage{host="server-1", region="us-east"} = 0.75`).
- **Series**: The full sequence of `(timestamp, value)` pairs for one specific metric + label combination. For example, `cpu_usage{host="server-1"}` over time is one series, and `cpu_usage{host="server-2"}` is a different series. Managing series growth (cardinality explosion) is the central scaling challenge.
- **Alert Rule**: A condition that triggers notifications when violated. Combines a metric query, a threshold, and a duration (e.g., "average CPU in us-east above 90% for 5 minutes").
- **Dashboard**: A collection of panels, each displaying a query result as a chart or table.

---

## Data Flow

1. Services generate metric data points (CPU, memory, latency, etc.) and send them to our platform.
2. The platform ingests, validates, and stores metrics as time-series data.
3. Users query stored metrics through dashboards, filtering and aggregating across time ranges.
4. Alert rules are periodically evaluated against the stored metrics.
5. When an alert condition is breached, a notification is sent to the configured channels (Slack, PagerDuty, email).

Steps 1-2 are write-heavy and continuous (5M metrics/sec), step 3 is read-heavy and bursty (engineers debugging incidents), and steps 4-5 require high reliability.

---

## API / System Interface

*(Note: JSON is shown for readability; at 5M metrics/sec, wire transport would use protobufs or a similar binary format.)*

1. **Ingest metrics (batched)**:
   ```
   POST /metrics/ingest
   {
     "metrics": [
       { "name": "cpu_usage", "labels": {"host": "server-1"}, "value": 0.75, "timestamp": 1640000000 },
       ...
     ]
   }
   ```
2. **Query metrics (PromQL-like DSL)**:
   ```
   GET /metrics/query?query=avg(cpu_usage{region="us-east"})&start=A&end=B&step=60
   -> { "timestamps": [...], "values": [...] }
   ```
3. **Define alert rules**:
   ```
   POST /alerts/rules
   {
     "name": "High CPU Alert",
     "query": "avg(cpu_usage{region='us-east'}) > 0.9",
     "for": "5m",
     "notifications": ["slack:#oncall", "pagerduty:team-infra"]
   }
   ```

---

## High-Level Design

### 1) Ingest Metrics from Services

At 5M metrics/second, having servers `POST` directly to an ingestion service and database overwhelms both layers. Using **agents/collectors** on the servers (to batch and aggregate locally) plus **Kafka** (to buffer bursts and downstream issues) decouples ingestion from storage writes.

```mermaid
flowchart LR
    Servers["Servers\n(with Agents)"] -->|"batched metrics"| Ing["Ingestion Service"]
    Ing --> Kafka["Kafka"]
    Kafka --> Consumer["Ingestion Consumer"]
    Consumer --> TSDB[("Time-Series DB")]

    classDef client fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    classDef gateway fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    classDef service fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    classDef worker fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    classDef cache fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    classDef db fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    classDef queue fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
    classDef success fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    classDef alert fill:#e11d48,stroke:#881337,color:#ffffff,stroke-width:2px
    class Servers worker
    class Ing,Consumer service
    class Kafka queue
    class TSDB db
```

- **Catch-up vs. Freshness Trade-off**: If the system is down for 5 minutes, a backlog builds in Kafka. Depending on spare capacity (e.g., at 50% normal utilization it takes 5 minutes to catch up; at 75% it takes 15 minutes), monitoring systems often prefer dropping stale buffered data over persistently lagging behind real-time metrics.

### 2) Query and Visualize Metrics on Dashboards

Dashboard queries scan, filter, and aggregate millions of data points over hours or weeks. A general-purpose relational database like Postgres breaks down at this scale, so we use a dedicated **Time-Series Database (TSDB)** (optimized for append-heavy writes, LSM trees, time-chunked storage, and compression).

We place a separate **Query Service** in front of the TSDB that accepts our PromQL-like DSL, translates it to storage queries, and formats responses for dashboards. Separating read and write paths lets us scale and tune each independently and add caching without complicating ingestion.

### 3) Define Alert Rules with Thresholds

Because our requirement allows up to 1 minute for alerts to fire, spinning up Flink/Spark immediately is overkill for the baseline. Instead, users register alert rules via an Alerting API stored in **Postgres**, and an **Alert Service** (evaluator) periodically polls rules (e.g., every 1 minute) and runs queries against the Time-Series DB (similar to Prometheus Alertmanager's polling model).

### 4) Receive Notifications When Alerts Fire

Calling Slack or PagerDuty directly from the alert evaluator is risky: external API failures drop alerts, and 100 servers breaching a threshold simultaneously would page the on-call engineer 100 times for one incident.

We introduce a **Notification Service** (backed by a Notification DB) between the Alert Service and external channels to handle:
- **Deduplication**: Track alert state (`firing` vs. `resolved`) and only notify on state transitions, not every minute while an issue persists.
- **Grouping**: Collect alerts within a short window (e.g., 30 seconds), group by labels like `cluster` or `service`, and send one notification per group.
- **Silencing & Escalation**: Mute alerts during maintenance, and escalate to another channel if unacknowledged within a configured time.

---

## Deep Dives

### 1) How Do We Serve Low-Latency Dashboard Queries Over Weeks of Data?

Queries like "show CPU usage for all pods over the last 30 days" can touch billions of data points. Two primary levers solve this:
- **Caching (Redis)**: The Query Service checks Redis for precomputed or partial query results so repeated dashboard loads do not rescan raw time-series chunks.
- **Pre-Computation (Rollups)**: Background rollup jobs inside the Time-Series DB downsample older raw data (e.g., 10-second granularity -> 1-minute -> 1-hour min/max/avg/count aggregates), letting multi-week queries scan compact rolled-up series instead of billions of raw points.

### 2) How Do We Reduce Alert Latency Below 1 Minute?

Polling every 30-60 seconds works for most rules, because if a breach happens 1 second after the last cycle, detection waits up to 59 seconds. When critical services require faster detection, we add a **Realtime Alerts (Flink)** stream-processing path consuming directly from **Kafka** and reading rules from the **Policy DB**, firing directly into the Notification Service. Most rules stay on polling while latency-critical rules use the streaming path.

### 3) How Do We Ensure High Availability During Spikes and Failures?

If the monitoring system goes down during an outage, engineers are blind when they need visibility most:
- **Separate Ingestion and Alerting/Notification Paths**: Buffering ingestion in Kafka keeps metric collection alive during TSDB pressure, while keeping alerting and notification isolated ensures incidents are still detected and paged.
- **Meta-Monitoring**: Never monitor the monitoring system solely with itself; use an independent lightweight external watchdog/system so an outage in the monitoring stack does not silence alerts about the monitoring stack.

### 4) How Do We Handle Cardinality Explosion?

Every unique combination of `metric_name + labels` creates a new series. For example, `http_requests{host, region, endpoint, status_code, method}` across 1,000 hosts, 5 regions, 200 endpoints, 10 status codes, and 5 methods can produce up to 50 million series in theory:
- **Write-side impact**: Each series carries TSDB index, metadata, and in-memory tracking overhead, degrading write throughput and spiking memory.
- **Read-side impact**: Aggregating across millions or billions of series slows queries dramatically.

To enforce limits, we add a **Cardinality Enforcement** step in the Ingestion Service between validation and Kafka:
- **Policy DB (Postgres)**: Stores alert rules alongside per-metric policies (allowed label keys, max series count, per-label limits).
- **Cardinality Tracker (`Card Tracker` in Redis)**: Fast set/counter tracking unique series per metric.

#### Enforcement Flow
1. Data point arrives at the Ingestion Service.
2. Strip any label keys not in the metric's allowlist.
3. Hash the remaining labels to derive a series ID.
4. Check Redis to see if this series already exists (optionally using a local Bloom filter or batching to reduce Redis round trips at 5M/sec).
5. If new, check against the per-metric series cap: if under the cap, accept and publish to Kafka; if over the cap, drop the metric, increment a `dropped_metrics` counter, and fire an alert through the Notification Service.

---

## Final Design

```mermaid
flowchart LR
    Servers["Servers\n(with Agents)"] --> Ing["Ingestion\nService"]
    Ing <--> Card["Card Tracker\n(Redis)"]
    Ing <--> PolicyDB(("Policy\nDB"))
    Ing --> Kafka["Kafka"]
    Kafka --> Consumer["Ingestion\nConsumer"]
    Consumer --> TSDB(("Time-Series\nDB"))
    TSDB -->|"Rollups"| TSDB

    TSDB <-->|"query"| QS["Query\nService"]
    QS --> RedisCache(("Redis\nQuery for Precomputed\nor Partial Results"))
    QS <--> Dash["Dashboard"]

    Kafka --> Flink["Realtime\nAlerts (Flink)"]
    AlertSvc["Alert\nService"] <--> PolicyDB
    PolicyDB <--> Flink
    AlertSvc <--> TSDB

    AlertSvc -.->|"Alert Fires"| NotiSvc["Noti\nService"]
    Flink -.-> NotiSvc
    NotiDB(("Noti\nDB")) <--> NotiSvc
    NotiSvc -.-> Slack["Slack"]
    NotiSvc -.-> Pager["Pager"]
    NotiSvc -.-> SMS["SMS"]

    classDef client fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    classDef gateway fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    classDef service fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    classDef worker fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    classDef cache fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    classDef db fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    classDef queue fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
    classDef success fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    classDef alert fill:#e11d48,stroke:#881337,color:#ffffff,stroke-width:2px
    class Servers worker
    class Ing,Consumer,QS service
    class Card,RedisCache cache
    class PolicyDB,TSDB,NotiDB db
    class Kafka,Flink queue
    class Dash client
    class AlertSvc alert
    class NotiSvc,Slack,Pager,SMS success
```

---

## What Is Expected at Each Level?

- **Mid-level**:
  - Focuses on breadth (80% breadth / 20% depth) and captures the core pipeline: `ingest -> store -> query -> alert`.
  - Explains why Kafka helps (decoupling, durability, parallelism) and why a time-series DB beats Postgres at scale.
  - Proposes a message queue for ingestion and basic polling for alerts; may need prompting to discuss cardinality explosion.
- **Senior**:
  - Balances breadth and depth (60% breadth / 40% depth), articulating time-series storage trade-offs, windowed stream processing, and why naive approaches fail at scale.
  - Proactively identifies cardinality explosion and proposes enforcement controls.
  - Explains why stream processing beats polling for low-latency alerts and discusses rollups/retention for query performance, covering 2-3 core deep dives clearly.
- **Staff+**:
  - Emphasizes depth (40% breadth / 60% depth) and drives the conversation proactively on operational challenges: meta-monitoring, backpressure cascades, alert fatigue, and multi-tenancy isolation.
  - Discusses collection trade-offs (Prometheus-style pull vs. Datadog-style push), histogram aggregation for percentiles, schema changes, storage migrations, and judgment on what to optimize vs. defer.
