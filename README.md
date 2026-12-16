<div align="center">

![iOS Mobile System Design](assets/banner.jpg)

# iOS & Full-Stack System Design

### Production-grade mobile, backend, and distributed system design for Senior, Staff/Principal, and Engineering Manager (EM / SDM) interviews.

[![Specs](https://img.shields.io/badge/Specs_%26_Guides-50-4f46e5?style=for-the-badge)](README.md#-complete-mobile-problem-catalog)
[![iOS & Swift](https://img.shields.io/badge/iOS_%26_Swift-5.9%2B_%7C_Swift_6-0284c7?style=for-the-badge&logo=swift&logoColor=white)](docs/swift-basics-to-staff-guide.md)
[![Go Hands-On](https://img.shields.io/badge/Hands--On_Lab-Go_%2B_Python-0d9488?style=for-the-badge&logo=go&logoColor=white)](common-system-design/api-design/hands-on/README.md)
[![License: MIT](https://img.shields.io/badge/License-MIT-059669?style=for-the-badge)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-Welcome-d97706?style=for-the-badge)](CONTRIBUTING.md)
[![Stars](https://img.shields.io/github/stars/therahulgoel/ios-system-design?style=social)](https://github.com/therahulgoel/ios-system-design/stargazers)

**If this helps you land your next role - give it a ⭐ so other engineers can find it too.**

[📖 Mobile Catalog](#-complete-problem-catalog) · [🌐 Backend & Common Design](#-backend--common-system-design) · [🛠 Hands-On Lab](common-system-design/api-design/hands-on/README.md) · [🍏 Swift & Concurrency](docs/swift-language-concurrency-modern-swiftui.md) · [🎯 EM & Staff Leadership](docs/behavioral-engineering-manager-staff-guide.md) · [📊 Cheatsheet](docs/cheatsheet.md) · [🚀 45-Min Framework](#-the-45-minute-interview-framework)

</div>

---

## 🎯 Start Here: Choose Your Interview Track

> Pick your target role below to jump straight to the highest-signal guides.

<details open>
<summary><strong>🗺️ Role-Based Study Tracks (Click to collapse/expand)</strong></summary>

| Target Role | Core Focus | Recommended Starting Path |
| :--- | :--- | :--- |
| **👔 Engineering Manager / SDM** | Platform architecture, multi-tier services, release governance, on-call/livesite ops, STAR behavioral loops | [🎯 Behavioral & Leadership Master Guide](docs/behavioral-engineering-manager-staff-guide.md) -> [🏛 Mobile Platform Governance](docs/mobile-platform-engineering-em.md) -> [🤖 ChatGPT Serving](common-system-design/chatgpt.md) -> [📊 Metrics Monitoring](common-system-design/metrics-monitoring.md) |
| **⚡ Staff / Principal iOS Engineer** | Modularization, concurrency, offline-first sync, streaming, SDUI, SDK design, performance | [📘 Swift Basics to Staff Guide](docs/swift-basics-to-staff-guide.md) -> [🚩 Feature Flag SDK](docs/feature-flag-system.md) -> [📺 Video Streaming](docs/video-streaming-player.md) -> [🔄 Offline Sync Engine](docs/offline-sync-engine.md) |
| **🌐 Full-Stack / Backend Services** | REST/GraphQL/gRPC, networking, idempotency, Redis, API Gateway, runnable Go/Python labs | [🌐 Networking Essentials](common-system-design/networking-essentials/networking-essentials.md) -> [🔌 API Design](common-system-design/api-design/api-design.md) -> [🛠 Go + Python Lab](common-system-design/api-design/hands-on/README.md) -> [⚡ Redis](common-system-design/key-technologies/redis.md) |

</details>

---

## ⚡ Why This Repository Is Different

Most system design resources stop at backend boxes. This repository covers **end-to-end client architecture**, **distributed backend systems**, **leadership/EM execution**, and **runnable hands-on labs**.

| Traditional Prep | What This Repo Covers |
| :--- | :--- |
| Generic cache boxes | `NSCache` + SQLite WAL + multi-tier eviction & hot-key mitigation |
| High-level streaming arrows | `AVPlayer` pooling, H.265/ABR, FairPlay DRM, and `Redis Streams` SSE |
| Abstract API endpoints | Runnable Go & Python servers with `Idempotency-Key`, JWT, RBAC, `429`, and DataLoader |
| Vague behavioral tips | STAR probing ("peeling the onion"), PIP vs. coaching, V2MOM, and Big Tech rubrics |

Every spec includes:
- ✅ **Real production benchmarks** (Apple WWDC, Uber, Netflix, Firebase, OWASP)
- ✅ **Production code** (Swift 5.9+/Swift 6 Actors + Go/Python runnable services)
- ✅ **Color-coded Mermaid diagrams** (render natively on GitHub in light & dark mode)
- ✅ **Trade-off tables** and **FAANG-style Mock Interview Q&A**

---

## 🌐 Backend & Common System Design

Architecture guides, key infrastructure technologies, and runnable hands-on labs for full-stack, backend, and SDM/EM interviews.

### 🧩 Common System Design Problems

| Problem | Key Concepts |
| :--- | :--- |
| [🤖 ChatGPT (LLM Serving & Streaming)](common-system-design/chatgpt.md) | `< 500ms` TTFT, `Run` entity, SSE + `Redis Streams` (`XADD`/`XREAD` reconnects), continuous batching, prefix caching, TPM fairness, explicit cancellation |
| [📊 Metrics Monitoring Platform](common-system-design/metrics-monitoring.md) | 5M metrics/sec, server agents + Kafka, Time-Series DB + rollups, Flink real-time alerts vs. polling, cardinality enforcement (`Policy DB` + Redis), Notification deduplication |

### 🔌 Core Concepts & End-to-End Hands-On Lab

| Resource | Key Concepts |
| :--- | :--- |
| [🌐 Networking Essentials](common-system-design/networking-essentials/networking-essentials.md) | OSI L3/L4/L7, DNS, TCP vs. UDP vs. QUIC, HTTP/REST/GraphQL/gRPC, SSE/WebSockets/WebRTC, L4 vs. L7 load balancing, CDN, backoff + jitter, circuit breakers |
| [📏 Numbers to Know (2026)](common-system-design/numbers-to-know/numbers-to-know.md) | Modern hardware limits (512 GiB-24 TB RAM, 64 TiB DBs, 100k+ ops/sec caches, 1M/s Kafka), scale triggers, and avoiding premature sharding |
| [⚡ Numbers to Know - Quick Reference](common-system-design/numbers-to-know/quick-reference.md) | 1-page last-minute baseline sheet for compute, network, RDS/Aurora TPS, and Kafka broker limits |
| [🔌 API Design Guide](common-system-design/api-design/api-design.md) | REST vs. GraphQL vs. gRPC, resource modeling, 9 API principles, cursor vs. offset pagination, `Idempotency-Key`, URL versioning, JWT/RBAC, rate limiting |
| [🛠 API Design Hands-On Lab (Go + Python + iOS)](common-system-design/api-design/hands-on/README.md) | Runnable zero-dependency **Go (`go test -race`)** & **Python + SQLite** servers, `curl` walkthrough, Swift `URLSession` client, and local Mac tool cheat sheet |

### 🧱 Key Technologies

| Technology | Key Concepts |
| :--- | :--- |
| [⚡ Redis Deep Dive](common-system-design/key-technologies/redis.md) | Single-threaded execution, RDB/AOF tradeoffs, 16,384 hash slots, caching (`allkeys-lru`), distributed locks (`SET NX EX` + Lua), leaderboards, rate limiting, `GEOADD`, Streams, Pub/Sub, hot keys |
| [🚪 API Gateway Deep Dive](common-system-design/key-technologies/api-gateway.md) | Request validation, JWT/rate-limit middleware, path routing, HTTP-to-gRPC translation, response caching, horizontal/GeoDNS scaling, Kong/Tyk/AWS API Gateway |

---

## 🗂 Complete Mobile Problem Catalog

**41 iOS & mobile specs/guides** across 10 domains + **9 backend/common guides & labs** (**50 total**).

---

### 🤖 AI, LLM & On-Device ML

| Problem | Key Concepts | Target Companies |
| :--- | :--- | :--- |
| [🤖 On-Device LLM & Mobile AI Assistant Engine](docs/on-device-llm-ai-engine.md) | INT4 quantization, CoreML/ExecuTorch runtime, local RAG (USearch/SQLite VSS), token streaming, thermal throttling | Apple, Meta, Google, Microsoft, Snap |
| [📝 How AI Text Summarization Agents Work Under the Hood](docs/how-ai-summarization-agents-work.md) | BPE tokenization, vector embeddings, Self-Attention equations, KV-cache math, Map-Reduce chunking | All FAANG, OpenAI, Anthropic |
| [📜 Complete History & Evolution of Agentic AI (1950-2026)](docs/history-of-agentic-loops.md) | Game Theory (Deep Blue, AlphaGo), Transformers, Claude XML, MCP, Test-Time Compute (o1/o3, DeepSeek-R1) | All AI & Tech Companies |

---

### 🎬 Streaming

| Problem | Key Concepts | Target Companies |
| :--- | :--- | :--- |
| [📺 Long-form Video Streaming Player](docs/video-streaming-player.md) | HLS/DASH, AVPlayer, adaptive bitrate, FairPlay DRM, offline download | Google, Apple, Netflix |
| [🎞 Short-form Video Feed](docs/video-feed-streaming.md) | AVPlayer pool (3-item), prefetch engine, low-bandwidth 240p, memory guard | Google, Meta, Snap |
| [🎵 Spotify / Apple Music Audio Player](docs/spotify-audio-player.md) | AVQueuePlayer gapless, AVAssetDownloadURLSession DRM offline, MPNowPlayingInfoCenter, FairPlay | Apple, Spotify |

---

### 💬 Messaging & Collaboration

| Problem | Key Concepts | Target Companies |
| :--- | :--- | :--- |
| [💬 Instant Messaging & Chat](docs/messaging-chat.md) | SQLite WAL, message state machine, E2EE (Signal protocol), offline queue | Meta, Slack, Google |
| [📝 Collaborative Document Editor](docs/collaborative-editor.md) | OT vs CRDTs, delta sync, presence/cursors, op log | Google, Notion, Dropbox |
| [💼 Slack Multi-Workspace Channel Sync](docs/slack-channel-sync.md) | Per-workspace SQLite isolation, WebSocket per workspace, unread badge actor | Slack, Salesforce, Microsoft |
| [📹 Google Meet / Zoom Video Calling](docs/google-meet-webrtc.md) | WebRTC SFU, ICE/STUN/TURN, thermal throttling, AVAudioSession, dynamic grid | Google, Meta, Zoom |

---

### 📡 Real-Time & Geospatial

| Problem | Key Concepts | Target Companies |
| :--- | :--- | :--- |
| [🗺 Real-Time Location & Ride Tracking](docs/realtime-location-tracking.md) | WebSocket, Kalman filter, GPS batching, map delta rendering, battery guard | Uber, Lyft, DoorDash |
| [🍕 DoorDash Live Delivery Tracker](docs/doordash-delivery-tracker.md) | Order state machine, ActivityKit Dynamic Island, hybrid WebSocket+APNs+polling | DoorDash, Uber Eats, Swiggy |

---

### 🏦 Payments, E-Commerce & Marketplace

| Problem | Key Concepts | Target Companies |
| :--- | :--- | :--- |
| [🖥 Server-Driven UI (SDUI) Engine](docs/sdui-engine.md) | Component registry, schema versioning, fallback engine, analytics injection | Uber, Meta, Google |
| [💳 Payment Checkout Flow](docs/payment-checkout.md) | Tokenization, idempotency keys, payment state machine, PCI DSS, 3DS | Google Pay, Stripe, Square |
| [🛍 Product Catalog & Discovery Feed](docs/e-commerce-catalog.md) | Image-heavy grid, cursor pagination, cart sync, wishlist offline queue | Amazon, Shopify, Etsy |
| [🏠 Airbnb Search & Property Booking](docs/airbnb-search-booking.md) | Map+grid sync, 800ms debounce, blurhash, 15-min inventory hold, booking draft | Airbnb, Booking.com |

---

### 🌐 Social & Feed

| Problem | Key Concepts | Target Companies |
| :--- | :--- | :--- |
| [📰 Infinite Social Feed](docs/social-feed.md) | Cursor-based pagination, image pipeline, offline feed (200 items), impression tracking | Meta, Twitter/X, LinkedIn |

---

### 📅 Productivity

| Problem | Key Concepts | Target Companies |
| :--- | :--- | :--- |
| [📅 Google Calendar Mobile Client](docs/google-calendar.md) | RFC 5545 RRule, infinite scroll UICollectionViewLayout, APNs silent sync, conflict resolution | Google, Apple, Microsoft |

---

### 🔐 Security & Identity

| Problem | Key Concepts | Target Companies |
| :--- | :--- | :--- |
| [🔐 Authentication: OAuth2 / SSO / Biometric](docs/authentication-oauth-biometric.md) | PKCE flow, Keychain storage, Secure Enclave, atomic token refresh actor, multi-device logout | All FAANG, Stripe, Salesforce |
| [🛡 Security, Cryptography & Zero-Trust Engine](docs/mobile-security-privacy-engine.md) | Apple App Attest, Secure Enclave key derivation, SPKI TLS 1.3 pinning, SQLCipher encryption | Stripe, Square, Apple, Signal, Meta |
| [🔗 Deep Linking & Universal Links](docs/deep-linking-universal-links.md) | AASA file (no CDN!), deferred deep links, router/coordinator, cold-start race condition | Meta, Airbnb, Spotify |

---

### 🔧 Platform Infrastructure & Engineering Leadership (EM / Staff)

| Problem | Key Concepts | Target Companies |
| :--- | :--- | :--- |
| [🍏 Swift Language, Concurrency & Modern SwiftUI Guide](docs/swift-language-concurrency-modern-swiftui.md) | Swift 6 strict concurrency, Actors, ARC & side tables, Method Dispatch, SwiftUI layout protocol, `@Observable` macro | Apple, Meta, Google, Uber, Stripe |
| [📘 Swift & iOS Complete Revision Guide: Basics to Staff Level](docs/swift-basics-to-staff-guide.md) | 7-phase Big Tech Staff playbook: Swift basics, ARC Side Tables, PWT/VWT, Swift 6 actors, SwiftUI engine, SOLID, Clean Architecture, Design Patterns & Testing | Apple, Meta, Google, Uber, Stripe |
| [✨ SwiftUI Animations Master Guide](docs/swiftui-animations-guide.md) | Declarative animation loop, spring physics, matched geometry hero effects, Animatable protocol, iOS 17 phase/keyframe animators, 120Hz ProMotion | Apple, Meta, Airbnb, Snap, Google |
| [🏛 Mobile Platform Eng, Release & Governance (EM)](docs/mobile-platform-engineering-em.md) | Interface vs Implementation graph, 7-day canary train, Sev-1 triage & remote kill switch | Uber, Meta, Airbnb, Stripe |
| [🖼 Image Loading Library](docs/image-loading-library.md) | 3-tier cache (NSCache -> Disk -> Network), downsampling, request deduplication | Any image-heavy app |
| [🌐 Networking Layer / HTTP Client SDK](docs/networking-layer.md) | Protocol-based endpoints, auth interceptor, atomic token refresh, SPKI pinning | All companies |
| [📊 Mobile Analytics & Telemetry SDK](docs/analytics-sdk.md) | Ring buffer, SQLite journal, battery-aware batching, crash recovery, sampling | Uber, Meta, Google |
| [🚩 Feature Flag & Experimentation System](docs/feature-flag-system.md) | Extensible OCP composite providers, dynamic URL/params injection, HLD whiteboard topology, 4-tier fallback, kill switch | Uber, Airbnb, Meta, Google, Stripe |
| [🔄 Offline-First Data Sync Engine](docs/offline-sync-engine.md) | Local-first architecture, dirty-flag sync, LWW conflict resolution, BGTaskScheduler | Google, Apple, Dropbox |
| [🧩 App Modularization & DI System](docs/app-modularization.md) | Module hierarchy, interface modules, DI (Needle pattern), build time, SPM | Uber, Google, Grab |
| [🔔 Push Notification System](docs/push-notification-system.md) | APNs token lifecycle + FCM HTTP v1 cross-platform, silent push, deferred deep links | All FAANG, Airbnb, Spotify |
| [💥 Crash Reporting & Observability SDK](docs/crash-reporting-sdk.md) | Signal handlers, OOM detection, breadcrumb ring buffer, dSYM symbolication | Google (Firebase), Meta, Uber |
| [🧪 A/B Testing & Experimentation SDK](docs/ab-testing-experimentation-sdk.md) | Deterministic MurmurHash bucketing, sticky assignment, kill switch via silent push | Google, Airbnb, Spotify |
| [⚡ App Performance Monitoring (APM)](docs/app-performance-monitoring.md) | MetricKit, pre-main cold start, hitch rate vs hang, URL template anti-pattern | All 10M+ user apps |
| [🚀 Mobile CI/CD Pipeline & Release Eng](docs/mobile-ci-cd-pipeline.md) | Fastlane match, Xcode Cloud, code signing, phased rollout, auto-rollback | Uber, Meta, Google |
| [🔍 Search with Autocomplete & Offline Index](docs/search-autocomplete.md) | Task-based debounce, SQLite FTS5 offline index, request race condition, trie vs FTS5 | Google, Amazon, Airbnb |

---

### 📈 Analytics & Growth

| Problem | Key Concepts | Target Companies |
| :--- | :--- | :--- |
| [📈 User Analytics Event Pipeline](docs/user-analytics-event-pipeline.md) | 8-event taxonomy, DAU/MAU via HyperLogLog, Kafka -> BigQuery, user journey, persona segmentation | Meta, Google, Uber, DoorDash |

---

### 🎯 Engineering Leadership, Behavioral & Executive Master Guide

| Resource | Scope & Key Concepts | Target Roles & Companies |
| :--- | :--- | :--- |
| [🎯 FAANG & Tier-1 Behavioral Master Guide for EM, Staff, Director & AVP](docs/behavioral-engineering-manager-staff-guide.md) | **The STAR Technique & Probing Dimensions ("Peeling the Onion")**, 5 Core Leadership Principles (Ownership, Bias for Action, Disagree & Commit, Learn & Be Curious, Dive Deep), People & Talent Management (PIP vs Coaching, Keeper Test), Salesforce V2MOM alignment model, and real interview questions across Meta, Google, Amazon, Netflix, Apple & Salesforce. | Engineering Manager (EM / M1 / M2), Staff/Principal Engineer, Director of Engineering, Senior Director & AVP/VP |

---

### 📚 References & Cheatsheets

| Resource | What's In It |
| :--- | :--- |
| [📊 Master Cheatsheet](docs/cheatsheet.md) | All key numbers, decisions, and anti-patterns in one page |
| [🧩 Generic Mobile Problems](docs/generic-mobile-problems.md) | Cross-cutting patterns applicable to any mobile system design |

---

## 🏗 The 45-Minute Interview Framework

```mermaid
flowchart LR
    P1["1. Clarify\n(0-5 min)\nScope, DAU, Offline?"] --> P2["2. HLD\n(5-15 min)\nClient-Server Topology"]
    P2 --> P3["3. Data & API\n(15-25 min)\nEntities, Endpoints, Pagination"]
    P3 --> P4["4. Deep Dives\n(25-40 min)\nOwn 2-3 Hardest Subsystems"]
    P4 --> P5["5. Ops & Scale\n(40-45 min)\nFailures, Metrics, Rollout"]

    style P1 fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    style P2 fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style P3 fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    style P4 fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    style P5 fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
```

### The 4-Layer Client Architecture

```mermaid
flowchart TB
    V["View Layer (SwiftUI / UIKit - zero business logic)"] --> VM["Presentation Layer (ViewModel - state & user events)"]
    VM --> D["Domain / Use Case Layer (Business rules & repository protocols)"]
    D --> R["Data Layer (Repository: Remote + Local)"]
    R --> Rem["Remote: URLSession / gRPC / WebSocket / SSE"]
    R --> Loc["Local: SQLite (WAL) / CoreData / NSCache / Keychain"]

    style V fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    style VM fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    style D fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    style R fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    style Rem fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
    style Loc fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
```

---

## 📊 Production Benchmarks (Quote These in Interviews)

<details>
<summary><strong>📏 View 25+ Production SLA & Latency Benchmarks</strong></summary>

| Metric | Target | Source |
| :--- | :--- | :--- |
| Cold start (p50) | `< 1.2s` | Apple HIG, Uber Engineering |
| Warm start | `< 400ms` | Google Play Vitals |
| UI frame budget (60Hz) | `16.6ms` | CoreAnimation |
| UI frame budget (120Hz ProMotion) | `8.3ms` | ProMotion / CADisplayLink |
| Memory before OOM warning | `~250MB` | WWDC 2018 |
| Hard OOM crash threshold | `~350MB` | iOS crash telemetry |
| API p99 latency target | `< 200ms` client-side | Uber API principles |
| Search debounce | `300ms` | Apple HIG |
| WebSocket heartbeat | `30s` | RFC 6455 |
| Analytics flush | `30s or 100 events` | Firebase Analytics |
| HLS segment size | `6s` | Apple HLS Authoring Spec |
| APNs max payload | `4KB` | Apple docs |
| FCM messages/day | `400B+` | Firebase I/O 2023 |
| Redis HyperLogLog error | `0.81%` | Redis docs |
| Redis HLL memory | `max 12KB/counter` | Redis docs |
| Session timeout | `30 min inactivity` | Google Analytics, Amplitude |
| DAU/MAU stickiness (great) | `> 40%` | Instagram, Slack |
| Crash-free session target | `> 99.9%` | Firebase Crashlytics |
| BGAppRefreshTask window | `Max 30s` | Apple Background Tasks |
| OAuth2 PKCE code_verifier | `43 char min` | RFC 7636 |
| App Store phased rollout | `7 days to 100%` | App Store Connect |
| On-Device LLM RAM budget | `<= 500MB` | Apple WWDC 2024 / ExecuTorch |
| LLM Time-to-First-Token | `< 100ms` (local) / `< 500ms` (cloud) | Apple Neural Engine / Serving SLA |
| Local Vector Search Latency | `< 15ms` | USearch / HNSW Benchmark |
| Mobile CI Clean Build Budget | `< 6 min` | Bazel / Tuist Remote Cache |
| Secure Enclave Key Gen | `< 80ms` | Apple Secure Enclave Spec |

</details>

---

## 🔑 Core Technical Decision Reference

### Storage

| Data Type | Solution | Why |
| :--- | :--- | :--- |
| Structured / relational | SQLite (WAL mode) | Concurrent reads, fast writes, indexed queries |
| Secrets / tokens | Keychain | Hardware-backed encryption, survives reinstall |
| User preferences | UserDefaults | Fast synchronous reads, small data only |
| Large media / files | FileManager (`/Application Support`) | Persists across reinstall for purchases |
| In-session objects | NSCache / LRU Cache | Auto-evicts under memory pressure / max cost ($O(1)$ operations via Hash Map + Doubly Linked List) |

### Real-Time Transport

| Protocol | Choose When | iOS API |
| :--- | :--- | :--- |
| **WebSocket** | Bidirectional, low-latency (chat, location) | `URLSessionWebSocketTask` |
| **SSE** | Unidirectional server-to-client token/event streams | `URLSession.bytes(for:)` |
| **APNs Push** | App backgrounded, infrequent alerts / kill switch | `UserNotifications` |
| **HTTP/2** | Multiple concurrent API requests | `URLSession` (automatic) |
| **gRPC Streaming** | High-frequency, strongly typed internal services | `gRPC-Swift` |

### Pagination

- ✅ **Cursor-based**: `GET /feed?after_cursor=eyJpZCI6MTIzfQ==&limit=20` -> Stable on inserts, `O(1)` server cost, no duplicates.
- ❌ **Offset-based**: `GET /feed?page=5&limit=20` -> Items shift on insert, `O(n)` server scan, duplicates on fast feeds.

---

## 🧠 What Makes a Staff / EM Answer Different

| Dimension | Senior (L5) | Staff / EM (L6 / L7) |
| :--- | :--- | :--- |
| **Scope** | Designs what is asked | Explicitly states in-scope AND out-of-scope |
| **Numbers** | "We will use a cache" | "NSCache 50MB L1, 7-day TTL on disk, evict on `didReceiveMemoryWarning`" |
| **Trade-offs** | Lists options | Defends a choice with cost, complexity, and team reasoning |
| **Failure modes** | Mentions errors | Covers stale cache, offline fallback, circuit breaker, hot keys |
| **Observability** | "We would add logging" | Names specific metrics: p99 render, OOM rate, crash-free sessions |
| **Drive** | Answers questions | Owns the interview, states agenda, moves through phases |

---

## 🤝 Contributing

Found an issue or want to add a new problem? **PRs are welcome.**  
Please read [CONTRIBUTING.md](CONTRIBUTING.md) for quality standards and the spec format.

---

## 👤 About the Author

Built by an engineering leader with **13+ years** scaling mobile and consumer platforms to **300M+ users** across streaming, social, payments, and e-commerce.

Connect on LinkedIn: **[linkedin.com/in/therahulgoel](https://www.linkedin.com/in/therahulgoel/)**  
Follow on X / Twitter: **[@therahulgoel](https://x.com/therahulgoel)**

If this helped you level up or land an offer - a ⭐ takes one second and helps this reach engineers who need it.

---

<div align="center">

**📱 iOS & Full-Stack System Design · 50 Specs, Guides & Hands-On Labs**

[⭐ Star this repo](https://github.com/therahulgoel/ios-system-design) · [🔗 Share on LinkedIn](https://www.linkedin.com/sharing/share-offsite/?url=https://github.com/therahulgoel/ios-system-design) · [🐦 Share on Twitter](https://twitter.com/intent/tweet?text=Comprehensive+iOS+%26+Full-Stack+System+Design+resource+for+Staff+%26+EM+interviews.+47+specs%2C+guides%2C+colorful+Mermaid+diagrams+%26+Go%2FPython+labs.&url=https://github.com/therahulgoel/ios-system-design)

</div>
