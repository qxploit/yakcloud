# YakCloud — Technology Decisions Register

> The single source of truth for *what we chose and why*. Every architecture chapter, ADR,
> and project must stay consistent with this file. The monorepo mechanics are in
> [ADR-0001](adr/0001-nx-monorepo-architecture.md). *Last updated 2026-06-20.*

## §1 — Polyglot language strategy (by subsystem, not convenience)

Language is chosen by subsystem responsibility; crossing a boundary needs an ADR. Enforced
in the Nx graph by `lang:` + `type:` tags (see ADR-0001).

| Language | Owns | Why |
|---|---|---|
| **Go** | Control-plane + orchestration services (identity, organizations, authz, catalog, orders, **wallet**, **payments**, **billing**, metering, marketplace, support, status, notifications, audit), the **provisioning saga**, automation, scheduler, all **resource services**, **provider adapters**, workers, k8s operators, and the `yak` **CLI** | Static single-binary deploys, first-class gRPC/Connect, goroutine concurrency for provider fan-out, fastest compiled test loop, the cloud-infra ecosystem's language |
| **TypeScript** | Experience + developer tier: API **gateway/BFF**, **web**/admin/dev-portal (Next.js), the **MCP server**, and the **TS SDK** | One language+types browser→BFF→SDK; richest UI ecosystem; idiomatic generated Connect clients |
| **Rust** | **Security-critical**: the **secrets** service, crypto, auth-token signing, sandboxing, edge agents; native DNS engine (QuackDNS) | Memory safety without GC where a bug is a CVE; no runtime to exploit |
| **C++** | **Data plane**: authoritative DNS serving, anycast/edge, reverse proxy, storage engine, packet processing (mostly QuackDNS + native infra, Phase 2+) | Microsecond packet/zone latency; zero-overhead memory/NIC control |
| **Python** | **AI/ML only** (YakAI): inference, infra/log analysis, LLM/agent tooling, data pipelines | The ML/LLM ecosystem is Python-native; isolated off the request path |

**Glue:** every language consumes the same **protobuf contracts** (`/contracts` → `buf generate` →
Go/Connect + TS today, Rust/Python as needed). That is the only reason five languages don't become five integrations.

## §2 — Evaluated-and-justified choices

- **Event bus → NATS JetStream** (now). Single Go binary; pub/sub + durable queues + replay + dedup in one, pairs with the transactional outbox. *Rejected:* Kafka (ops weight; revisit as a later analytics sink), RabbitMQ (JetStream covers it with less ops).
- **Mobile → Flutter.** One rendering engine ⇒ identical UI iOS/Android, strong offline, native-class perf, `xterm.dart` for SSH. *Rejected:* React Native (native-module churn outweighs the TS-sharing win for a flagship).
- **Desktop → Tauri.** Rust core + OS webview ⇒ ~10MB, secure-by-default, reuses the web design system; Rust backend fits SSH/SFTP. *Rejected:* Electron (Chromium bloat/attack surface), native (3× cost).
- **Search → OpenSearch** (Apache-2.0) over Elasticsearch (SSPL). Deferred until catalog/log search needs it.
- **Secrets → SOPS+age now** behind a Secrets port → **Rust secrets service** later. *Rejected:* day-one Vault (premature ops weight).
- **CLI → Go (`yak`).** Single static cross-platform binary, no Node runtime on operators' machines.
- **GraphQL → deferred**, gateway-fronted; REST/OpenAPI (external) + gRPC/Connect (internal) now.

## §3 — Confirmed stack

| Concern | Choice |
|---|---|
| Monorepo / build | **Nx 23 + pnpm**, polyglot via `nx:run-commands` (Go/Rust/Python) — two repos: `yakcloud/`, `quackdns/` |
| Contracts | **Protobuf + buf + Connect** (internal), **OpenAPI** (external); SDKs generated |
| Datastore | **PostgreSQL 16**, schema-per-service (no cross-schema access) |
| Cache / locks | **Redis 7** (ephemeral only) |
| Object storage | **MinIO** (S3-compatible, Iceland); AWS-S3/GCS/Azure are adapters |
| Deploy | **K3s + Argo CD GitOps** on **FlokiNET Iceland** bare metal; 4-phase independence |
| Provisioning | **Ansible** (nodes) + **Terraform** (API resources) |
| Ingress/TLS | **Traefik + cert-manager + Let's Encrypt** |
| Observability | **OpenTelemetry → Prometheus / Grafana / Loki / Tempo** |
| CI/CD | **GitHub Actions** (self-hosted Iceland runner) + Argo CD; `nx affected` + `buf breaking` |

## §4 — The invariants (never traded away without an ADR)

1. **Capabilities, not providers** — business code depends only on ports; provider names live only in `adapters/` (Nx-boundary-enforced).
2. **The customer sees only YakCloud.**
3. **Contracts before code** — protobuf/OpenAPI is the source of truth; SDKs generated.
4. **Events + transactional outbox** — emit iff state committed; NATS JetStream.
5. **Idempotent & compensating** — every externally-visible op takes an idempotency key; sagas compensate. *(Proven by the provisioning slice.)*
6. **Multi-tenant by construction** — Org→Team→Project on every row/event/request.
7. **Secure by default** — least privilege, internal mTLS, provider creds are crown jewels.
8. **Observable by default** — correlation id + OTel everywhere.
9. **Data in Iceland** — residency is a first-class, enforced, auditable constraint.
10. **Three faces** — every capability ships REST/gRPC + events + an MCP tool.
11. **Modular monolith of real seams** — deploy lean; hard module boundaries so any service extracts without a rewrite.
12. **Reversible, recorded** — big choices are ADRs; expensive-to-reverse ones (ports, tenant model, event contracts) made slowly.

## §5 — How this is enforced

Not by hope — by the Nx project graph + `@nx/enforce-module-boundaries` tag constraints
(ADR-0001). Illegal dependencies fail `nx lint`; `nx affected` scopes CI; `buf breaking`
guards contracts. The provisioning vertical slice (`nx test provisioning`) proves the
money+resource saga (hold → create → capture, compensate on failure) end-to-end.
