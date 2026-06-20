// Package whmcs is the whmcs adapter for the billing capability port.
//
// As an adapter (tag type:adapter) it may depend ONLY on capability ports (libs/contracts)
// and util libs — never on any service's domain/application code. It is an anti-corruption
// layer: it translates the canonical YakCloud billing port to/from the provider's API,
// and the provider name never leaks past this package (P1/P2).
package whmcs

// Adapter implements the billing capability port for whmcs.
type Adapter struct{}

// Name reports the internal adapter name (never surfaced to customers).
func (Adapter) Name() string { return "whmcs" }
