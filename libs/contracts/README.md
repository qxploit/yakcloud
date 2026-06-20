# contracts

**Nx project:** `contracts` · **tags:** `scope:contracts` `type:port` `lang:ts`

The source of truth for every cross-service interface. Protobuf lives in the top-level
[`/contracts`](../../contracts) directory (buf); `nx codegen contracts` generates typed
clients/servers for every language into `gen/`. This TS project is the barrel the
experience tier imports.

**Boundary:** depends on nothing (`scope:contracts` may only depend on `scope:contracts`).
Everything else may depend on it. This is what makes "capabilities, not providers" real.

**Status:** scaffold — proto + codegen wired next.
