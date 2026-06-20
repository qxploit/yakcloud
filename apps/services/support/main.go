// Command support is the YakCloud support service.
//
// Service-as-project (Nx project "support", tags scope:support, type:app, lang:go).
// Hexagonal layers live as internal Go packages: internal/domain, internal/application,
// internal/adapters. Depends only on capability ports (libs/contracts); provider adapters
// are wired at the composition root, never imported by domain/application.
package main

import "fmt"

func main() {
	fmt.Println("yakcloud support service — scaffold (no implementation yet)")
}
