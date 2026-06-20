// Command catalog is the YakCloud catalog service.
//
// Service-as-project (Nx project "catalog", tags scope:catalog, type:app, lang:go).
// Hexagonal layers live as internal Go packages: internal/domain, internal/application,
// internal/adapters. Depends only on capability ports (libs/contracts); provider adapters
// are wired at the composition root, never imported by domain/application.
package main

import "fmt"

func main() {
	fmt.Println("yakcloud catalog service — scaffold (no implementation yet)")
}
