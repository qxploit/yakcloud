// Command organizations is the YakCloud organizations service.
//
// Service-as-project (Nx project "organizations", tags scope:organizations, type:app, lang:go).
// Hexagonal layers live as internal Go packages: internal/domain, internal/application,
// internal/adapters. Depends only on capability ports (libs/contracts); provider adapters
// are wired at the composition root, never imported by domain/application.
package main

import "fmt"

func main() {
	fmt.Println("yakcloud organizations service — scaffold (no implementation yet)")
}
