# YakCloud

**Simple Cloud. Serious Infrastructure. Cloud Everywhere. Data in Iceland.**

YakCloud is an **AI-native cloud operating platform** — one account, one custodial wallet,
one API, one dashboard, orchestrating many providers behind capability ports, and replacing
them with native infrastructure over time without customer-visible rewrites.

This is the `yakcloud` **Nx polyglot monorepo**. DNS is a separate product/repo, QuackDNS,
consumed here through the `dns` capability port.

## Layout

```
apps/
  gateway/                TypeScript — the single inbound door (BFF)
  services/<name>/        one project per bounded context
                          Go (default) · secrets=Rust · ai=Python
libs/
  contracts/              protobuf-generated types/ports (the graph root)
  adapters/<port>/<prov>/ provider adapters (Go) — anti-corruption layers
  platform/{go,ts,rust,py}/  cross-cutting shared libs
contracts/                buf workspace: proto source of truth
tools/generators/         `nx g` generators for services & adapters
docs/                     architecture + ADRs
```

## The architecture is enforced, not just documented

Every project is tagged `scope:<context>` + `type:<layer>` + `lang:<language>`, and
`@nx/enforce-module-boundaries` (in `eslint.config.mjs`) turns the hexagonal rules into lint
errors — e.g. an `adapter` importing a service's `domain` fails CI. See
[ADR-0001](docs/adr/0001-nx-monorepo-architecture.md).

## Common commands

```bash
pnpm install                       # install (Node/TS); Go & Rust resolve via go.work / Cargo
nx graph                           # visualize the project graph
nx show projects                   # list all projects
nx run-many -t build               # build everything (Go/Rust/Python/TS)
nx affected -t lint test build     # only what changed
nx codegen contracts               # regenerate code from protobuf (buf)

# scaffold new units (always correctly tagged):
nx g @yakcloud/generators:service <name>
nx g @yakcloud/generators:adapter --port=<port> --provider=<provider>
```

## Toolchain

Node 22 · pnpm 9 · Go 1.23+ · Rust 1.82+ · Python 3.12+ · Nx 23 · buf. Deploys to **K3s +
Argo CD GitOps** on **FlokiNET Iceland**.

## Status

Architecture + scaffold: the full service and Phase-0 adapter set exists as tagged,
building Nx projects with enforced boundaries. Business logic is next, starting with a
vertical slice (order → wallet hold → fake compute adapter → provisioning saga → capture).
