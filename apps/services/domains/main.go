// Command domains is the YakCloud domains service.
//
// Service-as-project (Nx project "domains", tags scope:domains, type:app, lang:go).
// Hexagonal layers live as internal Go packages: internal/domain, internal/application,
// internal/adapters. Depends only on capability ports (libs/contracts); provider adapters
// are wired at the composition root, never imported by domain/application.
package main

import "fmt"

func main() {
	fmt.Println("yakcloud domains service — scaffold (no implementation yet)")
}
