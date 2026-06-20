# identity (service)

**Nx project:** `identity` · **tags:** `scope:identity` `type:app` `lang:go`

Owns users, credentials, sessions, API keys/PATs, OIDC/OAuth2, passkeys, 2FA, and
machine/agent identities. Go, deployed as a single static binary.

- Depends only on capability **ports** (`libs/contracts`) and `scope:platform` libs.
- Cross-context calls go via ports/events — never another service's database (own schema).
- Token signing/verification crypto delegates to the Rust `secrets`/crypto libs.

Targets: `nx build identity` · `nx test identity` · `nx lint identity` · `nx serve identity`.

**Status:** scaffold — no implementation yet.
