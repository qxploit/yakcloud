// Package minio is the minio adapter for the object-storage capability port.
//
// As an adapter (tag type:adapter) it may depend ONLY on capability ports (libs/contracts)
// and util libs — never on any service's domain/application code. It is an anti-corruption
// layer: it translates the canonical YakCloud object-storage port to/from the provider's API,
// and the provider name never leaks past this package (P1/P2).
package minio

// Adapter implements the object-storage capability port for minio.
type Adapter struct{}

// Name reports the internal adapter name (never surfaced to customers).
func (Adapter) Name() string { return "minio" }
