// Package ovhcloud is the ovhcloud adapter for the compute capability port.
//
// As an adapter (tag type:adapter) it may depend ONLY on capability ports (libs/contracts)
// and util libs — never on any service's domain/application code. It is an anti-corruption
// layer: it translates the canonical YakCloud compute port to/from the provider's API,
// and the provider name never leaks past this package (P1/P2).
package ovhcloud

// Adapter implements the compute capability port for ovhcloud.
type Adapter struct{}

// Name reports the internal adapter name (never surfaced to customers).
func (Adapter) Name() string { return "ovhcloud" }
