# 0001 — Nx polyglot monorepo: structure, tags, and enforced boundaries

- Status: Accepted (2026-06-20)
- Deciders: YakCloud architecture

## Context

YakCloud is intentionally polyglot (Go control-plane, TypeScript edge, Rust security-critical,
C++ data-plane, Python AI). We need one repository that gives a single project graph,
incremental/affected builds, cached tasks, and — crucially — **architecture enforced by
tooling, not convention**. An earlier attempt was a flat tree of README stubs with no
`project.json`, no graph, and a hand-rolled regex "lint" for provider names. It enforced
nothing. This ADR replaces it.

## Decision

### 1. Real Nx workspace, `apps/` + `libs/`
Nx 23 + pnpm. Deployables live in `apps/` (the gateway, each service, clients); everything
else in `libs/` (`contracts`, `platform/*`, per-context code, `adapters/*`). Every buildable
unit — in any language — is a first-class Nx **project** with a `project.json`.

### 2. Service-as-project (not layer-split libs)
Each service is **one** Nx project. Hexagonal layers (`domain`, `application`, `adapters`)
are *internal packages of that service's language*, not separate Nx libs. This fits a
Go-heavy backend far better than splitting every context into three TS-style libs, while
still giving per-service affected/caching. Provider adapters are separate projects so they
are independently built, affected, and boundary-checked.

### 3. Tags are the architecture
Every project declares three tag families in its `project.json`:

- `scope:<context>` — bounded context (`identity`, `wallet`, `compute`, …) or area
  (`contracts`, `platform`, `shared`).
- `type:<layer>` — `port | util | domain | application | adapter | feature | ui | app`.
- `lang:<language>` — `go | ts | rust | python | cpp` (informational/tooling).

### 4. Boundaries enforced by `@nx/enforce-module-boundaries`
`eslint.config.mjs` encodes the hexagonal rules as tag constraints. The load-bearing ones:

| source `type:` | may depend on |
|---|---|
| `port` | `port` only (contracts depend on nothing) |
| `domain` | `domain`, `port`, `util` |
| `application` | `application`, `domain`, `port`, `util` |
| **`adapter`** | **`port`, `util` only** — never domain/application |
| `app` | `application`, `domain`, `adapter`, `feature`, `ui`, `port`, `util` (composition root) |

Plus scope isolation: `contracts`→`contracts`; `platform`→`platform`+`contracts`;
`shared`→`shared`+`platform`+`contracts`. Per-business-context isolation entries are
appended by the generator. A project's multiple tags are **ANDed** — every matching rule
must pass. This is what makes "capabilities, not providers" mechanically true.

### 5. Polyglot via `nx:run-commands`, not fragile plugins
Go/Rust/Python projects are real graph nodes whose `build`/`test`/`lint` targets shell out
(`go build`, `cargo build`, `python -m compileall`). `go.work` ties Go modules; a root
`Cargo.toml` is the Rust workspace. No dependency on community Nx language plugins that lag
Nx releases. Contracts codegen is an Nx target running `buf generate`.

### 6. Generators are how it scales
`nx g @yakcloud/generators:service <name>` and `nx g @yakcloud/generators:adapter --port --provider`
stamp a new project with the correct path, tags, source skeleton, and `go.work` registration.
The full service + Phase-0 adapter set was generated this way, guaranteeing consistency.

## Consequences

**Positive**
- Architecture violations fail `nx lint` (proven: an illegal `type:port → type:app` import errors).
- `nx affected` / caching work across all languages; one `nx run-many -t build` builds the whole graph.
- New services/adapters are one command and always correctly tagged.

**Negative / caveats**
- `enforce-module-boundaries` only lints **TS/JS** imports. Go/Rust/Python boundaries rely on
  their module systems + the Nx graph; a tag-graph validator for non-TS is a follow-up.
- **The Nx `ts` preset ships no tsconfig `paths`, so boundaries silently enforce nothing until
  you add them.** We add `baseUrl` + `paths` in `tsconfig.base.json` mapping each `@yakcloud/*`
  package to its source entry. (This bit us once; documented so it doesn't again.)
- Two mental models (Nx projects vs Go/Cargo workspaces) coexist; the generators hide the seam.

**Neutral**
- C++ (data-plane) projects will follow the same `run-commands` pattern when introduced (mostly in QuackDNS).

## Alternatives considered
- **Flat README tree (v1):** rejected — not an Nx workspace; enforced nothing.
- **Full layer-splitting per context (domain/application/data-access libs):** rejected — TS-idiomatic
  but ~150+ projects and awkward for Go; service-as-project is the right granularity for a polyglot, Go-heavy backend.
- **Community language plugins (@nx-go, @monodon/rust):** deferred — version lag against Nx 23; `run-commands` is robust and sufficient.
