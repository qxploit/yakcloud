// Command authz is the YakCloud authz service.
//
// Service-as-project (Nx project "authz", tags scope:authz, type:app, lang:go).
// Hexagonal layers live as internal Go packages: internal/domain, internal/application,
// internal/adapters. Depends only on capability ports (libs/contracts); provider adapters
// are wired at the composition root, never imported by domain/application.
package main

import "fmt"

func main() {
	fmt.Println("yakcloud authz service — scaffold (no implementation yet)")
}
