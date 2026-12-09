# Swift & iOS Complete Revision Guide: Basics to Staff Level

A single, self-contained, zero-to-Staff technical playbook for **Big Tech (Apple, Meta, Google, Uber, Stripe, Airbnb) Staff / Principal iOS Engineer** interviews. Covers Swift fundamentals, runtime internals, SwiftUI, Swift 6 concurrency, **SOLID principles**, **Clean Architecture**, **Design Patterns**, **Testing**, and **Performance at Scale** using simple, whiteboard-ready Swift examples.

---

## Table of Contents

- [Phase 1: Swift Language Foundations (Basics)](#phase-1-swift-language-foundations-basics)
  - [1. Variables, Constants & Type Safety](#1-variables-constants--type-safety)
  - [2. Optionals & Safe Unwrapping](#2-optionals--safe-unwrapping)
  - [3. Collections & Tuples](#3-collections--tuples)
  - [4. Functions & Closures](#4-functions--closures)
- [Phase 2: Named Types & Value-Oriented Design](#phase-2-named-types--value-oriented-design)
  - [5. Structs vs Classes & Copy-on-Write](#5-structs-vs-classes--copy-on-write)
  - [6. Properties & Access Control](#6-properties--access-control)
  - [7. Enums & Pattern Matching](#7-enums--pattern-matching)
  - [8. Error Handling](#8-error-handling)
- [Phase 3: Protocols, Generics & Runtime Internals (Staff Core)](#phase-3-protocols-generics--runtime-internals-staff-core)
  - [9. Protocols & Protocol-Oriented Programming](#9-protocols--protocol-oriented-programming)
  - [10. Generics, `some` vs `any` & Existential Containers](#10-generics-some-vs-any--existential-containers)
  - [11. Memory Management, ARC & Side Tables](#11-memory-management-arc--side-tables)
  - [12. Method Dispatch](#12-method-dispatch)
- [Phase 4: Modern Swift Concurrency & Swift 6](#phase-4-modern-swift-concurrency--swift-6)
  - [13. GCD Legacy vs Swift Concurrency](#13-gcd-legacy-vs-swift-concurrency)
  - [14. Async/Await & Structured Concurrency](#14-asyncawait--structured-concurrency)
  - [15. Actors, Isolation & Reentrancy](#15-actors-isolation--reentrancy)
  - [16. Swift 6 Strict Concurrency](#16-swift-6-strict-concurrency)
- [Phase 5: SwiftUI Engine, State & Animations](#phase-5-swiftui-engine-state--animations)
  - [17. State Management & Observation](#17-state-management--observation)
  - [18. Identity & Layout Negotiation](#18-identity--layout-negotiation)
  - [19. SwiftUI Animations & Physics](#19-swiftui-animations--physics)
- [Phase 6: SOLID, Clean Architecture & Design Patterns (Interview Core)](#phase-6-solid-clean-architecture--design-patterns-interview-core)
  - [20. SOLID Principles in Swift (Simple Interview Examples)](#20-solid-principles-in-swift-simple-interview-examples)
  - [21. Essential iOS Design Patterns (Whiteboard-Ready)](#21-essential-ios-design-patterns-whiteboard-ready)
  - [22. Clean Architecture, MVVM & Coordinator Navigation](#22-clean-architecture-mvvm--coordinator-navigation)
  - [23. Testability & Deterministic Concurrency Testing](#23-testability--deterministic-concurrency-testing)
- [Phase 7: Performance, Modularization & Staff Interview Q&A](#phase-7-performance-modularization--staff-interview-qa)
  - [24. App Launch, Memory Profiling & Jetsam](#24-app-launch--memory-profiling--jetsam)
  - [25. UIKit Interoperability & 120Hz ProMotion Hitches](#25-uikit-interoperability--120hz-promotion-hitches)
  - [26. Modularization & Build Systems](#26-modularization--build-systems)
  - [27. Top Staff Interview Rapid-Fire Q&A](#27-top-staff-interview-rapid-fire-qa)

---

## Phase 1: Swift Language Foundations (Basics)

### 1. Variables, Constants & Type Safety

Swift is **strongly typed**, **type-safe**, and **type-inferred**. Every type is verified at compile time.

* **`let` (Constant)**: Immutable. Always default to `let` unless mutation is explicitly required.
* **`var` (Variable)**: Mutable. Can be reassigned to another value of the same type.
* **No Implicit Casting**: Swift never silently converts between numeric types.

```swift
let maxRetries = 3         // Int inferred (immutable)
var retryCount = 0         // Int inferred (mutable)
retryCount += 1

let pi = 3.14159           // Double inferred (Swift defaults decimals to Double)
let scale: Float = 2.0     // Explicit annotation needed for Float

let items: Int = 5
let unitPrice: Double = 2.5
let total = Double(items) * unitPrice // Explicit conversion required -> 12.5
```

---

### 2. Optionals & Safe Unwrapping

In Swift, non-optional types **cannot** hold `nil`. An `Optional<Wrapped>` is an `enum` under the hood:

```swift
enum Optional<Wrapped> {
    case none
    case some(Wrapped)
}
```

#### The 5 Ways to Handle Optionals
1. **Optional Binding (`if let`)**: Conditional execution when present.
```swift
var username: String? = "rahul"
if let username { // Swift 5.7+ shorthand
    print("User: \(username)")
}
```

2. **Early Exit (`guard let`)**: Flattens control flow and keeps unwrapped variables in scope for the rest of the function.
```swift
func loadProfile(userID: String?) {
    guard let userID, !userID.isEmpty else { return }
    print("Loading profile for \(userID)")
}
```

3. **Nil-Coalescing (`??`)**: Provides a safe fallback value.
```swift
let port = configuredPort ?? 8080
```

4. **Optional Chaining (`?.`)**: Safely traverses nested optionals; evaluates to `nil` if any link is `nil`.
```swift
let city = user?.address?.city
```

5. **Force Unwrapping (`!`)**: Crashes immediately with `EXC_BAD_INSTRUCTION` if `nil`. Avoid in production logic.

---

### 3. Collections & Tuples

All standard Swift collections are **value types (`struct`)** backed by Copy-on-Write heap buffers.

| Collection | Ordered? | Unique? | Lookup Complexity | Primary Use Case |
|:---|:---|:---|:---|:---|
| **`Array<T>`** | Yes | No | $O(1)$ by index, $O(N)$ search | Ordered lists, feeds |
| **`Set<T>`** | No | Yes (`Hashable`) | $O(1)$ average | Deduplication, fast membership check |
| **`Dictionary<K, V>`** | No | Keys unique (`Hashable`) | $O(1)$ average | Key-value lookup, caches |

```swift
var tags: Set<String> = ["swift", "ios"]
tags.insert("swift") // Ignored (already present)

var cache: [String: Int] = ["home": 200]
let code = cache["profile"] ?? 404

// Named Tuple: lightweight grouping without defining a struct
let response: (status: Int, body: String) = (200, "OK")
print(response.status)
```

---

### 4. Functions & Closures

#### Argument Labels, Default Values & `inout`
```swift
// 'to' is external label, 'recipient' is internal parameter name
func send(message: String, to recipient: String = "Default") {
    print("Sending '\(message)' to \(recipient)")
}
send(message: "Hello", to: "Team")

// inout mutates the caller's variable via copy-in, copy-out semantics
func swapValues(_ a: inout Int, _ b: inout Int) {
    let temp = a
    a = b
    b = temp
}
```

#### Closures: Non-Escaping vs `@escaping` & Capture Lists
* **Non-Escaping (Default)**: Executes before the function returns. Compiler guarantees no stored reference, so `[weak self]` is unnecessary.
* **`@escaping`**: Outlives the function call (network callbacks, stored handlers). Requires `[weak self]` to break retain cycles.
* **Capture Semantics**: Without `[x]`, variables are captured **by reference**. With `[x]`, variables are captured **by value** at closure creation time.
* **`@autoclosure`**: Wraps an expression in a closure automatically for lazy evaluation (e.g., `assert`, `??`).

```swift
final class ImageLoader {
    var cachedURL: URL?

    func fetchImage(from url: URL, completion: @escaping (Data?) -> Void) {
        DispatchQueue.global().async { [weak self] in
            guard let self else { return }
            self.cachedURL = url
            completion(nil)
        }
    }
}

var count = 10
let byRef = { print(count) }       // Captures reference -> prints 20 later
let byVal = { [count] in print(count) } // Captures value -> prints 10 later
count = 20
```

---

## Phase 2: Named Types & Value-Oriented Design

### 5. Structs vs Classes & Copy-on-Write

| Feature | `struct` (Value Type) | `class` (Reference Type) |
|:---|:---|:---|
| **Allocation** | Stack (or inline in parent) | Heap (ARC managed) |
| **Assignment** | Copies value | Copies pointer (shared state) |
| **Inheritance** | None (uses Protocols) | Single inheritance |
| **Mutability** | Requires `mutating` on methods | Mutates properties directly |
| **Thread Safety** | Inherently safe across threads | Requires locks or actors |

* **When to use `class`**: Shared mutable identity, `deinit` resource cleanup, Objective-C interop. Default to `struct` everywhere else.
* **Staff Check - Copy-on-Write (CoW)**: Collections share a heap buffer until mutated, checking `isKnownUniquelyReferenced(&storage)`:
  - Refcount == 1: Mutates in-place ($O(1)$).
  - Refcount > 1: Clones buffer, decrements old refcount, mutates clone ($O(N)$).

```swift
final class StorageBox<T> {
    var value: T
    init(_ value: T) { self.value = value }
}

struct CopyOnWriteBox<T> {
    private var storage: StorageBox<T>
    init(_ value: T) { storage = StorageBox(value) }

    var value: T {
        get { storage.value }
        set {
            if !isKnownUniquelyReferenced(&storage) {
                storage = StorageBox(newValue)
            } else {
                storage.value = newValue
            }
        }
    }
}
```

---

### 6. Properties & Access Control

* **Stored vs Computed**: Stored holds memory; computed recalculates on each read (`get`/`set`).
* **`lazy var`**: Computed once on first read. Must be `var`. **Not thread-safe** under concurrent first access.
* **Observers (`willSet`, `didSet`)**: Run before/after value updates (do not fire during `init`).
* **`@propertyWrapper`**: Reusable get/set abstraction (`@State`, `@AppStorage`, `@Clamped`).

**Access Control (Most Open -> Most Restricted)**:
`open` (subclassable outside module) -> `public` (visible outside module) -> `internal` (default, module-wide) -> `fileprivate` (same file) -> `private` (enclosing scope + same-file extensions).

---

### 7. Enums & Pattern Matching

Swift enums are algebraic data types supporting **Associated Values** and **Recursive (`indirect`)** cases.

```swift
enum NetworkState {
    case idle
    case loading(progress: Double)
    case loaded(Data)
    case failed(Error)
}

func render(state: NetworkState) {
    switch state {
    case .idle:
        print("Ready")
    case .loading(let progress) where progress >= 0.5:
        print("Halfway+: \(progress)")
    case .loading(let progress):
        print("Loading: \(progress)")
    case .loaded(let data):
        print("Bytes: \(data.count)")
    case .failed(let error):
        print("Error: \(error.localizedDescription)")
    }
}
```

Use `if case` or `guard case` for single-case matching without a full `switch`.

---

### 8. Error Handling

* **`throws` & `do-try-catch`**: Propagates errors cleanly.
* **`try?`**: Converts throwing calls into `Optional` (`nil` on failure).
* **`try!`**: Crashes on error (avoid in production).
* **`rethrows`**: Only throws if its closure argument throws (e.g., `Array.map`).
* **Swift 6 Typed Throws**: `func parse() throws(ParseError) -> AST` removes existential `any Error` boxing and allows exhaustive `catch` blocks.

---

## Phase 3: Protocols, Generics & Runtime Internals (Staff Core)

### 9. Protocols & Protocol-Oriented Programming

* **Protocol Composition**: `typealias Entity = Identifiable & Codable`
* **Associated Types (`associatedtype`)**: Turns a protocol into a generic constraint (PAT).

#### Staff Trap: Protocol Extension Static Dispatch
Methods declared **only** in a `protocol extension` (not in the `protocol` requirement list) use **static dispatch** based on the variable's compile-time type!

```swift
protocol Greetable {
    func sayHello() // Listed in protocol: Dynamic dispatch via PWT
}

extension Greetable {
    func sayHello() { print("Default Hello") }
    func sayGoodbye() { print("Default Goodbye") } // NOT in protocol: Static dispatch!
}

struct Person: Greetable {
    func sayHello() { print("Person Hello") }
    func sayGoodbye() { print("Person Goodbye") }
}

let p: Greetable = Person()
p.sayHello()   // "Person Hello" (Dynamic)
p.sayGoodbye() // "Default Goodbye" (Static! Bypasses Person)
```

---

### 10. Generics, `some` vs `any` & Existential Containers

* **`some Protocol` (Opaque Type)**: Compiler knows the concrete underlying type. Stack-allocated, static dispatch, LLVM-inlinable.
* **`any Protocol` (Existential Type)**: Boxes the value inside a **5-word Existential Container**:
  - Words 0-2 (24 bytes): Inline value buffer.
  - Word 3: Value Witness Table (VWT) pointer (copy/destroy/size).
  - Word 4: Protocol Witness Table (PWT) pointer (method lookup).
  - **Heap Spillover**: If the concrete struct is > 24 bytes, Swift allocates heap memory and stores a pointer in the inline buffer.

```swift
func drawOpaque(_ shape: some Shape) { ... } // Fast, static specialization
let shapes: [any Shape] = [Circle(), Rect()] // Heterogeneous array, existential boxing
```

---

### 11. Memory Management, ARC & Side Tables

Every Swift class instance on the 64-bit heap begins with a **16-byte object header**:
- **Bytes 0-7**: `isa` pointer to class metadata (V-Table, superclass, property offsets).
- **Bytes 8-15**: Inline reference count bitfield (strong, unowned, flags).

```
+-----------------------------------------------------------------------+
|                    Swift Heap Object & Side Table                     |
+-----------------------------------------------------------------------+
| [Class Instance on Heap]                                              |
|  Bytes 0-7:  isa Pointer -> Class Metadata (V-Table)                  |
|  Bytes 8-15: Inline Refcounts (or Side Table Pointer bit + address)   |
|  Bytes 16+:  Stored Properties                                        |
+-----------------------------------+-----------------------------------+
                                    | (Allocated when first `weak` ref
                                    v  is created or refcount overflows)
                    +-------------------------------+
                    | HeapObjectSideTableEntry      |
                    | - Strong Refcount             |
                    | - Unowned Refcount            |
                    | - Weak Refcount               |
                    | - Pointer back to HeapObject  |
                    +-------------------------------+
```

* **`weak`**: Points to the **Side Table**. When strong count reaches 0, object memory is freed immediately; the Side Table lives until all weak pointers resolve `nil`.
* **`unowned`**: Non-optional direct access. If strong count reaches 0, stored properties deinit, but the shell remains as **zombie memory** until unowned count hits 0. Accessing after deinit triggers `swift_abortRetainUnowned` (crash).

---

### 12. Method Dispatch

| Dispatch Type | Used By | Speed | Binary Impact |
|:---|:---|:---|:---|
| **Direct / Static** | `struct`, `enum`, `final class`, `private`, non-required protocol extensions | Fastest (Inlinable) | Smallest |
| **Table (V-Table)** | Overridable `class` methods | Fast (1 pointer lookup) | Moderate |
| **Witness Table (PWT)** | Protocol requirements on existential/generic types | Fast (1-2 lookups) | Moderate |
| **Message (`objc_msgSend`)** | `@objc dynamic`, NSObject subclasses | Slowest (Runtime cache) | Largest (ObjC metadata) |

Marking classes `final` and helpers `private` lets Whole Module Optimization (WMO) devirtualize V-Table calls into direct static calls.

---

## Phase 4: Modern Swift Concurrency & Swift 6

### 13. GCD Legacy vs Swift Concurrency

* **GCD Problem**: Blocking a queue spawns new kernel threads, causing **thread explosion**, context-switching overhead, and priority inversions.
* **Swift Concurrency**: Uses a **Cooperative Thread Pool** capped at the physical CPU core count. Tasks **suspend** (`await`) via lightweight heap continuations without blocking threads.
* **Rule**: Never call blocking APIs (`DispatchSemaphore.wait()`, `sleep()`) inside Swift Concurrency tasks.

---

### 14. Async/Await & Structured Concurrency

Structured concurrency binds child task lifetimes to their parent scope with automatic cancellation propagation.

```swift
func loadDashboard() async throws -> Dashboard {
    async let profile = fetchProfile()
    async let feed = fetchFeed()
    return try await Dashboard(profile: profile, feed: feed)
}

func fetchBatch(ids: [String]) async throws -> [Item] {
    try await withThrowingTaskGroup(of: Item.self) { group in
        for id in ids { group.addTask { try await fetchItem(id: id) } }
        var items: [Item] = []
        for try await item in group { items.append(item) }
        return items
    }
}
```

* **`Task { }`** inherits actor isolation/priority; **`Task.detached { }`** strips them.
* **Legacy Bridging**: Single callbacks -> `withCheckedThrowingContinuation` (must resume **once**). Streams/delegates -> `AsyncStream`.

---

### 15. Actors, Isolation & Reentrancy

Actors serialize state access, but **actors are reentrant**: hitting `await` suspends the method and lets other callers mutate actor state before it resumes.

**Interview Fix**: Deduplicate concurrent work by storing the in-flight `Task` synchronously *before* `await`:

```swift
actor SafeImageCache {
    private enum Entry {
        case inProgress(Task<Data, Error>)
        case ready(Data)
    }
    private var cache: [URL: Entry] = [:]

    func image(for url: URL) async throws -> Data {
        if let entry = cache[url] {
            switch entry {
            case .ready(let data): return data
            case .inProgress(let task): return try await task.value
            }
        }
        let task = Task { try await download(url) }
        cache[url] = .inProgress(task)
        do {
            let data = try await task.value
            cache[url] = .ready(data)
            return data
        } catch {
            cache[url] = nil
            throw error
        }
    }
}
```

---

### 16. Swift 6 Strict Concurrency

* **Sendable**: Proves a type is safe across isolation boundaries (value types of Sendable fields, actors, immutable classes, or `@unchecked Sendable` with internal locking).
* **Region-Based Isolation (SE-0414)**: Compiler proves a locally created non-Sendable object does not escape back to the caller after transfer (`sending` parameter).
* **Migration Playbook**: Enable strict checking bottom-up (leaf modules first), annotate UI/ViewModels `@MainActor`, convert shared singletons to `actor` or `OSAllocatedUnfairLock`.

---

## Phase 5: SwiftUI Engine, State & Animations

### 17. State Management & Observation

| Wrapper | Ownership | Key Behavior |
|:---|:---|:---|
| **`@State`** | View owns value | Managed storage across `body` re-evaluations. |
| **`@Binding`** | External reference | Two-way read/write into parent state. |
| **`@Environment`** | View tree | Propagates shared dependencies/traits downward. |
| **`@Observable`** (iOS 17+) | Macro on class | **Field-level tracking**: only re-evaluates views reading the mutated property. |
| **`ObservableObject`** | Class + `@Published` | Fires `objectWillChange` on **any** `@Published` change (invalidation storms). |

---

### 18. Identity & Layout Negotiation

* **Structural vs Explicit Identity**:
  - `if / else` creates two distinct structural identities (toggling destroys `@State`). Use ternary modifiers (`.opacity(show ? 1 : 0)`) to preserve state.
  - `.id(value)` forces view destruction + recreation when `value` changes. Never use mutable indices as `ForEach` IDs.
* **3-Step Layout Protocol**: (1) Parent proposes size -> (2) Child chooses its own size -> (3) Parent positions child.

---

### 19. SwiftUI Animations & Physics

* SwiftUI interpolates `AnimatableData` between states across 60Hz/120Hz `CADisplayLink` ticks.
* Always pass `value:` to `.animation(_:value:)`; modifier order matters (only modifiers *before* `.animation` animate).
* Prefer spring physics (`.snappy`, `.smooth`, `.bouncy`) over linear curves because springs preserve velocity on mid-flight interruption.
* Full deep dive: [swiftui-animations-guide.md](file:///Users/rahulgoel/ios-system-design/docs/swiftui-animations-guide.md).

---

## Phase 6: SOLID, Clean Architecture & Design Patterns (Interview Core)

Big Tech Staff interviews evaluate how you structure code for **testability, extensibility, and multi-team scale**.

### 20. SOLID Principles in Swift (Simple Interview Examples)

#### S - Single Responsibility Principle (SRP)
A type should have one reason to change.
* *Bad*: A `UserViewModel` that parses JSON, saves to Keychain, and formats dates.
* *Good*: Separate `UserRepository` (data), `TokenStore` (Keychain), and `UserViewModel` (UI presentation state).

#### O - Open/Closed Principle (OCP)
Open for extension, closed for modification. Add new behavior without editing core orchestration code.

```swift
// Closed for modification: Orchestrator loops over an interface
protocol FeatureFlagProvider {
    func boolValue(for key: String) -> Bool?
}

final class CompositeFlagService {
    private let providers: [FeatureFlagProvider] // Priority order
    init(providers: [FeatureFlagProvider]) { self.providers = providers }

    func isEnabled(_ key: String) -> Bool {
        for provider in providers {
            if let value = provider.boolValue(for: key) { return value }
        }
        return false
    }
}
// Open for extension: Add RemoteProvider, DebugOverrideProvider, or LocalCacheProvider without touching CompositeFlagService!
```

#### L - Liskov Substitution Principle (LSP)
Subtypes/implementations must honor the behavioral contract of their base/protocol without surprises (e.g., never throw unexpected `fatalError` in a stub).

```swift
protocol PaymentGateway {
    func charge(amountCents: Int) async throws -> Receipt
}
// Any implementation (StripeGateway, ApplePayGateway, MockGateway) can swap seamlessly
// without violating preconditions (e.g. amountCents > 0) or postconditions.
```

#### I - Interface Segregation Principle (ISP)
Prefer small, role-focused protocols over one giant "god protocol".

```swift
// Bad: Forces read-only caches to implement write/clear methods
// protocol Cache { func get(...); func set(...); func clearAll() }

// Good: Segregated interfaces
protocol CacheReading { func value(for key: String) -> Data? }
protocol CacheWriting { func save(_ data: Data, for key: String) }
typealias CacheStorage = CacheReading & CacheWriting
```

#### D - Dependency Inversion Principle (DIP)
High-level business logic must depend on **abstractions (protocols)**, not concrete low-level implementations (e.g., `URLSession` or `SQLite`).

```swift
protocol AuthFetching {
    func login(email: String) async throws -> Session
}

// High-level ViewModel depends ONLY on the AuthFetching protocol
@Observable
final class LoginViewModel {
    private let authService: AuthFetching
    init(authService: AuthFetching) { self.authService = authService }
}
```

---

### 21. Essential iOS Design Patterns (Whiteboard-Ready)

| Category | Pattern | Simple Swift Use Case |
|:---|:---|:---|
| **Creational** | **Factory / Builder** | Constructing complex `URLRequest` or analytics events safely. |
| **Creational** | **DI Container (vs Singleton)** | Passing dependencies via `init` instead of `NetworkManager.shared` global state. |
| **Structural** | **Adapter** | Wrapping a legacy Objective-C/third-party SDK behind your app's Swift protocol. |
| **Structural** | **Decorator** | Wrapping `HTTPClient` with `AuthRetryHTTPClient` or `LoggingHTTPClient`. |
| **Structural** | **Composite** | Priority chain of `FeatureFlagProvider` or `ImageCache` (Memory -> Disk -> Network). |
| **Behavioral** | **Strategy** | Swapping eviction policies (`LRUEviction` vs `TTLEviction`) or sorting modes at runtime. |
| **Behavioral** | **Observer** | `@Observable`, `AsyncStream`, or Combine publishers for state broadcasting. |
| **Behavioral** | **Coordinator** | Moving navigation logic out of Views/ViewControllers into a router object. |

#### Example 1: Decorator Pattern (Clean Networking Interceptors)
```swift
protocol HTTPClient {
    func send(_ request: URLRequest) async throws -> (Data, HTTPURLResponse)
}

final class AuthenticatedHTTPClient: HTTPClient {
    private let wrapped: HTTPClient
    private let tokenProvider: TokenProviding

    init(wrapped: HTTPClient, tokenProvider: TokenProviding) {
        self.wrapped = wrapped
        self.tokenProvider = tokenProvider
    }

    func send(_ request: URLRequest) async throws -> (Data, HTTPURLResponse) {
        var signed = request
        signed.setValue("Bearer \(try await tokenProvider.validToken())", forHTTPHeaderField: "Authorization")
        return try await wrapped.send(signed)
    }
}
```

#### Example 2: Strategy Pattern (Swappable Checkout Pricing)
```swift
protocol DiscountStrategy {
    func apply(to total: Decimal) -> Decimal
}

struct PercentageDiscount: DiscountStrategy {
    let percent: Decimal
    func apply(to total: Decimal) -> Decimal { total * (1 - percent / 100) }
}

struct NoDiscount: DiscountStrategy {
    func apply(to total: Decimal) -> Decimal { total }
}
```

---

### 22. Clean Architecture, MVVM & Coordinator Navigation

In Big Tech iOS codebases, layers point **inward** toward Domain Entities and Use Cases.

```
+-------------------------------------------------------------------+
| Presentation Layer (SwiftUI View / UIKit VC + ViewModel)          |
|   - Pure UI state, user intents, navigation triggers              |
+---------------------------------+---------------------------------+
                                  | depends on
                                  v
+-------------------------------------------------------------------+
| Domain Layer (Pure Swift - Zero UIKit/SwiftUI/Network imports)    |
|   - Entities (Structs), UseCases, Repository Protocols            |
+---------------------------------+---------------------------------+
                                  ^ implements
                                  |
+-------------------------------------------------------------------+
| Data Layer (Infrastructure)                                       |
|   - RepositoryImpl, URLSession, SQLite/CoreData, Keychain         |
+-------------------------------------------------------------------+
```

#### Coordinator Pattern (Decoupled Navigation)
Views emit events (`onSelectProduct(id)`), and the **Coordinator** decides whether to push, present a sheet, or switch tabs:

```swift
@Observable
final class AppCoordinator {
    enum Route: Hashable {
        case detail(productID: String)
        case checkout
    }

    var path = NavigationPath()

    func showDetail(id: String) { path.append(Route.detail(productID: id)) }
    func showCheckout() { path.append(Route.checkout) }
    func popToRoot() { path.removeLast(path.count) }
}
```

---

### 23. Testability & Deterministic Concurrency Testing

Staff engineers enforce **fast, deterministic, flake-free** unit tests.

* **Inject `Clock` / `Date` / `UUID`**: Never call `Date()` or `Task.sleep` directly inside business logic when testing timeouts or debouncing. Inject `any Clock<Duration>` (Swift 5.7+):
```swift
func debounceSearch(clock: any Clock<Duration> = ContinuousClock()) async throws {
    try await clock.sleep(for: .milliseconds(300))
}
// In tests, pass TestClock to advance virtual time instantly with 0ms real wait!
```
* **Protocol Fakes > Mocking Frameworks**: Swift has no runtime reflection mocking like Java/Kotlin. Write tiny hand-rolled `FakeAuthRepository` structs/actors with controllable responses and call counters.
* **Memory Leak Unit Tests**: Assert `weak var sut` is `nil` in `addTeardownBlock` (`XCTest`) to catch retain cycles automatically in CI.

---

## Phase 7: Performance, Modularization & Staff Interview Q&A

### 24. App Launch, Memory Profiling & Jetsam

* **Pre-Main Cold Start (`dyld4`)**: Kernel maps Mach-O -> `dyld4` loads dylibs, rebases ASLR pointers, binds symbols -> ObjC runtime registration -> C++ static constructors / `+load` -> `main()`.
  - **Target**: Pre-main < 400ms; total cold launch < 1.0-1.5s. Minimize dynamic frameworks (prefer static or mergeable libraries).
* **Dirty vs Clean Memory**:
  - **Clean**: Read-only memory-mapped binary/files (OS can evict and reload).
  - **Dirty**: Heap allocations, decoded images, globals. iOS has **no swap**. Crossing the Jetsam High-Water Mark causes instant `SIGKILL` (OOM).
* **Image Memory Math**: Decoded RAM = `width * height * 4 bytes` (ARGB8888). A 4000x3000 photo (2MB JPEG) takes **48MB of dirty RAM**. Always downsample with `CGImageSourceCreateThumbnailAtIndex` to display pixel size.

---

### 25. UIKit Interoperability & 120Hz ProMotion Hitches

* **Frame Budget**: **8.33ms** at 120Hz ProMotion (16.67ms at 60Hz).
* **Hitch vs Hang**: Hitch = missed VSync frame during scroll/animation (`mxAnimationMetric`); Hang = main thread blocked > 250ms.
* **GPU Transforms > Layout Churn**: Animate `.scaleEffect()`, `.offset()`, and `.opacity()` (Core Animation GPU layers) instead of `.frame()` or `.padding()` (CPU layout invalidation).
* **UIKit + SwiftUI**: Use `UIHostingConfiguration` inside `UICollectionViewCell` (iOS 16+) instead of manually nesting `UIHostingController`. Guard `updateUIView` against redundant state writes.

---

### 26. Modularization & Build Systems

* **Interface vs Implementation (`FeatureAPI` vs `FeatureImpl`)**:
  - `FeatureAPI`: Lightweight protocols, models, route enums.
  - `FeatureImpl`: Views, ViewModels, services.
  - Features import other features' `*API` targets only. Changing `FeatureAImpl` does **not** recompile `FeatureBImpl`.
* **Build Time Levers**: Whole Module Optimization (WMO) for release devirtualization, explicit types on complex closures/dictionaries, precompiled XCFrameworks for stable vendor SDKs.

---

### 27. Top Staff Interview Rapid-Fire Q&A

| Interview Question | High-Signal Staff Answer |
|:---|:---|
| **Why does Swift allocate a Side Table for `weak`?** | Keeps the inline 16-byte object header compact; when strong count hits 0, the object's memory frees immediately while the small Side Table safely zeroes `weak` accesses to `nil`. |
| **What is the cost of `any Protocol` vs `some Protocol`?** | `some` preserves concrete type for static dispatch and stack allocation. `any` uses a 5-word existential container (24B buffer + VWT + PWT) and spills to the heap if > 24B. |
| **How do you prevent Actor Reentrancy bugs?** | Synchronous check-and-store before `await` (e.g., store an in-flight `Task` in a dictionary) so concurrent callers await the same task instead of duplicating work or corrupting state. |
| **Why do `@Observable` views outperform `ObservableObject`?** | `ObservableObject` broadcasts `objectWillChange` on any `@Published` mutation, causing invalidation storms. `@Observable` tracks property reads per-field inside `body`. |
| **How do you break retain cycles and test for them?** | Use `[weak self]` in `@escaping` closures, weak delegates, and write `addTeardownBlock { [weak sut] in XCTAssertNil(sut) }` in unit tests. |
| **How do you cut pre-main launch time in half?** | Consolidate dynamic frameworks into static/mergeable libraries (cutting `dyld` rebase/bind symbol work), eliminate `+load` and C++ static initializers. |

---

## Companion Deep-Dive Guides in This Repository

- [swift-language-concurrency-modern-swiftui.md](file:///Users/rahulgoel/ios-system-design/docs/swift-language-concurrency-modern-swiftui.md) (1,074-line deep dive into EM/Staff governance, ASCII layouts, Swift 6 migration)
- [swiftui-animations-guide.md](file:///Users/rahulgoel/ios-system-design/docs/swiftui-animations-guide.md) (Animations from scratch to 120Hz ProMotion & KeyframeAnimator)
- [cheatsheet.md](file:///Users/rahulgoel/ios-system-design/docs/cheatsheet.md) (Production numbers, SLAs, and storage decision tree)
