// Package stripe-hosted is the stripe-hosted adapter for the payment capability port.
//
// As an adapter (tag type:adapter) it may depend ONLY on capability ports (libs/contracts)
// and util libs — never on any service's domain/application code. It is an anti-corruption
// layer: it translates the canonical YakCloud payment port to/from the provider's API,
// and the provider name never leaks past this package (P1/P2).
package stripehosted

// Adapter implements the payment capability port for stripe-hosted.
type Adapter struct{}

// Name reports the internal adapter name (never surfaced to customers).
func (Adapter) Name() string { return "stripe-hosted" }
