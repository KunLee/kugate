# KuGate project plan

[KunLee/kugate](https://github.com/KunLee/kugate) · Living engineering guide · Draft 0.1 · 20 December 2026

**Purpose** — Help several applications share a third-party API allowance without overwhelming the provider or silently replaying business operations. Deliver a small Go binary that developers can run locally and operators can observe.

**Current position** — The Lab 01 starter is extracted and its baseline recorded. Lab 00, a mock provider, comes first. The roadmap describes proposed behaviour. Verify the checked-out branch before marking anything complete.

**Design** — Mechanisms, the adapter contract and open decisions live in [architecture/KuGate-Architecture-V1-Review-zh.md](architecture/KuGate-Architecture-V1-Review-zh.md). The MVP (v0.1–v0.4) implements only the subset that document marks as MVP scope. Everything else there is a reviewed proposal, not a commitment.

**Next action** — Build the Lab 00 mock provider in `cmd/mockprovider`. Then return to Lab 01 and implement shared pacing in `pace.go`. Keep each patch small enough to explain line by line.

[Setup](#1-first-session) · [Architecture](#2-architecture-and-ownership) · [Roadmap](#3-roadmap) · [Build steps](#4-implementation-backlog) · [Verification](#5-verification-and-release) · [Handover](#6-maintaining-this-plan)

## 1. First session

### Prepare the Windows clone

1. Open PowerShell in the existing clone. Run `git status --short --branch`, `git remote -v` and `go version`. Keep local edits intact.
2. If Go is missing, install the [current stable Windows MSI](https://go.dev/dl/) for the machine architecture. Reopen VS Code and PowerShell. Run `Get-Command go` and `go version` again.
3. Install [Go for VS Code](https://marketplace.visualstudio.com/items?itemName=golang.Go). Open a Go file and accept the language server prompt. Add the debugger when needed. The command line works independently of the editor.
4. Keep this document at `docs/PROJECT_PLAN.md`. If the starter is absent, extract `kugate-lab01.zip` into a temporary folder. Review and copy the five files below into the root, merging any existing README. The archive already contains the module definition. Skip `go mod init`.
5. Confirm that `go env GOMOD` resolves to this clone's `go.mod`. The starter declares Go 1.22 as its language baseline. Use a maintained toolchain for development.

| Starter file | What to inspect |
| --- | --- |
| `go.mod` | Module path `github.com/KunLee/kugate` |
| `main.go` | Local echo server, reverse proxy, health route and handler wiring |
| `pace.go` | Middleware that initially forwards immediately |
| `main_test.go` | HTTP forwarding test and concurrent dispatch experiment |
| `README.md` | Quick start for the lab |

### Go for .NET developers

| .NET ecosystem | Go equivalent |
| --- | --- |
| .NET SDK | Go SDK |
| C# Dev Kit | Go VS Code extension |
| `dotnet build` | `go build` |
| `dotnet run` | `go run .` |
| `dotnet test` | `go test ./...` |
| `.csproj` | `go.mod` (rough equivalent) |
| NuGet | Go modules |
| Roslyn language services | gopls |
| .NET debugger | Delve (`dlv`) |

### Establish a baseline

Run from the directory containing `go.mod`.

```powershell
go test -v -count=1 ./...
go vet ./...
go run .
```

In another PowerShell window, exercise the proxy using synthetic data.

```powershell
curl.exe "http://127.0.0.1:8080/jobs?id=7"
curl.exe "http://127.0.0.1:8080/healthz"
```

Look for the original URI and `"via":"local"` in the first response. The second returns `ok` without contacting the echo server. Stop the process with Ctrl+C. If port 8080 is occupied, change the local listener and both example URLs together.

### Lab 00 | Mock provider

KuGate needs something realistic to protect. Build a small stand-in for a third-party API as a second executable in the same module. Use the standard library only. Later labs add provider behaviours one at a time so each KuGate feature has a reproducible problem to solve. Describe behaviours generically and never name real providers or organisations in the repository.

```text
cmd/mockprovider/main.go     thin entry point: flags, wiring, ListenAndServe
internal/mockprovider/       handlers and simulation state, reusable from tests
```

The thin entry point lets KuGate tests start the same provider with `httptest.NewServer(mockprovider.New(...))` in place of an ad-hoc echo server. The Lab 01 `main.go` stays at the root until v0.1 task 01. Run each executable separately: `go run .` for the gateway and `go run ./cmd/mockprovider` for the provider.

**Lab 00 scope**

1. Listen on `127.0.0.1:9090`. Accept `-addr` through the standard `flag` package.
2. `GET /health` returns `ok`.
3. `GET /api/orders` returns a hard-coded JSON list of synthetic orders with `Content-Type: application/json`.
4. `GET /api/orders/{id}` returns one order or 404. Use Go 1.22 routing patterns and `r.PathValue("id")`.
5. Log method, path and a millisecond timestamp for each request.
6. Add table-driven handler tests with `httptest.NewRecorder`. Cover a list, a found order, a missing order, a wrong method and health.

Out of scope for Lab 00: storage, authentication, rate limiting, config files, Docker and third-party packages.

```powershell
go run ./cmd/mockprovider
# in another window
curl.exe http://127.0.0.1:9090/health
curl.exe http://127.0.0.1:9090/api/orders
curl.exe http://127.0.0.1:9090/api/orders/1
curl.exe -i http://127.0.0.1:9090/api/orders/999
```

**Lab exit** — All four calls behave as described, tests pass under `go test ./...` and `go vet ./...` is clean. Explain the difference between `package main` in `cmd/mockprovider` and the importable `internal/mockprovider` package, and why `internal` cannot be imported by other modules.

**Later provider behaviours** — Add each one when the matching KuGate milestone needs it. Exclude `/health` and `/admin/*` from quotas and statistics.

| Stage | Behaviour | Needed by |
| --- | --- | --- |
| P1 | `GET /admin/stats` with per-request arrival timestamps, and `POST /admin/reset` | v0.2 spacing evidence measured at the provider |
| P2 | Fixed-window quota returning 429 with `Retry-After` in seconds, as an HTTP date or deliberately malformed. Keep the quota model replaceable | v0.2 and v0.3 task 10 |
| P3 | Configurable latency through flags | v0.2 in-flight cap, v0.3 deadlines |
| P4 | Failure injection for 500, 502, 503 and dropped connections | v0.3 tasks 09 and 12 |
| P5 | `POST /api/orders` honouring `Idempotency-Key`, with duplicate creates counted in stats | v0.3 lost-write scenario |
| P6 | OAuth token endpoint and token expiry returning 401 | v0.5 credential refresh |
| P7 | Temporary lockout after sustained excess requests | v0.3 pause scope, v0.4 demo |

Prefer flags over a config file until the gateway's configuration format is settled.

### First coding exercise

1. Run `go test -run TestBurst -v -count=1`. Save the first and last arrival times. This test exercises middleware directly. It does not measure network throughput.
2. Find where `gateway` calls `pace(proxy)`. In ASP.NET Core terms, distinguish pipeline construction from per-request execution. Which scope is shared by every caller?
3. Create one 200 ms ticker in the shared scope. Inside the returned handler, use `select` to wait for a tick or request cancellation. Call the next handler only on admission. A separate sleep in each request delays the whole burst together.
4. Run the optional check below. It should fail before implementation and pass afterwards. Expect ten dispatches over roughly two seconds with a fresh ticker. Exact timing varies.

```powershell
$env:CHECK_PACE = "1"
try {
    go test -run TestBurst -v -count=1 -timeout 10s
} finally {
    Remove-Item Env:CHECK_PACE -ErrorAction SilentlyContinue
}
go fmt ./...
go vet ./...
go test -count=1 ./...
```

5. Add `TestCancelledWaiter`. Hold admission closed, cancel the waiting request, and assert that the handler exits promptly with zero upstream calls. Use a controlled channel for this test.
6. Explain who stops the ticker. A defer in the constructor fires as soon as it returns the handler. Give the running server ownership of cleanup when introducing shutdown.

**Lab exit** — Show before and after timings, explain the closure lifetime and demonstrate cancellation. The optional test catches early dispatch only. A ticker alone gives no FIFO guarantee, queue bound or strict rolling quota.

## 2. Architecture and ownership

Consider a nightly bulk export and an interactive update sharing one provider account. Both adapters can scale independently. KuGate coordinates requests by the provider's quota scope. An adapter instance count must never multiply its allowance.

```mermaid
flowchart TD
    B[Durable broker] --> A[Integration worker]
    A --> G
    P[Personal application] --> G
    subgraph G[KuGate]
        R[Resolve fixed route] --> Q[Bounded admission]
        Q --> L[Rate and concurrency checks]
        L --> H[HTTP transport]
    end
    H --> U[External API]
    Q --> M[Metrics and logs]
    H --> M
    A -->|Schedule deferred work| B
```

| Component | Owns |
| --- | --- |
| Worker or SDK | Mapping, business idempotency, schedules, reconciliation and durable retry decisions. Carries its own token only until v0.5 |
| Broker such as Azure Service Bus | Persistent backlog, scheduled delivery and dead letters |
| KuGate | Caller authentication, destination selection, short waits, dispatch rate, in-flight cap, deadlines, safe-read retries, outbound OAuth token acquisition, refresh and injection, audit and attempt telemetry |
| Secret store such as Key Vault | Client secrets and refresh tokens, read by KuGate with a managed identity |
| Optional inbound gateway | Published endpoints, webhook access and consumer policies |
| Provider | Authoritative quota and response semantics |

**Deployment boundary** — Start on loopback with a single process. An integration pilot can put a private KuGate endpoint between adapter workers and an approved sandbox API. Inbound webhooks retain their own route. Account for direct callers that bypass the gateway. Document the residual allowance before enabling a route.

**What belongs in KuGate** — Put a capability in KuGate when it is generic: it needs no understanding of the payload and no durable business state. Traffic control, failure-aware scheduling, safe retries, outbound credentials, caller authentication, audit and telemetry qualify. Mapping, business idempotency, schedules, durable retries and reconciliation stay with the worker.

**Scope limits** — Keep payload mapping, durable job storage, a developer portal and AI-specific policy outside the MVP. Use synthetic examples in the public repository. Keep actual organisations, credentials, logs and topology in private deployment configuration.

## 3. Roadmap

Planning assumption of 5–7 hours per week for one developer. Review after the first two sessions. The four-week target is a local demonstration. Pilot and production readiness depend on measured results.

| Target | Window | Demonstrable outcome | Go focus |
| --- | --- | --- | --- |
| Lab 00 | First session | Mock provider serves orders on port 9090 | Packages, `net/http`, routing patterns, JSON, table tests |
| Lab 01 | Next one or two sessions | Ten requests visibly paced | Handlers, closures, channels, context |
| v0.1 | Week 1 | Configured reverse proxy with a separate mock | Packages, errors, HTTP tests |
| v0.2 | Week 2 | Two callers share a bounded scheduler | Goroutines, synchronisation, timers |
| v0.3 | Week 3 | Throttling and failures handled predictably | Deadlines, state machines, interfaces |
| v0.4 | Week 4 | Reproducible local MVP and metrics | Benchmarks, profiling, builds |
| v0.5 | After MVP | KuGate owns outbound OAuth and caller authentication | Concurrency, token lifetimes, interfaces |
| v0.6 | When replicas are needed | Multiple replicas share one budget | Atomic operations and failure handling |
| v1.0 | After pilot | Operable, supported release | Compatibility, reliability and operations |
| v1.x | Discovery | Optional AI workloads | Streaming and cancellation |

## 4. Implementation backlog

### v0.1 | Make the proxy reusable

- [ ] **01** Separate the demo echo server from the real executable and point the gateway at the Lab 00 mock provider. Retain `httptest` fixtures in tests, preferably backed by `internal/mockprovider`. Move the gateway entry point from the root to `cmd/kugate`. Update the README and all run commands in the same change.
- [ ] **02** Add `internal/config` with typed structs, strict validation and table-driven tests. Select a maintained YAML parser and record the dependency decision. Reject unknown keys, duplicate routes, invalid durations, missing quota groups and conflicting limits at startup.
- [ ] **03** Implement `validate` and `serve` using the standard flag package first. Map named routes to fixed upstream origins. Strip the matched prefix once and preserve escaping, method, body, query, status and end-to-end headers. Keep health checks local.
- [ ] **04** Configure timeouts and shutdown. Stop admission, cancel queued work, drain active calls within a deadline and close idle connections. Test termination while a response is in flight.

Proposed configuration for v0.2. The starter has no YAML loader. These numbers describe a local experiment. Key names follow design §15.5. `path_prefix` matches by prefix. `strip_prefix` removes the matched prefix once before forwarding. `method` is optional and lets one prefix carry different policies per method.

```yaml
listen: "127.0.0.1:8080"
quota_groups:
  demo-account:
    min_interval: 200ms
    max_in_flight: 3
    max_waiting: 20
    max_wait: 2s
    fallback_cooldown: 30s
routes:
  - name: demo
    path_prefix: /demo/
    strip_prefix: true
    upstream: "http://127.0.0.1:9090"
    quota_group: demo-account
    timeout: 5s
```

**Exit** — A local mock receives `/jobs?id=7` from `/demo/jobs?id=7`. An unknown route returns 404 with zero dispatches. A bad config exits before binding the port.

### v0.2 | Control actual dispatch

- [ ] **05** Create one scheduler per configured quota group. Resolve groups from trusted configuration. Two routes may deliberately share one group. Keep unrelated groups independent.
- [ ] **06** Add FIFO waiting with a bounded queue and deadline. Remove cancelled entries promptly. Refuse overflow or an expired local wait with 429 and a documented reason. Send Retry-After only when a useful estimate exists.
- [ ] **07** Admit only when both a slot and the next dispatch time are available. Space starts from the last actual dispatch. Never accumulate missed ticks. Release the slot on completion, cancellation or transport error, including streamed bodies.
- [ ] **08** Inject time into the scheduler for deterministic tests. Ensure shutdown unblocks every waiter. Run concurrent tests with the race detector.

**Exit** — With an immediately available first slot and fast responses, 100 accepted requests at 200 ms spacing need at least 19.8 seconds between first and last starts. For this experiment use 100 waiting slots, 25 seconds maximum wait and 30 seconds total timeout. Restore the small defaults and verify overload rejection separately. A minimum interval controls spacing. Model daily or rolling provider quotas separately.

### v0.3 | Handle downstream failure

- [ ] **09** Carry one total deadline through waiting and transport. Surface upstream status codes. Distinguish local rejection from provider 429 in metrics. Map transport failure to 502, open circuit to 503 and upstream deadline expiry to 504.
- [ ] **10** On a provider 429, parse Retry-After as seconds or an HTTP date. Pause the affected group, reject waits beyond their budget and allow unrelated groups to continue. Define a bounded fallback for missing or malformed values.
- [ ] **11** Default to one application-level attempt. Make extra attempts opt-in for eligible bodyless GET or HEAD requests only. Each attempt must re-enter admission and fit the original deadline. Use bounded jitter and verify actual upstream attempts, including transport behaviour.
- [ ] **12** Open a circuit for sustained transport failures or selected 5xx responses. Allow a single recovery probe after cooldown. Keep authentication and quota failures separate. Never automatically replay an ambiguous write. Return it to the worker for reconciliation.

**Exit** — Script a 429, a recovery, a timeout after a simulated write and a broken upstream. Verify pause scope, recovery and exactly one observed write in that scenario. Record who owns each retry.

### v0.4 | Demonstrate the MVP

- [ ] **13** Add structured logs with route, outcome, duration and attempt count. Export queue depth, in-flight requests, wait time, upstream latency, rejections and breaker state. Use bounded labels. Exclude bodies, query strings, credentials and raw customer identifiers.
- [ ] **14** Build a repeatable demo with two independent callers, one mock provider and a fault switch. Compare direct traffic with proxied traffic using the same workload. Report dispatch timestamps, p50/p95 latency, errors and configuration.
- [ ] **15** Add Linux CI for formatting, vet, tests, race checks and build. Smoke-test Windows. Package a binary and container. Provide a clean-clone walkthrough, sample configuration and troubleshooting guide.

**Exit** — Another developer can reproduce the demo without cloud accounts or provider keys and distinguish queue delay from upstream latency.

### v0.5 to v1.x | Expand when required

| Stage | Implementation sequence | Evidence required |
| --- | --- | --- |
| v0.5 | Add caller authentication mapped to allowed routes. Add a secret-store interface with local and Key Vault implementations. Cache one token per credential, merge concurrent refreshes, inject `Authorization`, strip caller credentials before forwarding. On 401 refresh once and re-admit one retry. See design D15 | A burst of expired-token responses triggers one refresh per credential. Workers hold no provider secrets. Synthetic secret markers never appear in logs, metrics or upstream requests to other hosts |
| v0.6 | Define shared state semantics, evaluate Redis atomic admission, implement cooldown sharing and decide outage behaviour per group. Share token caches or refresh leadership across replicas | Two replicas obey a single allowance during load, restart and store interruption. Strict groups stop dispatching when coordination is lost |
| v1.0 | Complete private pilot, threat review, upgrade and rollback rehearsal, operating guide and release policy | Named operator, agreed service targets, measured load results and successful rollback |
| v1.x | Prototype streaming cancellation, token accounting and model budgets independently | A cancelled stream releases capacity. Estimated and billed usage are reconciled |

## 5. Verification and release

### Regression cases

| Scenario | Observable pass condition |
| --- | --- |
| Two routes share a quota | Combined dispatch timestamps satisfy the same minimum spacing |
| One slow provider | In-flight count stays within the configured cap. Other groups continue |
| Full queue | Excess caller receives 429 promptly and never reaches the provider |
| Cancel while waiting | Queue capacity returns and the cancelled request never dispatches |
| Shutdown under load | All waiters exit, active calls drain or time out, process terminates |
| Untrusted destination | Caller-supplied Host, absolute URL or forwarding headers cannot change the configured origin |
| Sensitive input | Synthetic secret markers are absent from logs, traces and metric labels |
| Write response lost | Worker receives a failure for reconciliation. No automatic write replay |

### Per-change checks

```powershell
go fmt ./...
git diff --check
go vet ./...
go test -count=1 ./...
go build ./...
```

Run `go test -race ./...` on a supported runner with cgo and a compatible C compiler. Use Linux CI if the Windows toolchain lacks these. Once benchmarks exist, run `go test -bench=. -benchmem ./...`. Keep timing assertions deterministic where possible. Record OS, Go version, commit, workload and repeat count for published results.

### Pilot checklist

1. Select a low-risk read-only sandbox route. Agree on its allowance, upstream timeout, acceptable queue delay and rollback owner. Keep the existing adapter path available.
2. Restrict ingress to authorised workloads, require protected transport, validate upstream certificates, restrict egress and test redaction. Ensure quotas cover the chosen replica count and any bypass traffic.
3. Send a small share of reads through KuGate. Compare error rates, latency, quota consumption and backlog with the baseline. Avoid duplicating writes.
4. Pause admission if limits are breached. Drain work, restore the previous endpoint with its original rate controls and reconcile uncertain outcomes. Verify recovery before resuming.
5. Record the result and remaining risks. Choose a licence before inviting external reuse. Document supported Go versions, dependency updates and release ownership.

## 6. Maintaining this plan

Keep this file at `docs/PROJECT_PLAN.md`. Let the README describe what runs today. Link here for planned work. Track individual defects and tasks in issues. For significant choices, add a short decision record under `docs/decisions/` with context, alternatives, outcome and reversal cost.

### Key documents

| Document | Purpose |
| --- | --- |
| `README.md` | What KuGate does and how to use it today |
| `docs/PROJECT_PLAN.md` | What we are building, why and in what order |
| [`docs/architecture/KuGate-Architecture-V1-Review-zh.md`](architecture/KuGate-Architecture-V1-Review-zh.md) | How it is designed: mechanisms, HTTP contract, failure handling, Go implementation guidance and open decisions D01–D15 |
| `AGENTS.md` | How AI coding agents should work on this repository |

The plan owns scope and order. The design document owns mechanisms. When they disagree, update both in the same change.

### Target repository layout

This is the end state. Introduce a directory only when a task needs it. Don't scaffold empty packages up front. The milestone beside each entry is when it first becomes necessary.

```text
kugate/
├── .github/workflows/        CI (v0.4)
├── .vscode/launch.json       run and debug configurations
├── cmd/
│   ├── kugate/               gateway entry point (v0.1)
│   └── mockprovider/         mock provider entry point (Lab 00)
├── internal/
│   ├── config/               strict load and validation (v0.1)
│   ├── gateway/              http.Handler, ReverseProxy, route table (v0.1)
│   ├── transport/            RoundTripper wrapper: admission, attempt loop, body release (v0.2)
│   ├── scheduler/            per-group pacing, queue, in-flight cap, cooldown, breaker state (v0.2)
│   ├── policy/               pure functions: error classes, backoff, Retry-After, deadlines (v0.3)
│   ├── telemetry/            slog, metrics, OpenTelemetry, audit (v0.4)
│   ├── auth/                 caller authentication (v0.5)
│   ├── credentials/          OAuth token cache, merged refresh, injection (v0.5)
│   ├── secrets/              secret-store interface, local and Key Vault (v0.5)
│   └── mockprovider/         simulated third-party API (Lab 00)
├── configs/                  sample configuration, synthetic values only
├── docs/
│   ├── PROJECT_PLAN.md
│   ├── architecture/         design documents
│   │   └── KuGate-Architecture-V1-Review-zh.md
│   ├── decisions/
│   └── learning/
├── tests/e2e/                whole-system demo tests (v0.4)
├── go.mod
├── go.sum
├── README.md
├── AGENTS.md
├── CONTRIBUTING.md
├── Dockerfile                (v0.4)
└── LICENSE
```

**Layout rules**

- One folder is one package. Name packages for what they do. Avoid `utils`, `common`, `models` and `pkg/`.
- Keep `cmd/*/main.go` thin: flags, configuration, wiring and start-up. Behaviour lives in `internal/`.
- Unit tests sit beside the code as `*_test.go`, with fixtures in `testdata/`. Only whole-system tests go under `tests/e2e/`.
- Dependencies point one way, as in design §15.1: `cmd/kugate` → `gateway` → `transport` → `scheduler` → `policy`. `transport` → `credentials` → `secrets`, and `gateway` → `auth`. `cmd` loads `config`, wires `telemetry` and passes plain values down, so other packages don't import `config`.
- Keep the route table inside `gateway` until it grows. Retry loops live in `transport`, retry decisions in `policy`, and breaker state in `scheduler`, so there are no separate `retry` or `breaker` packages.
- Merge before splitting. A separate package for a limiter, proxy or resilience helper waits until a second implementation or a size problem justifies it.

**Working agreement** — The maintainer is both the architect and the implementing engineer. During the learning phase the maintainer writes the core scheduling and concurrency code and should be able to reason about it independently. A coding assistant can explain the underlying Go mechanisms, challenge architectural decisions, provide failing tests, review a patch or implement a requested change. Check existing files and local instructions first. Preserve unrelated work. Mark a task complete only when its exit evidence is available.

**Suggested first commits**

1. `docs: record KuGate scope and roadmap`
2. `test: establish local proxy and burst baseline`
3. `feat: add mock provider with orders and health endpoints`
4. `feat: pace concurrent requests and honour cancellation`

### Session handover

Update this block after each working session. Replace assumptions with verified results.

| Field | Entry (20 December 2026) |
| --- | --- |
| Current milestone | Lab 00, then Lab 01 |
| Last verified commit | `1920375` plus uncommitted starter files |
| Completed | Starter extracted to repo root. Go 1.27.5 windows/amd64. `go vet` clean, `gofmt` clean, TestForward and TestBurst pass. Demo returns `"via":"local"` and `ok` |
| Baseline | All ten TestBurst arrivals at +0s. `CHECK_PACE=1` fails as expected: request 2 arrived too early at 0s |
| Next task | Build the Lab 00 mock provider. Then implement the shared ticker in `pace.go` and add `TestCancelledWaiter` |
| Open decisions | Licence, provider quota model, acceptable pilot latency, gateway config format |
| Evidence to capture | Lab 00 curl output and test results. Lab 01 after timings, cancellation result, closure lifetime explanation |

### References

- [Go installation](https://go.dev/doc/install) and [VS Code Go tools](https://github.com/golang/vscode-go/blob/master/docs/tools.md)
- [HTTP reverse proxy](https://pkg.go.dev/net/http/httputil#ReverseProxy), [context](https://pkg.go.dev/context) and [HTTP test utilities](https://pkg.go.dev/net/http/httptest)
- [Race detector](https://go.dev/doc/articles/race_detector) and [Go testing](https://pkg.go.dev/testing)
