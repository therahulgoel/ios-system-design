# ChatGPT System Design

## Understanding the Problem

ChatGPT is a conversational AI product where users send prompts in natural language and receive responses streamed back from a large language model. Conversations are saved, so users can come back to an old chat and pick up right where they left off.

For this problem, we treat the LLM as a black box we call, not something we train or run the internals of. All the design lives in the serving system around it: how we stream tokens back fast, how we schedule limited GPU capacity, and how we keep cost sane as conversations grow. We scope this to text in, text out only, with no images, audio, or video, and no editing or branching of existing messages.

### Functional Requirements

#### Core Requirements
1. Users should be able to send a prompt in a chat and receive an AI-generated response.
2. Users should be able to view past chats and resume a conversation, with the chat's prior context carried into the prompt.

#### Below the Line (Out of Scope)
- Editing or branching existing messages.
- Image, audio, or video input and output (text only).
- Sharing chats or collaborating on a chat with other users.
- Custom GPTs, tool / function calling, and web browsing.
- Full-text search across a user's chat history.

### Non-Functional Requirements

ChatGPT feels broken if you stare at a blank screen for a few seconds after hitting enter, so latency to the first token matters more than total completion time. Because GPUs are limited and expensive, the system has to be deliberate about who gets compute and when.

At ~200M+ daily active users, a few prompts each per day puts peak traffic around ~20k prompts per second, and since a response takes several seconds to generate, roughly 120k streams are active at any given moment.

#### Core Requirements
- **Low time-to-first-token (TTFT)** (`< ~500ms`) with continuous streaming.
- **Fault tolerance**: Recover an in-flight stream without dropping tokens when a connection drops or a server fails.
- **High availability over strong consistency** for conversation state (`~99.9%+`).
- **GPU-constrained scalability** with fair allocation across a tiered user base (free, Plus, Pro).

#### Below the Line (Out of Scope)
- Durability of every streamed token (we persist the final assistant message, not each chunk).
- Authentication, abuse prevention, and content moderation.
- GDPR, data residency, and privacy compliance.
- Monitoring, logging, alerting, and CI/CD.

---

## Defining the Core Entities

- **User**: An account on the platform. Carries the tier (free vs paid), which matters for fairness and scheduling.
- **Chat**: A single conversation thread. Belongs to one user, groups an ordered sequence of messages, and carries a title and timestamps.
- **Message**: One turn in a chat, either a user prompt or an assistant response. Carries the `chatId`, a `role` (`user` or `assistant`), the `content`, and a token count.

*(We introduce one more entity, a **Run**, in the deep dives once asynchronous streaming needs it.)*

---

## API / System Interface

1. **Start a new chat**:
   `POST /chats` -> `{ chatId }` (Body: `{}`)
2. **Send a prompt**:
   `POST /chats/{chatId}/messages` -> `Message` (Body: `{ content }`)
   *(Initially returns the finished message synchronously; in the deep dives we split this into creating a `Run` and streaming over `GET /runs/{runId}/stream`.)*
3. **List user's chats & load messages** (cursor-paginated, since heavy users can have thousands of chats and long chats can have thousands of messages):
   `GET /chats?cursor={cursor}&limit={n}` -> `Chat[]`
   `GET /chats/{chatId}/messages?cursor={cursor}&limit={n}` -> `Message[]`

Notice `userId` never shows up in a path or body. It comes from the session token or JWT, and chat ownership is checked server-side on every request. Passing `userId` in the body is a security red flag because anything the client sends can be forged.

---

## High-Level Design

We build the high-level design sequentially across the functional requirements, starting with synchronous calls and no streaming or queues, then exposing its bottlenecks and fixing them in the deep dives.

### 1) Send a Prompt and Receive an AI-Generated Response

```mermaid
flowchart LR
    Client["Web Client"]
    GW["API Gateway"]
    ChatSvc["Chat Service (stateless)"]
    PG[("Postgres\nchats: chatId, createdAt, ...\nmessages: messageId, chatId, role, content, ...")]
    Inf["Inference Service"]

    Client --> GW
    GW --> ChatSvc
    ChatSvc --> PG
    ChatSvc -->|"sync HTTP"| Inf

    classDef client fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    classDef gateway fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    classDef service fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    classDef worker fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    classDef cache fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    classDef db fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    classDef queue fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
    classDef success fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    classDef alert fill:#e11d48,stroke:#881337,color:#ffffff,stroke-width:2px
    class Client client
    class GW gateway
    class ChatSvc service
    class PG db
    class Inf worker
```

- **Web Client**: The browser or mobile app where the user types prompts and reads responses.
- **API Gateway**: Entry point for all client requests; handles authentication, rate limiting, and routing.
- **Chat Service**: A stateless service that owns chat and message persistence and orchestrates the call to the model. Cheap to run and easy to scale horizontally, independent from the expensive inference layer.
- **Postgres**: System of record holding the `chats` and `messages` tables, keyed by `chatId` and `userId`.
- **Inference Service**: Pool of GPU machines (workers) running the model server with weights resident in GPU memory. Treated as a black box taking a prompt in and returning a completion. Separated from the Chat Service so GPU compute can scale and be scheduled independently.

#### Flow
1. User types a prompt and client sends `POST /chats/{chatId}/messages`.
2. API Gateway authenticates the request and forwards it to the Chat Service.
3. Chat Service writes the user's message to the `messages` table.
4. Chat Service makes a synchronous call to the Inference Service, which runs the prompt and returns the full completion once done.
5. Chat Service writes the assistant message back to the `messages` table and returns it to the client.

#### Why This Naive Design Fails
- **30-second blank screen**: Fully synchronous HTTP means the client waits until the entire response is generated, violating our TTFT requirement (`< ~500ms`).
- **No admission control**: The Chat Service calls a GPU worker directly. Nothing decides which requests to accept or turn away when workers are already full.

### 2) View Past Chats and Resume a Conversation with Context

```mermaid
flowchart LR
    Client["Web Client"]
    GW["API Gateway"]
    ChatSvc["Chat Service (stateless)"]
    PG[("Postgres (chats/messages)\nchats: chatId, createdAt, ...\nmessages: messageId, chatId, role, content, ...")]
    Inf["Inference Service"]

    Client --> GW
    GW --> ChatSvc
    ChatSvc -->|"read messages (cursor pagination)\nwrite assistant msg"| PG
    ChatSvc -->|"sync HTTP"| Inf

    classDef client fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    classDef gateway fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    classDef service fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    classDef worker fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    classDef cache fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    classDef db fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    classDef queue fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
    classDef success fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    classDef alert fill:#e11d48,stroke:#881337,color:#ffffff,stroke-width:2px
    class Client client
    class GW gateway
    class ChatSvc service
    class PG db
    class Inf worker
```

- **Read path**: `GET /chats` returns the user's chats ordered by recent activity (cursor-paginated); `GET /chats/{chatId}/messages` returns one chat's messages (cursor-paginated).
- **Context carry-over**:
  1. Chat Service queries `messages` for prior messages in `chatId`, ordered by creation time.
  2. It builds the prompt by concatenating those messages (with their roles: `user` vs `assistant`) followed by the new user message.
  3. It sends that combined prompt to the Inference Service and writes the new assistant message back to `messages`.
- **Bottleneck**: Sending full history on every turn breaks once a conversation grows past the model's context window, and gets more expensive every turn since input tokens are billed per call.

---

## Deep Dives

### 1) How Do We Stream Tokens Back to the Client?

There are two connections involved:
1. **Inference Service -> Chat Service**: Server-streaming **gRPC** over HTTP/2 (typed protobuf contract, binary framing, multiplexing) rather than plain request/response or WebSockets on this internal hop.
2. **Chat Service -> Browser**: **Server-Sent Events (SSE)** over standard HTTP, since token generation is unidirectional (server to client) once the prompt is submitted.

#### Introducing the `Run` Entity
A `Message` is the finished text, whereas what we stream is an attempt to produce it. That attempt has its own lifecycle (`queued`, `streaming`, `done`, `cancelled`, `failed`) before a completed assistant message exists.

We add a `runs` table (`runId`, `chatId`, `messageId`, `status`, `model`, `inputTokens`, `outputTokens`).

This splits the message API in two:
- `POST /chats/{chatId}/messages` persists the user message, creates a `Run`, and returns `{ runId }` immediately.
- `GET /runs/{runId}/stream` opens the SSE connection (`EventSource` natively requires `GET`).

### 2) How Do We Keep the Stream Alive Across Reconnects and Deploys?

If the Chat Service instance holding the SSE connection also holds the direct gRPC stream from the GPU worker, any client disconnect or stateless pod redeploy mid-generation breaks the stream.

To decouple the worker producing tokens from the Chat Service instance delivering them, we introduce **Redis Streams** (`run:{runId}`):

```mermaid
flowchart LR
    Client["Web Client"]
    GW["API Gateway"]
    ChatSvc["Chat Service (stateless)"]
    PG[("Postgres (chats/messages)\nchats / messages / run")]
    Inf["Inference Service"]
    Redis[("Redis Stream\n(run:{runId})")]

    Client <-->|"SSE"| GW
    GW <--> ChatSvc
    ChatSvc <-->|"sync HTTP"| PG
    ChatSvc -->|"prompt + runId"| Inf
    Inf -->|"append token (XADD)"| Redis
    Redis -->|"read from last-seq / catch-up (XREAD)"| ChatSvc

    classDef client fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    classDef gateway fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    classDef service fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    classDef worker fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    classDef cache fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    classDef db fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    classDef queue fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
    classDef success fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    classDef alert fill:#e11d48,stroke:#881337,color:#ffffff,stroke-width:2px
    class Client client
    class GW gateway
    class ChatSvc service
    class PG db
    class Inf worker
    class Redis cache
```

1. Chat Service persists the user message, creates a `Run` (`runId`), and returns `{ runId }` immediately.
2. Chat Service hands the assembled prompt and `runId` to an inference worker, which starts generating and `XADD`s each token chunk to Redis Stream `run:{runId}`.
3. Client opens an SSE connection (`GET /runs/{runId}/stream`), which the load balancer routes to any stateless Chat Service instance.
4. That Chat Service instance runs a blocking `XREAD` on `run:{runId}` from the beginning (fresh connection) or from the client's `Last-Event-ID` (reconnect), forwarding tokens down SSE.
5. If the connection drops or a Chat Service pod restarts, the client reconnects to any healthy Chat Service instance, which replays missed entries from `last-seq` before continuing live.

### 3) How Do We Route and Schedule Generation Requests Across GPU Workers?

GPUs are the bottleneck and the most expensive resource in the system. A frontier model's weights do not fit on a single GPU, so they are split across all GPUs in one server (typically 8). Serving ~120k concurrent streams requires thousands of those servers (tens of thousands of GPUs, costing billions of dollars per year at frontier scale).

- **Why token generation is memory-bandwidth bound**: A GPU keeps model weights in high-bandwidth memory (HBM), while compute units operate on a tiny on-chip memory pool. Every forward pass streams the entire weight set from HBM through the compute units just to produce one token, leaving compute idle most of the time waiting on memory reads.
- **Batching**: Streaming weights once across a batch of sequences produces dozens of tokens per weight haul instead of one.
- **Continuous Batching**: A fixed (static) batch waits for the longest sequence (e.g., a 2,000-token essay) to finish while short replies sit idle. Continuous batching (used by vLLM and TGI) schedules at the iteration level: the moment any sequence finishes, its slot is evicted and a queued request is inserted on the next forward pass.
- **Queue + Worker Pull**: Instead of pushing directly to GPU workers, we place a **Priority Queue** in front of the Inference Service so workers pull batches when they have capacity.

### 4) How Do We Keep Heavy Users from Taking Over the GPU Pool While Giving Paid Tiers a Better Experience?

- Costs across requests are wildly uneven: one 30k-token prompt consumes far more GPU compute and KV memory than a hundred one-liners, so a flat requests-per-minute (RPM) cap is insufficient.
- We enforce **token-aware rate limiting** (TPM + tier quotas via a **Rate Limiter**) combined with a **Priority Queue** across tiers (Pro > Plus > Free) so paid customers maintain low TTFT under load while free traffic absorbs backpressure gracefully without starving completely.

### 5) As Conversations Get Longer, How Do We Control Inference Cost Without Making the Assistant Feel Forgetful?

Replaying the entire conversation every turn scales input token cost linearly per turn (quadratic total tokens) and eventually hits the model's context window ceiling.

- **Summarization & Truncation**: Keep recent turns verbatim and summarize older turns into a compact running summary (or truncate oldest turns within the context budget) instead of shipping the raw full transcript forever.
- **Prefix Caching**: On turn `N+1`, only the newest user message changes; the entire prior prefix is identical. Pairing prefix caching with sticky/prefix-aware routing to a worker that already holds the prefix's KV cache avoids recomputing the prefix, cutting both input cost and TTFT.

### Cancelling a Run and Reclaiming the GPU

- **Explicit Cancel (`POST /runs/{runId}/cancel`)**: Since SSE is one-way, stopping generation uses a separate HTTP `POST`. The Chat Service updates `Run.status` to `cancelled` and publishes a cancel signal for `runId` on a control channel. The GPU worker checks that channel between token batches and immediately drops the sequence, freeing GPU capacity.
- **Closing the tab is NOT a cancel**: Because mobile/web connections drop routinely, background generation continues so the user can reconnect to the Redis Stream or fetch the completed message from Postgres later.

---

## Final Design

```mermaid
flowchart LR
    Client["Web Client"]
    GW["API Gateway"]
    ChatSvc["Chat Service (stateless)"]
    RL(("Rate limiter"))
    PG(("Postgres\n(chats/messages)\n\nchats: chatId, createdAt, ...\nmessages: messageId, chatId, role, content, ...\nrun: runId, chatId, messageId, status"))
    PQ["Priority Queue"]
    Inf["Inference Service\n- w/ prefix caching"]
    Redis["Redis Stream\n(run:{runId})"]

    Client <-->|"SSE"| GW
    GW <--> ChatSvc
    ChatSvc <--> RL
    ChatSvc --> PG
    ChatSvc -->|"Request"| PQ
    PQ <-->|"Batch"| Inf
    Inf -->|"append token"| Redis
    Redis -->|"read from last-seq /\ncatch-up"| ChatSvc

    classDef client fill:#2563eb,stroke:#1e3a8a,color:#ffffff,stroke-width:2px
    classDef gateway fill:#0284c7,stroke:#0c4a6e,color:#ffffff,stroke-width:2px
    classDef service fill:#4f46e5,stroke:#312e81,color:#ffffff,stroke-width:2px
    classDef worker fill:#7c3aed,stroke:#4c1d95,color:#ffffff,stroke-width:2px
    classDef cache fill:#dc2626,stroke:#7f1d1d,color:#ffffff,stroke-width:2px
    classDef db fill:#0d9488,stroke:#115e59,color:#ffffff,stroke-width:2px
    classDef queue fill:#d97706,stroke:#92400e,color:#ffffff,stroke-width:2px
    classDef success fill:#059669,stroke:#064e3b,color:#ffffff,stroke-width:2px
    classDef alert fill:#e11d48,stroke:#881337,color:#ffffff,stroke-width:2px
    class Client client
    class GW gateway
    class ChatSvc service
    class RL alert
    class PG db
    class PQ queue
    class Inf worker
    class Redis cache
```

---

## Additional Deep Dives to Consider

- **Safety and Moderation**: Run a cheap classifier on the prompt on the way in, and a second pass on the output as it streams. Output moderation is trickier because some tokens have already streamed before a violation triggers - requiring either chunked lookahead buffering or post-hoc retraction.
- **Why One Model Spans a Whole Server of GPUs**: Frontier weights exceed single-GPU VRAM, so weights are sharded via **tensor parallelism** (each GPU holds a slice of every layer, communicating over fast intra-node **NVLink**) and **pipeline parallelism** (each GPU holds whole layers and hands off to the next over **InfiniBand**).
- **Speculative Decoding**: A small, cheap "draft" model guesses the next few tokens, and the large target model verifies all of them in a single parallel forward pass - improving both TTFT and throughput when draft guesses match.
- **Cheaper Requests Through Routing and Caching**: Route simple queries to smaller models, and cache responses for semantically similar prompts (keyed off embeddings rather than exact strings). Pairs naturally with tiered fairness, where free traffic is routed down first.
- **Multimodal Input and Cross-Chat Memory**: Images and audio change tokenization and input size; cross-chat memory is a retrieval problem (embedding past messages and pulling relevant memories into the prompt) rather than single-conversation summarization.

---

## What Is Expected at Each Level?

- **Mid-level**:
  - Clearly defines core entities (`User`, `Chat`, `Message`), APIs, and a working synchronous HLD for sending prompts and viewing cursor-paginated chat history with context carry-over.
  - Recognizes that a 30-second blank screen is unacceptable and reaches for push-based streaming (SSE).
  - Understands GPUs are the bottleneck and proposes putting a queue in front of workers.
- **Senior**:
  - Speeds through HLD to leave time for at least two deep dives (streaming fanout, GPU scheduling, fairness).
  - Explains SSE vs. WebSockets from the one-way nature of token streaming, and how queueing plus continuous batching keeps GPUs busy.
  - Recognizes cost grows with conversation length and proposes summarization or truncation.
- **Staff+**:
  - Drives at least three deep dives with depth and introduces GPU economics unprompted (~120k concurrent streams -> tens of thousands of GPUs -> seven-figure daily bill, justifying continuous batching and backpressure).
  - Reaches prefix caching on their own, separates per-user cost fairness from tier-weighted priority queueing, and explains non-obvious serving choices (continuous batching, KV-cache reuse, why free traffic degrades first, and inference details like speculative decoding).
