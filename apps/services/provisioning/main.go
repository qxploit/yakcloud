// Command provisioning is the YakCloud provisioning service.
//
// Service-as-project (Nx project "provisioning", tags scope:provisioning, type:app, lang:go).
// Hexagonal layers live as internal Go packages: internal/domain, internal/application,
// internal/adapters. Depends only on capability ports (libs/contracts); provider adapters
// are wired at the composition root, never imported by domain/application.
package main

import "fmt"

func main() {
	fmt.Println("yakcloud provisioning service — scaffold (no implementation yet)")
}
