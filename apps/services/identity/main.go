// Command identity is the YakCloud identity service.
//
// Service-as-project: this is ONE Nx project (tags scope:identity, type:app, lang:go).
// Hexagonal layers live as internal Go packages here:
//
//	internal/domain        — entities, value objects, invariants (no outbound deps)
//	internal/application   — use-cases / orchestration
//	internal/adapters      — inbound (gRPC/Connect) + outbound (db, eventbus) wiring
//
// It depends only on capability ports from libs/contracts; provider adapters are wired
// at the composition root, never imported by domain/application. See docs ADR on the
// monorepo architecture.
package main

import "fmt"

func main() {
	fmt.Println("yakcloud identity service — scaffold (no implementation yet)")
}
